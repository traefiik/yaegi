package assert

import "math"

// The folder evaluates constant subexpressions at compile time and applies
// the boolean identities that hold for every environment. The rewritten tree
// is semantically equivalent (same operators, same short-circuit order) but
// usually shorter: rules such as `1 + 1 == 2` collapse to `true` before the
// interpreter ever sees them.

type constKind uint8

const (
	constInvalid constKind = iota
	constBool
	constInt
	constFloat
	constString
)

// constValue is the result of folding one constant expression.
type constValue struct {
	kind constKind
	b    bool
	i    int64
	f    float64
	s    string
}

func (v constValue) toExpr(pos position) Expr {
	switch v.kind {
	case constBool:
		return &BoolLit{Value: v.b, Pos: pos}
	case constInt:
		return &IntLit{Value: v.i, Pos: pos}
	case constFloat:
		return &FloatLit{Value: v.f, Pos: pos}
	case constString:
		return &StringLit{Value: v.s, Pos: pos}
	}
	return nil
}

// Fold rewrites e into an equivalent tree with constant subexpressions
// collapsed to literals and trivial boolean identities applied.
func Fold(e Expr) Expr {
	if e == nil {
		return nil
	}
	if v, ok := evalConst(e); ok {
		if out := v.toExpr(e.Position()); out != nil {
			return out
		}
	}
	switch n := e.(type) {
	case *UnaryExpr:
		n.X = Fold(n.X)
		return n
	case *ParenExpr:
		n.X = Fold(n.X)
		return n
	case *BinaryExpr:
		n.X = Fold(n.X)
		n.Y = Fold(n.Y)
		return simplifyBinary(n)
	case *CallExpr:
		for i := range n.Args {
			n.Args[i] = Fold(n.Args[i])
		}
		return n
	case *IndexExpr:
		n.X = Fold(n.X)
		n.Index = Fold(n.Index)
		return n
	}
	return e
}

// simplifyBinary applies the boolean identities for && and || when one side
// is a literal.
func simplifyBinary(n *BinaryExpr) Expr {
	lb, lIsBool := n.X.(*BoolLit)
	rb, rIsBool := n.Y.(*BoolLit)
	switch n.Op {
	case "&&":
		if lIsBool {
			if !lb.Value {
				return &BoolLit{Value: false, Pos: n.Pos}
			}
			return n.Y
		}
		if rIsBool {
			if !rb.Value {
				return &BoolLit{Value: false, Pos: n.Pos}
			}
			return n.X
		}
	case "||":
		if lIsBool {
			if lb.Value {
				return &BoolLit{Value: true, Pos: n.Pos}
			}
			return n.Y
		}
		if rIsBool {
			if rb.Value {
				return &BoolLit{Value: true, Pos: n.Pos}
			}
			return n.X
		}
	}
	return n
}

// evalConst evaluates an expression whose leaves are all literals.
func evalConst(e Expr) (constValue, bool) {
	switch n := e.(type) {
	case *IntLit:
		return constValue{kind: constInt, i: n.Value}, true
	case *RuneLit:
		return constValue{kind: constInt, i: int64(n.Value)}, true
	case *FloatLit:
		return constValue{kind: constFloat, f: n.Value}, true
	case *StringLit:
		return constValue{kind: constString, s: n.Value}, true
	case *BoolLit:
		return constValue{kind: constBool, b: n.Value}, true
	case *ParenExpr:
		return evalConst(n.X)
	case *UnaryExpr:
		v, ok := evalConst(n.X)
		if !ok {
			return constValue{}, false
		}
		return evalUnaryConst(n.Op, v)
	case *BinaryExpr:
		l, ok := evalConst(n.X)
		if !ok {
			return constValue{}, false
		}
		r, ok := evalConst(n.Y)
		if !ok {
			return constValue{}, false
		}
		return evalBinaryConst(n.Op, l, r)
	}
	return constValue{}, false
}

func evalUnaryConst(op string, v constValue) (constValue, bool) {
	switch op {
	case "!":
		if v.kind == constBool {
			return constValue{kind: constBool, b: !v.b}, true
		}
	case "-":
		switch v.kind {
		case constInt:
			return constValue{kind: constInt, i: -v.i}, true
		case constFloat:
			return constValue{kind: constFloat, f: -v.f}, true
		}
	case "+":
		return v, true
	}
	return constValue{}, false
}

func asFloat(v constValue) (float64, bool) {
	switch v.kind {
	case constInt:
		return float64(v.i), true
	case constFloat:
		return v.f, true
	}
	return 0, false
}

func evalBinaryConst(op string, l, r constValue) (constValue, bool) {
	switch op {
	case "&&":
		if l.kind == constBool && r.kind == constBool {
			return constValue{kind: constBool, b: l.b && r.b}, true
		}
	case "||":
		if l.kind == constBool && r.kind == constBool {
			return constValue{kind: constBool, b: l.b || r.b}, true
		}
	case "==", "!=":
		eq, ok := constEqual(l, r)
		if !ok {
			return constValue{}, false
		}
		if op == "!=" {
			eq = !eq
		}
		return constValue{kind: constBool, b: eq}, true
	case "<", "<=", ">", ">=":
		if l.kind == constString && r.kind == constString {
			return constValue{kind: constBool, b: compareStrings(op, l.s, r.s)}, true
		}
		lf, ok1 := asFloat(l)
		rf, ok2 := asFloat(r)
		if ok1 && ok2 {
			return constValue{kind: constBool, b: compareFloats(op, lf, rf)}, true
		}
	case "+":
		if l.kind == constString && r.kind == constString {
			return constValue{kind: constString, s: l.s + r.s}, true
		}
		return arithConst(op, l, r)
	case "-", "*", "/", "%":
		return arithConst(op, l, r)
	}
	return constValue{}, false
}

func arithConst(op string, l, r constValue) (constValue, bool) {
	if l.kind == constInt && r.kind == constInt && op != "/" {
		switch op {
		case "+":
			return constValue{kind: constInt, i: l.i + r.i}, true
		case "-":
			return constValue{kind: constInt, i: l.i - r.i}, true
		case "*":
			return constValue{kind: constInt, i: l.i * r.i}, true
		case "%":
			if r.i == 0 {
				return constValue{}, false
			}
			return constValue{kind: constInt, i: l.i % r.i}, true
		}
	}
	if l.kind == constInt && r.kind == constInt && op == "/" {
		if r.i == 0 {
			return constValue{}, false
		}
		return constValue{kind: constInt, i: l.i / r.i}, true
	}
	lf, ok1 := asFloat(l)
	rf, ok2 := asFloat(r)
	if !ok1 || !ok2 {
		return constValue{}, false
	}
	switch op {
	case "+":
		return constValue{kind: constFloat, f: lf + rf}, true
	case "-":
		return constValue{kind: constFloat, f: lf - rf}, true
	case "*":
		return constValue{kind: constFloat, f: lf * rf}, true
	case "/":
		if rf == 0 {
			return constValue{}, false
		}
		return constValue{kind: constFloat, f: lf / rf}, true
	}
	return constValue{}, false
}

func constEqual(l, r constValue) (bool, bool) {
	if l.kind == constString && r.kind == constString {
		return l.s == r.s, true
	}
	if l.kind == constBool && r.kind == constBool {
		return l.b == r.b, true
	}
	lf, ok1 := asFloat(l)
	rf, ok2 := asFloat(r)
	if ok1 && ok2 {
		return lf == rf, true
	}
	return false, false
}

func compareStrings(op, a, b string) bool {
	switch op {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case ">=":
		return a >= b
	}
	return false
}

func compareFloats(op string, a, b float64) bool {
	switch op {
	case "<":
		return a < b
	case "<=":
		return a <= b
	case ">":
		return a > b
	case ">=":
		return a >= b
	}
	return false
}

// isFinite reports whether a folded float is representable (fold refuses NaN
// and infinities; the interpreter produces the same value anyway).
func isFinite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }
