package assert

import (
	"fmt"
	"regexp"
	"sort"
)

// identPattern is the identifier grammar shared by the lexer, the evaluator
// binder and environment diagnostics.
var identPattern = regexp.MustCompile(`^[a-z][a-zA-Z0-9_]*$`)

// TypeEnv is the static type environment for one assertion family: it maps
// every environment name the expressions may reference to its type. The
// checker consults it, the plan records which names each expression needs,
// and the evaluator compares the runtime environment against it.
type TypeEnv struct {
	names map[string]typ
}

// NewTypeEnv creates an empty environment.
func NewTypeEnv() *TypeEnv { return &TypeEnv{names: map[string]typ{}} }

// Bind adds one name with its type.
func (e *TypeEnv) Bind(name string, t typ) error {
	if !identPattern.MatchString(name) {
		return fmt.Errorf("assert: invalid env name %q", name)
	}
	if _, exists := e.names[name]; exists {
		return fmt.Errorf("assert: duplicate env name %q", name)
	}
	e.names[name] = t
	return nil
}

// Lookup resolves a name.
func (e *TypeEnv) Lookup(name string) (typ, bool) {
	t, ok := e.names[name]
	return t, ok
}

// Names returns the bound names in sorted order.
func (e *TypeEnv) Names() []string {
	out := make([]string, 0, len(e.names))
	for name := range e.names {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Len reports how many names are bound.
func (e *TypeEnv) Len() int { return len(e.names) }

// InferEnv derives a TypeEnv from a concrete environment map. Values that the
// interpreter binder cannot declare are rejected here, before any expression
// is compiled against them.
func InferEnv(env map[string]any) (*TypeEnv, error) {
	e := NewTypeEnv()
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		t, err := typOfValue(name, env[name])
		if err != nil {
			return nil, fmt.Errorf("assert: invalid env name %q: %w", name, err)
		}
		if err := e.Bind(name, t); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// Compatible reports whether a runtime environment map still matches the
// types the program was compiled against. Names may be added, but every
// compiled name must be present with a compatible type.
func (e *TypeEnv) Compatible(env map[string]any) error {
	for _, name := range e.Names() {
		want, _ := e.Lookup(name)
		v, ok := env[name]
		if !ok {
			return fmt.Errorf("assert: env %q is missing %q", envSummary(env), name)
		}
		got, err := typOfValue(name, v)
		if err != nil {
			return err
		}
		if !assignable(got, want) && !assignable(want, got) {
			return fmt.Errorf("assert: env %q changed type of %q from %s to %s", envSummary(env), name, want, got)
		}
	}
	return nil
}

// envSummary renders a short stable description of an environment map for
// diagnostics (names only, sorted).
func envSummary(env map[string]any) string {
	names := make([]string, 0, len(env))
	for name := range env {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) > 8 {
		names = append(names[:8], "...")
	}
	out := "{"
	for i, name := range names {
		if i > 0 {
			out += ", "
		}
		out += name
	}
	return out + "}"
}
