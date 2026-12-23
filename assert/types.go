package assert

import (
	"fmt"
	"reflect"
	"strings"
)

// kind is the finite type lattice of the assertion language. There is no
// struct/interface machinery: expressions compare scalars, index strings and
// slices, and call boolean predicates.
type kind uint8

const (
	kindInvalid kind = iota
	kindAny          // unknown until runtime: nil, an interface slot, or an empty slice element
	kindBool
	kindInt
	kindFloat
	kindString
	kindSlice
	kindFunc
)

func (k kind) String() string {
	switch k {
	case kindAny:
		return "any"
	case kindBool:
		return "bool"
	case kindInt:
		return "int"
	case kindFloat:
		return "float64"
	case kindString:
		return "string"
	case kindSlice:
		return "slice"
	case kindFunc:
		return "func"
	}
	return "invalid"
}

// signature describes a predicate exported from the environment.
type signature struct {
	params   []typ
	results  []typ
	variadic bool
}

// typ is a static type: a kind plus an element type for slices or a call
// signature for functions.
type typ struct {
	kind kind
	elem *typ
	sig  *signature
}

func (t typ) String() string {
	switch t.kind {
	case kindSlice:
		if t.elem != nil {
			return "[]" + t.elem.String()
		}
		return "[]any"
	case kindFunc:
		if t.sig == nil {
			return "func"
		}
		parts := make([]string, len(t.sig.params))
		for i, p := range t.sig.params {
			parts[i] = p.String()
		}
		res := make([]string, len(t.sig.results))
		for i, r := range t.sig.results {
			res[i] = r.String()
		}
		arrow := "(" + strings.Join(parts, ", ") + ")"
		if len(res) > 0 {
			return "func" + arrow + " " + strings.Join(res, ", ")
		}
		return "func" + arrow
	}
	return t.kind.String()
}

// typOfValue maps one concrete environment value onto the type lattice. The
// supported set mirrors the literal forms the interpreter binder can declare
// (see literal in backend.go): booleans, int/int64, float64, strings, string
// and any slices, nil and functions.
func typOfValue(name string, v any) (typ, error) {
	switch v.(type) {
	case nil:
		return typ{kind: kindAny}, nil
	case bool:
		return typ{kind: kindBool}, nil
	case int, int64:
		return typ{kind: kindInt}, nil
	case float64:
		return typ{kind: kindFloat}, nil
	case string:
		return typ{kind: kindString}, nil
	case []string:
		return typ{kind: kindSlice, elem: &typ{kind: kindString}}, nil
	case []any:
		return typ{kind: kindSlice, elem: &typ{kind: kindAny}}, nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Func {
		sig := reflectSignature(rv.Type())
		return typ{kind: kindFunc, sig: sig}, nil
	}
	return typ{}, fmt.Errorf("unsupported env value for %q: %T", name, v)
}

// reflectSignature converts a Go function type into the internal signature.
func reflectSignature(ft reflect.Type) *signature {
	sig := &signature{variadic: ft.IsVariadic()}
	for i := 0; i < ft.NumIn(); i++ {
		sig.params = append(sig.params, typFromReflect(ft.In(i)))
	}
	for i := 0; i < ft.NumOut(); i++ {
		sig.results = append(sig.results, typFromReflect(ft.Out(i)))
	}
	return sig
}

// typFromReflect maps a reflect.Type to a typ, collapsing all integer widths
// to kindInt and all float widths to kindFloat.
func typFromReflect(rt reflect.Type) typ {
	switch rt.Kind() {
	case reflect.Bool:
		return typ{kind: kindBool}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return typ{kind: kindInt}
	case reflect.Float32, reflect.Float64:
		return typ{kind: kindFloat}
	case reflect.String:
		return typ{kind: kindString}
	case reflect.Slice, reflect.Array:
		e := typFromReflect(rt.Elem())
		return typ{kind: kindSlice, elem: &e}
	case reflect.Interface:
		return typ{kind: kindAny}
	}
	return typ{kind: kindAny}
}

func isNumeric(k kind) bool { return k == kindInt || k == kindFloat || k == kindAny }

func isAnyOr(k, want kind) bool { return k == want || k == kindAny }

// comparableTypes reports whether == / != type-check between the two types:
// same kind, either side Any, or the two numeric kinds.
func comparableTypes(a, b typ) bool {
	if a.kind == kindAny || b.kind == kindAny {
		return true
	}
	if a.kind == b.kind {
		return true
	}
	return isNumeric(a.kind) && isNumeric(b.kind)
}

// orderedTypes reports whether < <= > >= type-check: both numeric, both
// strings, or one side Any.
func orderedTypes(a, b typ) bool {
	if a.kind == kindAny || b.kind == kindAny {
		return true
	}
	if isNumeric(a.kind) && isNumeric(b.kind) {
		return true
	}
	return a.kind == kindString && b.kind == kindString
}

// assignable reports whether a value of type from may flow into a slot of
// type to (used for predicate arguments).
func assignable(from, to typ) bool {
	if from.kind == kindAny || to.kind == kindAny {
		return true
	}
	if from.kind == to.kind {
		if from.kind == kindSlice && from.elem != nil && to.elem != nil {
			return assignable(*from.elem, *to.elem)
		}
		return true
	}
	return isNumeric(from.kind) && isNumeric(to.kind)
}

// numericJoin returns the promoted numeric type for an arithmetic or
// comparison operator; kindAny wins over everything.
func numericJoin(a, b typ) typ {
	if a.kind == kindAny || b.kind == kindAny {
		return typ{kind: kindAny}
	}
	if a.kind == kindFloat || b.kind == kindFloat {
		return typ{kind: kindFloat}
	}
	return typ{kind: kindInt}
}
