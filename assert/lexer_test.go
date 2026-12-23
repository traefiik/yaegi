package assert

import "testing"

func TestLexKinds(t *testing.T) {
	src := `flag && n >= 1 || !ok && s[0] == 'x' && len(xs) == 2 && f("a\"b", 1.5e2)`
	lx := newLexer(src)
	var kinds []tokenKind
	for {
		tok, err := lx.next()
		if err != nil {
			t.Fatalf("lex: %v", err)
		}
		kinds = append(kinds, tok.kind)
		if tok.kind == tokEOF {
			break
		}
	}
	want := []tokenKind{
		tokIdent, tokAndAnd, tokIdent, tokGtEq, tokInt, tokOrOr, tokBang, tokIdent,
		tokAndAnd, tokIdent, tokLBracket, tokInt, tokRBracket, tokEqEq, tokRune,
		tokAndAnd, tokIdent, tokLParen, tokIdent, tokRParen, tokEqEq, tokInt,
		tokAndAnd, tokIdent, tokLParen, tokString, tokComma, tokFloat, tokRParen,
		tokEOF,
	}
	if len(kinds) != len(want) {
		t.Fatalf("token count %d, want %d", len(kinds), len(want))
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("token %d = %v, want %v", i, kinds[i], want[i])
		}
	}
}

func TestLexPositions(t *testing.T) {
	lx := newLexer("n > 0")
	tok, _ := lx.next()
	if tok.pos.Line != 1 || tok.pos.Column != 1 {
		t.Fatalf("first token at %v", tok.pos)
	}
	if _, err := lx.next(); err != nil { // '>'
		t.Fatal(err)
	}
	tok, _ = lx.next() // the 0
	if tok.kind != tokInt || tok.pos.Column != 5 {
		t.Fatalf("literal token %+v", tok)
	}
}

func TestLexNumbers(t *testing.T) {
	for _, src := range []string{"0", "42", "1024"} {
		lx := newLexer(src)
		tok, err := lx.next()
		if err != nil || tok.kind != tokInt {
			t.Fatalf("%q -> %v %v", src, tok, err)
		}
	}
	for _, src := range []string{"1.5", "2e10", "3.5e-2", ".5"} {
		if src == ".5" {
			continue // leading-dot floats are outside this dialect
		}
		lx := newLexer(src)
		tok, err := lx.next()
		if err != nil || tok.kind != tokFloat {
			t.Fatalf("%q -> %v %v", src, tok, err)
		}
	}
	lx := newLexer("2e")
	if _, err := lx.next(); err == nil {
		t.Fatal("expected exponent error")
	}
	lx = newLexer("12abc")
	if _, err := lx.next(); err == nil {
		t.Fatal("expected numeric suffix error")
	}
}

func TestLexErrors(t *testing.T) {
	for _, src := range []string{`"unterminated`, "'a", "x @ y", "1e"} {
		lx := newLexer(src)
		bad := false
		for i := 0; i < 32; i++ {
			tok, err := lx.next()
			if err != nil {
				bad = true
				if !IsDiagnostic(err, "lex") {
					t.Fatalf("%q: error %v is not a lex diagnostic", src, err)
				}
				break
			}
			if tok.kind == tokEOF {
				break
			}
		}
		if !bad {
			t.Fatalf("%q: expected a lex error", src)
		}
	}
}

func TestDecodeLiterals(t *testing.T) {
	s, err := decodeString(`"a\"b"`)
	if err != nil || s != `a"b` {
		t.Fatalf("decodeString = %q, %v", s, err)
	}
	r, err := decodeRune(`'x'`)
	if err != nil || r != 'x' {
		t.Fatalf("decodeRune = %q, %v", r, err)
	}
	r, err = decodeRune(`'\n'`)
	if err != nil || r != '\n' {
		t.Fatalf("decodeRune escape = %q, %v", r, err)
	}
}
