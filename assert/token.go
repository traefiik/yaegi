package assert

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

// tokenKind enumerates the lexical tokens of the assertion expression
// language. The language is a small Go-expression subset: identifiers,
// numeric/string/rune/boolean literals, the usual arithmetic, comparison and
// logical operators, calls to named predicates, and indexing.
type tokenKind uint8

const (
	tokEOF tokenKind = iota
	tokIdent
	tokInt
	tokFloat
	tokString
	tokRune
	tokTrue
	tokFalse
	tokNil

	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokPercent
	tokBang
	tokAndAnd
	tokOrOr
	tokEqEq
	tokNotEq
	tokLt
	tokLtEq
	tokGt
	tokGtEq
	tokLParen
	tokRParen
	tokLBracket
	tokRBracket
	tokComma
	tokDot
)

func (k tokenKind) String() string {
	switch k {
	case tokEOF:
		return "end of expression"
	case tokIdent:
		return "identifier"
	case tokInt:
		return "integer"
	case tokFloat:
		return "float"
	case tokString:
		return "string"
	case tokRune:
		return "rune"
	case tokTrue, tokFalse:
		return "boolean"
	case tokNil:
		return "nil"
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
	case tokLParen:
		return "("
	case tokRParen:
		return ")"
	case tokLBracket:
		return "["
	case tokRBracket:
		return "]"
	case tokComma:
		return ","
	case tokDot:
		return "."
	}
	return "token"
}

// position is a 1-based source location inside one assertion expression.
type position struct {
	Offset int
	Line   int
	Column int
}

func (p position) String() string { return fmt.Sprintf("%d:%d", p.Line, p.Column) }

// token is one lexical unit produced by the scanner.
type token struct {
	kind tokenKind
	text string
	pos  position
}

// lexer scans one expression source string. Expressions are single-line in
// practice, but line and column tracking keeps diagnostics useful when a
// caller embeds newlines in a source block.
type lexer struct {
	src  string
	off  int
	line int
	col  int
}

func newLexer(src string) *lexer { return &lexer{src: src, line: 1, col: 1} }

func (l *lexer) pos() position { return position{Offset: l.off, Line: l.line, Column: l.col} }

func (l *lexer) advance(n int) {
	for i := 0; i < n && l.off < len(l.src); i++ {
		if l.src[l.off] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.off++
	}
}

func (l *lexer) skipSpace() {
	for l.off < len(l.src) {
		switch l.src[l.off] {
		case ' ', '\t', '\r', '\n':
			l.advance(1)
		default:
			return
		}
	}
}

func isIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isIdentPart(c byte) bool {
	return isIdentStart(c) || c >= '0' && c <= '9'
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// next returns the next token or a diagnostic when the input contains a
// character that cannot start a token.
func (l *lexer) next() (token, error) {
	l.skipSpace()
	if l.off >= len(l.src) {
		return token{kind: tokEOF, pos: l.pos()}, nil
	}
	start := l.pos()
	c := l.src[l.off]

	switch {
	case isIdentStart(c):
		n := 1
		for l.off+n < len(l.src) && isIdentPart(l.src[l.off+n]) {
			n++
		}
		text := l.src[l.off : l.off+n]
		l.advance(n)
		switch text {
		case "true":
			return token{kind: tokTrue, text: text, pos: start}, nil
		case "false":
			return token{kind: tokFalse, text: text, pos: start}, nil
		case "nil":
			return token{kind: tokNil, text: text, pos: start}, nil
		}
		return token{kind: tokIdent, text: text, pos: start}, nil

	case isDigit(c):
		n, kind, err := l.scanNumber()
		if err != nil {
			return token{}, err
		}
		text := l.src[l.off : l.off+n]
		l.advance(n)
		return token{kind: kind, text: text, pos: start}, nil

	case c == '"':
		text, n, err := l.scanQuoted('"')
		if err != nil {
			return token{}, err
		}
		l.advance(n)
		return token{kind: tokString, text: text, pos: start}, nil

	case c == '\'':
		text, n, err := l.scanRune()
		if err != nil {
			return token{}, err
		}
		l.advance(n)
		return token{kind: tokRune, text: text, pos: start}, nil
	}

	// Operators and punctuation.
	two := ""
	if l.off+1 < len(l.src) {
		two = l.src[l.off : l.off+2]
	}
	switch two {
	case "&&":
		l.advance(2)
		return token{kind: tokAndAnd, text: two, pos: start}, nil
	case "||":
		l.advance(2)
		return token{kind: tokOrOr, text: two, pos: start}, nil
	case "==":
		l.advance(2)
		return token{kind: tokEqEq, text: two, pos: start}, nil
	case "!=":
		l.advance(2)
		return token{kind: tokNotEq, text: two, pos: start}, nil
	case "<=":
		l.advance(2)
		return token{kind: tokLtEq, text: two, pos: start}, nil
	case ">=":
		l.advance(2)
		return token{kind: tokGtEq, text: two, pos: start}, nil
	}
	single := map[byte]tokenKind{
		'+': tokPlus, '-': tokMinus, '*': tokStar, '/': tokSlash, '%': tokPercent,
		'!': tokBang, '<': tokLt, '>': tokGt, '(': tokLParen, ')': tokRParen,
		'[': tokLBracket, ']': tokRBracket, ',': tokComma, '.': tokDot,
	}
	if kind, ok := single[c]; ok {
		l.advance(1)
		return token{kind: kind, text: string(c), pos: start}, nil
	}
	return token{}, &Diagnostic{
		Code: "lex",
		Pos:  start,
		Msg:  fmt.Sprintf("unexpected character %q", string(c)),
	}
}

// scanNumber classifies and measures a numeric literal: decimal integers,
// floating literals with a fraction and/or an exponent.
func (l *lexer) scanNumber() (int, tokenKind, error) {
	n := 0
	kind := tokInt
	for l.off+n < len(l.src) && isDigit(l.src[l.off+n]) {
		n++
	}
	if l.off+n < len(l.src) && l.src[l.off+n] == '.' {
		kind = tokFloat
		n++
		for l.off+n < len(l.src) && isDigit(l.src[l.off+n]) {
			n++
		}
	}
	if l.off+n < len(l.src) && (l.src[l.off+n] == 'e' || l.src[l.off+n] == 'E') {
		kind = tokFloat
		n++
		if l.off+n < len(l.src) && (l.src[l.off+n] == '+' || l.src[l.off+n] == '-') {
			n++
		}
		digits := 0
		for l.off+n < len(l.src) && isDigit(l.src[l.off+n]) {
			n++
			digits++
		}
		if digits == 0 {
			return 0, tokInt, &Diagnostic{Code: "lex", Pos: l.pos(), Msg: "exponent has no digits"}
		}
	}
	// A number glued to an identifier suffix (1024mb) is almost always a
	// mistake worth reporting instead of silently splitting the token.
	if l.off+n < len(l.src) && isIdentStart(l.src[l.off+n]) {
		return 0, tokInt, &Diagnostic{Code: "lex", Pos: l.pos(), Msg: "invalid numeric literal suffix"}
	}
	return n, kind, nil
}

func (l *lexer) scanQuoted(quote byte) (string, int, error) {
	i := 1
	for i < len(l.src)-l.off {
		c := l.src[l.off+i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == quote {
			return l.src[l.off : l.off+i+1], i + 1, nil
		}
		if c == '\n' {
			break
		}
		i++
	}
	return "", 0, &Diagnostic{Code: "lex", Pos: l.pos(), Msg: "unterminated string literal"}
}

func (l *lexer) scanRune() (string, int, error) {
	i := 1
	for i < len(l.src)-l.off {
		c := l.src[l.off+i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == '\'' {
			return l.src[l.off : l.off+i+1], i + 1, nil
		}
		if c == '\n' {
			break
		}
		i++
	}
	return "", 0, &Diagnostic{Code: "lex", Pos: l.pos(), Msg: "unterminated rune literal"}
}

// decodeString interprets the body of a double-quoted literal (without the
// quotes) using Go escape rules.
func decodeString(text string) (string, error) {
	if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' {
		return "", fmt.Errorf("malformed string literal %q", text)
	}
	s, err := strconv.Unquote(text)
	if err != nil {
		return "", err
	}
	return s, nil
}

// decodeRune interprets a single-quoted literal and returns its code point.
func decodeRune(text string) (rune, error) {
	if len(text) < 3 || text[0] != '\'' || text[len(text)-1] != '\'' {
		return 0, fmt.Errorf("malformed rune literal %q", text)
	}
	body := text[1 : len(text)-1]
	if len(body) == 1 {
		return rune(body[0]), nil
	}
	// Use Go's unquote through a quoted form; strconv.Unquote on a
	// single-quoted rune returns the one-character string.
	s, err := strconv.Unquote(text)
	if err != nil {
		return 0, err
	}
	if utf8.RuneCountInString(s) != 1 {
		return 0, fmt.Errorf("rune literal %q holds %d characters", text, utf8.RuneCountInString(s))
	}
	r, _ := utf8.DecodeRuneInString(s)
	return r, nil
}
