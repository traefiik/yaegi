package assert

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/traefiik/yaegi/interp"
	"github.com/traefiik/yaegi/stdlib"
)

// This file is the interpreter backend: it binds an environment map into a
// fresh yaegi interpreter and evaluates the lowered Go source the plan
// produced. Everything above this file is ordinary compiler front-end work
// (lex, parse, type-check, fold, lower); the interpreter is only asked to
// execute an already validated canonical expression.

// newInterp builds a fresh unrestricted interpreter with the standard
// library symbols loaded (the assertion rules may call len, compare strings
// and index slices; the standard library symbols cover all of it).
func newInterp(env map[string]any) (*interp.Interpreter, error) {
	i := interp.New(interp.Options{Unrestricted: true})
	if err := i.Use(stdlib.Symbols); err != nil {
		return nil, err
	}
	if err := bind(i, env); err != nil {
		return nil, err
	}
	return i, nil
}

// bind declares every env entry in the main package scope. Go values are
// declared as literals; functions are exported from a helper package and
// aliased to their env name.
func bind(i *interp.Interpreter, env map[string]any) error {
	var funcs map[string]reflect.Value
	for name, value := range env {
		if !identPattern.MatchString(name) {
			return fmt.Errorf("assert: invalid env name %q", name)
		}
		lit, ok := literal(value)
		if !ok {
			rv := reflect.ValueOf(value)
			if rv.Kind() == reflect.Func {
				if funcs == nil {
					funcs = map[string]reflect.Value{}
				}
				funcs[name] = rv
				continue
			}
			return fmt.Errorf("assert: unsupported env value for %q: %T", name, value)
		}
		if _, err := i.Eval(lit(name, value)); err != nil {
			return err
		}
	}
	if len(funcs) > 0 {
		syms := map[string]reflect.Value{}
		for name, fn := range funcs {
			syms[exportName(name)] = fn
		}
		if err := i.Use(interp.Exports{"assertenv/assertenv": syms}); err != nil {
			return err
		}
		if _, err := i.Eval(`import "assertenv"`); err != nil {
			return err
		}
		for name := range funcs {
			if _, err := i.Eval(name + " := assertenv." + exportName(name)); err != nil {
				return err
			}
		}
	}
	return nil
}

func exportName(name string) string {
	return strings.ToUpper(name[:1]) + name[1:]
}

// literal reports whether value can be declared as a Go literal and returns
// the declaration if so.
func literal(value any) (func(name string, value any) string, bool) {
	switch v := value.(type) {
	case nil:
		return func(name string, _ any) string { return "var " + name + " any" }, true
	case string:
		return func(name string, _ any) string { return name + " := " + strconv.Quote(v) }, true
	case bool:
		return func(name string, _ any) string { return name + " := " + strconv.FormatBool(v) }, true
	case int:
		return func(name string, _ any) string { return name + " := " + strconv.Itoa(v) }, true
	case int64:
		return func(name string, _ any) string { return name + " := int64(" + strconv.FormatInt(v, 10) + ")" }, true
	case float64:
		return func(name string, _ any) string {
			return name + " := float64(" + strconv.FormatFloat(v, 'g', -1, 64) + ")"
		}, true
	case []string:
		quoted := make([]string, len(v))
		for i, s := range v {
			quoted[i] = strconv.Quote(s)
		}
		lit := "[]string{" + strings.Join(quoted, ", ") + "}"
		return func(name string, _ any) string { return name + " := " + lit }, true
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			q, ok := valueLiteral(item)
			if !ok {
				return nil, false
			}
			parts[i] = q
		}
		lit := "[]any{" + strings.Join(parts, ", ") + "}"
		return func(name string, _ any) string { return name + " := " + lit }, true
	}
	return nil, false
}

// valueLiteral renders a JSON-decoded value as a Go literal.
func valueLiteral(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "nil", true
	case string:
		return strconv.Quote(x), true
	case bool:
		return strconv.FormatBool(x), true
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64), true
	}
	return "", false
}

// runExpr evaluates one lowered expression against the environment and
// reports whether it yields the boolean true.
func runExpr(expr string, env map[string]any) (bool, error) {
	i, err := newInterp(env)
	if err != nil {
		return false, err
	}
	v, err := i.Eval(expr)
	if err != nil {
		return false, err
	}
	b, ok := v.Interface().(bool)
	if !ok {
		return false, fmt.Errorf("assert: expression yields %s, want bool", v.Kind())
	}
	return b, nil
}
