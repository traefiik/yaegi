package assert

import "strings"

// Expr is the node interface of the assertion AST. All nodes are pointers so
// they can be used as map keys when the checker records inferred types.
type Expr interface {
	exprNode()
	Position() position
}

// IntLit is a decimal integer literal.
type IntLit struct {
	Value int64
	Pos   position
}

// FloatLit is a floating-point literal (fraction and/or exponent).
type FloatLit struct {
	Value float64
	Pos   position
}

// StringLit is a double-quoted string literal.
type StringLit struct {
	Value string
	Pos   position
}

// RuneLit is a single-quoted rune literal; it is typed like an integer, the
// way Go's untyped rune constants behave in comparisons.
type RuneLit struct {
	Value rune
	Pos   position
}

// BoolLit is the literal true or false.
type BoolLit struct {
	Value bool
	Pos   position
}

// NilLit is the nil literal; its type is the permissive Any until it meets
// an operation.
type NilLit struct {
	Pos position
}

// Ident refers to an environment binding by name.
type Ident struct {
	Name string
	Pos  position
}

// UnaryExpr applies one prefix operator (!, -, +) to X.
type UnaryExpr struct {
	Op  string
	X   Expr
	Pos position
}

// BinaryExpr applies an infix operator to X and Y.
type BinaryExpr struct {
	Op  string
	X   Expr
	Y   Expr
	Pos position
}

// CallExpr calls a named environment predicate (or the built-in len).
type CallExpr struct {
	Name string
	Args []Expr
	Pos  position
}

// IndexExpr indexes X (a string or slice binding) with Index.
type IndexExpr struct {
	X     Expr
	Index Expr
	Pos   position
}

// ParenExpr preserves explicit grouping in the source.
type ParenExpr struct {
	X   Expr
	Pos position
}

func (*IntLit) exprNode()     {}
func (*FloatLit) exprNode()   {}
func (*StringLit) exprNode()  {}
func (*RuneLit) exprNode()    {}
func (*BoolLit) exprNode()    {}
func (*NilLit) exprNode()     {}
func (*Ident) exprNode()      {}
func (*UnaryExpr) exprNode()  {}
func (*BinaryExpr) exprNode() {}
func (*CallExpr) exprNode()   {}
func (*IndexExpr) exprNode()  {}
func (*ParenExpr) exprNode()  {}

func (n *IntLit) Position() position     { return n.Pos }
func (n *FloatLit) Position() position   { return n.Pos }
func (n *StringLit) Position() position  { return n.Pos }
func (n *RuneLit) Position() position    { return n.Pos }
func (n *BoolLit) Position() position    { return n.Pos }
func (n *NilLit) Position() position     { return n.Pos }
func (n *Ident) Position() position      { return n.Pos }
func (n *UnaryExpr) Position() position  { return n.Pos }
func (n *BinaryExpr) Position() position { return n.Pos }
func (n *CallExpr) Position() position   { return n.Pos }
func (n *IndexExpr) Position() position  { return n.Pos }
func (n *ParenExpr) Position() position  { return n.Pos }

// nodeKind names a node for diagnostics.
func nodeKind(e Expr) string {
	switch e.(type) {
	case *IntLit:
		return "integer literal"
	case *FloatLit:
		return "float literal"
	case *StringLit:
		return "string literal"
	case *RuneLit:
		return "rune literal"
	case *BoolLit:
		return "boolean literal"
	case *NilLit:
		return "nil"
	case *Ident:
		return "identifier"
	case *UnaryExpr:
		return "unary expression"
	case *BinaryExpr:
		return "binary expression"
	case *CallExpr:
		return "call"
	case *IndexExpr:
		return "index expression"
	case *ParenExpr:
		return "parenthesised expression"
	}
	return "expression"
}

// Walk visits e and every descendant in pre-order. Returning false from fn
// skips the children of that node.
func Walk(e Expr, fn func(Expr) bool) {
	if e == nil {
		return
	}
	if !fn(e) {
		return
	}
	switch n := e.(type) {
	case *UnaryExpr:
		Walk(n.X, fn)
	case *BinaryExpr:
		Walk(n.X, fn)
		Walk(n.Y, fn)
	case *ParenExpr:
		Walk(n.X, fn)
	case *CallExpr:
		for _, a := range n.Args {
			Walk(a, fn)
		}
	case *IndexExpr:
		Walk(n.X, fn)
		Walk(n.Index, fn)
	}
}

// String renders the AST back into the canonical expression syntax. It is
// used by diagnostics and by tests of the round-trip property of the parser.
func String(e Expr) string {
	var b strings.Builder
	writeExpr(&b, e)
	return b.String()
}

func writeExpr(b *strings.Builder, e Expr) {
	switch n := e.(type) {
	case *IntLit:
		b.WriteString(itoa64(n.Value))
	case *FloatLit:
		b.WriteString(formatFloat(n.Value))
	case *StringLit:
		b.WriteString(quoteString(n.Value))
	case *RuneLit:
		b.WriteString("'")
		b.WriteRune(n.Value)
		b.WriteString("'")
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
	case *UnaryExpr:
		b.WriteString(n.Op)
		writeExpr(b, n.X)
	case *BinaryExpr:
		b.WriteString("(")
		writeExpr(b, n.X)
		b.WriteString(" " + n.Op + " ")
		writeExpr(b, n.Y)
		b.WriteString(")")
	case *CallExpr:
		b.WriteString(n.Name + "(")
		for i, a := range n.Args {
			if i > 0 {
				b.WriteString(", ")
			}
			writeExpr(b, a)
		}
		b.WriteString(")")
	case *IndexExpr:
		writeExpr(b, n.X)
		b.WriteString("[")
		writeExpr(b, n.Index)
		b.WriteString("]")
	case *ParenExpr:
		// Binary nodes print their own parentheses; a parenthesised group
		// therefore only needs to defer to its child for canonical output.
		writeExpr(b, n.X)
	}
}
