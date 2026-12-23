package assert

import (
	"strconv"
	"strings"
)

// Itoa64, formatFloat and quoteString keep literal rendering identical
// between the diagnostic String() and the lowering that feeds the
// interpreter.
func itoa64(v int64) string        { return strconv.FormatInt(v, 10) }
func formatFloat(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
func quoteString(s string) string  { return strconv.Quote(s) }

// Lower renders a type-checked expression into canonical Go source that the
// embedded interpreter evaluates directly. Mixed int/float operands receive
// explicit float64 conversions here, matching the promotion the checker
// already accepted, so the emitted source compiles under Go's stricter
// arithmetic typing.
func Lower(e Expr, types map[Expr]typ) string {
	var b strings.Builder
	lowerExpr(&b, e, types)
	return b.String()
}

func lowerExpr(b *strings.Builder, e Expr, types map[Expr]typ) {
	switch n := e.(type) {
	case *IntLit:
		b.WriteString(itoa64(n.Value))
	case *FloatLit:
		b.WriteString(formatFloat(n.Value))
	case *StringLit:
		b.WriteString(quoteString(n.Value))
	case *RuneLit:
		b.WriteString(strconv.Itoa(int(n.Value)))
	case *BoolLit:
		if n.Value {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case *NilLit:
		b.WriteString("nil")
	case *Ident:
		b.WriteString(n.Name)
	case *ParenExpr:
		b.WriteString("(")
		lowerExpr(b, n.X, types)
		b.WriteString(")")
	case *UnaryExpr:
		b.WriteString("(" + n.Op)
		lowerExpr(b, n.X, types)
		b.WriteString(")")
	case *BinaryExpr:
		lx := lowerString(n.X, types)
		ly := lowerString(n.Y, types)
		if numericMix(n.Op) {
			tx, ty := types[n.X], types[n.Y]
			if tx.kind == kindInt && ty.kind == kindFloat {
				lx = "float64(" + lx + ")"
			}
			if ty.kind == kindInt && tx.kind == kindFloat {
				ly = "float64(" + ly + ")"
			}
		}
		b.WriteString("(" + lx + " " + n.Op + " " + ly + ")")
	case *CallExpr:
		b.WriteString(n.Name + "(")
		for i, a := range n.Args {
			if i > 0 {
				b.WriteString(", ")
			}
			lowerExpr(b, a, types)
		}
		b.WriteString(")")
	case *IndexExpr:
		lowerExpr(b, n.X, types)
		b.WriteString("[")
		lowerExpr(b, n.Index, types)
		b.WriteString("]")
	}
}

func lowerString(e Expr, types map[Expr]typ) string {
	var b strings.Builder
	lowerExpr(&b, e, types)
	return b.String()
}

// numericMix reports whether an operator accepts promoted numeric operands.
func numericMix(op string) bool {
	switch op {
	case "+", "-", "*", "/", "%", "==", "!=", "<", "<=", ">", ">=":
		return true
	}
	return false
}
