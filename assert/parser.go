package assert

import (
	"fmt"
	"strconv"
)

// Parser precedence levels, loosest to tightest. The levels mirror Go's
// binary operator precedence for the subset this package supports.
const (
	precOr      = 1 // ||
	precAnd     = 2 // &&
	precCompare = 3 // == != < <= > >=
	precAdd     = 4 // + -
	precMul     = 5 // * / %
)

func infixPrecedence(k tokenKind) int {
	switch k {
	case tokOrOr:
		return precOr
	case tokAndAnd:
		return precAnd
	case tokEqEq, tokNotEq, tokLt, tokLtEq, tokGt, tokGtEq:
		return precCompare
	case tokPlus, tokMinus:
		return precAdd
	case tokStar, tokSlash, tokPercent:
		return precMul
	}
	return 0
}

func operatorText(k tokenKind) string {
	switch k {
	case tokPlus:
		return "+"
	case tokMinus:
		return "-"
	case tokStar:
		return "*"
	case tokSlash:
		return "/"
	case tokPercent:
		return "%"
	case tokBang:
		return "!"
	case tokAndAnd:
		return "&&"
	case tokOrOr:
		return "||"
	case tokEqEq:
		return "=="
	case tokNotEq:
		return "!="
	case tokLt:
		return "<"
	case tokLtEq:
		return "<="
	case tokGt:
		return ">"
	case tokGtEq:
		return ">="
	}
	return ""
}

// parser is a precedence-climbing recursive-descent parser over one token
// slice produced by the lexer.
type parser struct {
	toks []token
	at   int
}

// parseExpr parses one complete assertion expression.
func parseExpr(src string) (Expr, error) {
	lx := newLexer(src)
	var toks []token
	for {
		t, err := lx.next()
		if err != nil {
			return nil, err
		}
		toks = append(toks, t)
		if t.kind == tokEOF {
			break
		}
		if len(toks) > 4096 {
			return nil, &Diagnostic{Code: "parse", Pos: t.pos, Msg: "expression has too many tokens"}
		}
	}
	p := &parser{toks: toks}
	if p.cur().kind == tokEOF {
		return nil, &Diagnostic{Code: "parse", Pos: p.cur().pos, Msg: "empty expression"}
	}
	e, err := p.parseBinary(precOr)
	if err != nil {
		return nil, err
	}
	if t := p.cur(); t.kind != tokEOF {
		return nil, &Diagnostic{Code: "parse", Pos: t.pos,
			Msg: fmt.Sprintf("unexpected %s after expression", describeToken(t))}
	}
	return e, nil
}

func (p *parser) cur() token  { return p.toks[p.at] }
func (p *parser) next() token { t := p.toks[p.at]; p.at++; return t }

func describeToken(t token) string {
	switch t.kind {
	case tokEOF:
		return "end of expression"
	case tokIdent:
		return fmt.Sprintf("identifier %q", t.text)
	case tokString, tokRune, tokInt, tokFloat:
		return fmt.Sprintf("literal %s", t.text)
	default:
		return fmt.Sprintf("%q", t.text)
	}
}

// parseBinary parses a chain of infix operators at or above minPrec.
func (p *parser) parseBinary(minPrec int) (Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.cur()
		prec := infixPrecedence(t.kind)
		if prec == 0 || prec < minPrec {
			break
		}
		p.next()
		right, err := p.parseBinary(prec + 1)
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Op: operatorText(t.kind), X: left, Y: right, Pos: t.pos}
	}
	return left, nil
}

// parseUnary handles prefix !, - and +.
func (p *parser) parseUnary() (Expr, error) {
	t := p.cur()
	switch t.kind {
	case tokBang, tokMinus, tokPlus:
		p.next()
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: operatorText(t.kind), X: x, Pos: t.pos}, nil
	}
	return p.parsePostfix()
}

// parsePostfix parses a primary expression followed by any number of call
// argument lists and index expressions.
func (p *parser) parsePostfix() (Expr, error) {
	base, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		switch p.cur().kind {
		case tokLParen:
			// Calls are only defined on plain names: len(xs), valid(s).
			id, ok := base.(*Ident)
			if !ok {
				return nil, &Diagnostic{Code: "parse", Pos: p.cur().pos,
					Msg: "only named predicates can be called"}
			}
			open := p.next()
			var args []Expr
			if p.cur().kind != tokRParen {
				for {
					a, err := p.parseBinary(precOr)
					if err != nil {
						return nil, err
					}
					args = append(args, a)
					if p.cur().kind == tokComma {
						p.next()
						continue
					}
					break
				}
			}
			if p.cur().kind != tokRParen {
				return nil, &Diagnostic{Code: "parse", Pos: p.cur().pos,
					Msg: fmt.Sprintf("expected ')' to close the argument list of %s", id.Name)}
			}
			p.next()
			base = &CallExpr{Name: id.Name, Args: args, Pos: open.pos}
		case tokLBracket:
			open := p.next()
			index, err := p.parseBinary(precOr)
			if err != nil {
				return nil, err
			}
			if p.cur().kind != tokRBracket {
				return nil, &Diagnostic{Code: "parse", Pos: p.cur().pos, Msg: "expected ']' after index expression"}
			}
			p.next()
			base = &IndexExpr{X: base, Index: index, Pos: open.pos}
		default:
			return base, nil
		}
	}
}

// parsePrimary parses literals, names and parenthesised subexpressions.
func (p *parser) parsePrimary() (Expr, error) {
	t := p.cur()
	switch t.kind {
	case tokInt:
		p.next()
		v, err := strconv.ParseInt(t.text, 10, 64)
		if err != nil {
			return nil, &Diagnostic{Code: "parse", Pos: t.pos, Msg: fmt.Sprintf("integer literal %q out of range", t.text)}
		}
		return &IntLit{Value: v, Pos: t.pos}, nil
	case tokFloat:
		p.next()
		v, err := strconv.ParseFloat(t.text, 64)
		if err != nil {
			return nil, &Diagnostic{Code: "parse", Pos: t.pos, Msg: fmt.Sprintf("float literal %q is invalid", t.text)}
		}
		return &FloatLit{Value: v, Pos: t.pos}, nil
	case tokString:
		p.next()
		s, err := decodeString(t.text)
		if err != nil {
			return nil, &Diagnostic{Code: "parse", Pos: t.pos, Msg: err.Error()}
		}
		return &StringLit{Value: s, Pos: t.pos}, nil
	case tokRune:
		p.next()
		r, err := decodeRune(t.text)
		if err != nil {
			return nil, &Diagnostic{Code: "parse", Pos: t.pos, Msg: err.Error()}
		}
		return &RuneLit{Value: r, Pos: t.pos}, nil
	case tokTrue:
		p.next()
		return &BoolLit{Value: true, Pos: t.pos}, nil
	case tokFalse:
		p.next()
		return &BoolLit{Value: false, Pos: t.pos}, nil
	case tokNil:
		p.next()
		return &NilLit{Pos: t.pos}, nil
	case tokIdent:
		p.next()
		return &Ident{Name: t.text, Pos: t.pos}, nil
	case tokLParen:
		p.next()
		inner, err := p.parseBinary(precOr)
		if err != nil {
			return nil, err
		}
		if p.cur().kind != tokRParen {
			return nil, &Diagnostic{Code: "parse", Pos: p.cur().pos, Msg: "expected ')' after parenthesised expression"}
		}
		p.next()
		return &ParenExpr{X: inner, Pos: t.pos}, nil
	}
	return nil, &Diagnostic{Code: "parse", Pos: t.pos,
		Msg: fmt.Sprintf("expected an expression but found %s", describeToken(t))}
}

// Parse parses one assertion expression and returns its syntax tree. It is
// exported so callers of the package (and the plan builder) can inspect the
// structure of a rule without evaluating it.
func Parse(src string) (Expr, error) { return parseExpr(src) }
