package assert

import (
	"errors"
	"fmt"
	"sort"
)

// failedAssertion is the error a compiled program returns when a rule
// evaluates cleanly to false. Eval unwraps it to (false, nil); EvalAll
// surfaces it with the usual "assert: failed: <expr>" wording.
type failedAssertion struct{ source string }

func (e *failedAssertion) Error() string { return "assert: failed: " + e.source }

// Entry is one compiled rule of a Program: the original source, the
// environment names it depends on, its static result type and the lowered
// Go form handed to the interpreter.
type Entry struct {
	Source  string
	Deps    []string
	Result  typ
	lowered string
}

// DependsOn reports whether the rule reads the given environment name.
func (e Entry) DependsOn(name string) bool {
	for _, d := range e.Deps {
		if d == name {
			return true
		}
	}
	return false
}

// Program is a compiled assertion set. Every expression was parsed,
// type-checked, folded and lowered at compile time; the evaluator only has
// to bind the environment and run the lowered source.
type Program struct {
	entries []Entry
	env     *TypeEnv
}

// Len returns the number of compiled rules.
func (p *Program) Len() int { return len(p.entries) }

// Entry returns the i-th compiled rule.
func (p *Program) Entry(i int) Entry { return p.entries[i] }

// Entries returns a copy of the compiled rule list.
func (p *Program) Entries() []Entry { return append([]Entry(nil), p.entries...) }

// Requires returns the sorted union of environment names the program reads.
func (p *Program) Requires() []string {
	seen := map[string]bool{}
	for _, e := range p.entries {
		for _, d := range e.Deps {
			seen[d] = true
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Compile parses, type-checks, folds and lowers every expression against the
// supplied type environment. The first failing expression is reported with
// its source text attached to the diagnostic.
func Compile(exprs []string, env *TypeEnv) (*Program, error) {
	if env == nil {
		env = NewTypeEnv()
	}
	p := &Program{env: env}
	for _, src := range exprs {
		entry, err := compileOne(src, env)
		if err != nil {
			return nil, decorate(err, src)
		}
		p.entries = append(p.entries, entry)
	}
	return p, nil
}

func compileOne(src string, env *TypeEnv) (Entry, error) {
	root, err := parseExpr(src)
	if err != nil {
		return Entry{}, err
	}
	c := newChecker(env)
	result, err := c.check(root)
	if err != nil {
		return Entry{}, err
	}
	if result.kind != kindBool && result.kind != kindAny {
		return Entry{}, diagnostic("result", root.Position(), "expression yields %s, want bool", result)
	}
	folded := Fold(root)
	// Fold replaces subtrees, so re-check the rewritten tree to obtain a
	// fresh type map for lowering.
	c2 := newChecker(env)
	if _, err := c2.check(folded); err != nil {
		return Entry{}, err
	}
	lowered := Lower(folded, c2.types)
	return Entry{
		Source:  src,
		Deps:    dependencies(folded),
		Result:  result,
		lowered: lowered,
	}, nil
}

// dependencies collects the environment names an expression reads: plain
// identifiers plus called predicate names (len is built in).
func dependencies(e Expr) []string {
	seen := map[string]bool{}
	Walk(e, func(n Expr) bool {
		switch x := n.(type) {
		case *Ident:
			seen[x.Name] = true
		case *CallExpr:
			if x.Name != "len" {
				seen[x.Name] = true
			}
		}
		return true
	})
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// decorate attaches the source text to a diagnostic that does not carry it.
func decorate(err error, src string) error {
	var d *Diagnostic
	if errors.As(err, &d) {
		if d.Expr == "" {
			d.Expr = src
		}
		return d
	}
	return &Diagnostic{Code: "plan", Msg: err.Error(), Expr: src}
}

// EvalAll runs every compiled rule in order and stops at the first false
// result, eval error, or environment mismatch.
func (p *Program) EvalAll(env map[string]any) error {
	if err := p.env.Compatible(env); err != nil {
		return err
	}
	for _, e := range p.entries {
		ok, err := runExpr(e.lowered, env)
		if err != nil {
			return &Diagnostic{Code: "eval", Msg: err.Error(), Expr: e.Source}
		}
		if !ok {
			return &failedAssertion{source: e.Source}
		}
	}
	return nil
}

// Evaluate runs the program and reports the index of the first failing rule
// (or -1 when every rule holds) together with the error, if any.
func (p *Program) Evaluate(env map[string]any) (int, error) {
	if err := p.env.Compatible(env); err != nil {
		return -1, err
	}
	for i, e := range p.entries {
		ok, err := runExpr(e.lowered, env)
		if err != nil {
			return i, fmt.Errorf("assert: %s: %w", e.Source, err)
		}
		if !ok {
			return i, &failedAssertion{source: e.Source}
		}
	}
	return -1, nil
}
