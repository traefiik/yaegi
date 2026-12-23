package assert

import "testing"

func TestParsePrecedence(t *testing.T) {
	e, err := parseExpr("1 + 2 * 3 == 7 && ok")
	if err != nil {
		t.Fatal(err)
	}
	b, ok := e.(*BinaryExpr)
	if !ok || b.Op != "&&" {
		t.Fatalf("root = %T, want &&", e)
	}
	cmp, ok := b.X.(*BinaryExpr)
	if !ok || cmp.Op != "==" {
		t.Fatalf("left = %T, want ==", b.X)
	}
	add, ok := cmp.X.(*BinaryExpr)
	if !ok || add.Op != "+" {
		t.Fatalf("comparison left = %T, want +", cmp.X)
	}
	mul, ok := add.Y.(*BinaryExpr)
	if !ok || mul.Op != "*" {
		t.Fatalf("addition right = %T, want *", add.Y)
	}
	if got := String(e); got != "(((1 + (2 * 3)) == 7) && ok)" {
		t.Fatalf("String = %q", got)
	}
}

func TestParseUnaryAndParens(t *testing.T) {
	e, err := parseExpr("!(!ok) && -n < 0")
	if err != nil {
		t.Fatal(err)
	}
	if got := String(e); got != "(!!ok && (-n < 0))" {
		t.Fatalf("String = %q", got)
	}
}

func TestParseCallAndIndex(t *testing.T) {
	e, err := parseExpr(`len(xs) == 2 && s[0] == 'x' && valid("ok")`)
	if err != nil {
		t.Fatal(err)
	}
	v := 0
	Walk(e, func(n Expr) bool {
		switch n.(type) {
		case *CallExpr, *IndexExpr, *RuneLit:
			v++
		}
		return true
	})
	if v < 4 {
		t.Fatalf("walk saw %d interesting nodes", v)
	}
	if got := String(e); got != `(((len(xs) == 2) && (s[0] == 'x')) && valid("ok"))` {
		t.Fatalf("String = %q", got)
	}
}

func TestParseErrors(t *testing.T) {
	for _, src := range []string{
		"",
		"n +",
		"n == ",
		"(n == 1",
		"n == 1)",
		"len(xs",
		"a b",
		"xs[]",
		`f("a" "b")`,
		"5 * / 3",
	} {
		if _, err := parseExpr(src); err == nil {
			t.Fatalf("parseExpr(%q) accepted malformed input", src)
		} else if d, ok := err.(*Diagnostic); !ok || d.Code != "parse" {
			t.Fatalf("parseExpr(%q) error = %v, want parse diagnostic", src, err)
		}
	}
}

func TestParseRoundTrip(t *testing.T) {
	for _, src := range []string{
		"n > 0",
		`status == "complete"`,
		"len(xs) == 2",
		"flag && n >= 1",
		"x <= limit",
		`"a" < "b"`,
		"n*2 > 5",
		`len(s) > 0 && s[0] == 'x'`,
		`!found || len(list) > 0`,
	} {
		e1, err := parseExpr(src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		e2, err := parseExpr(String(e1))
		if err != nil {
			t.Fatalf("round trip of %q (%q): %v", src, String(e1), err)
		}
		if String(e1) != String(e2) {
			t.Fatalf("round trip changed %q -> %q", String(e1), String(e2))
		}
	}
}
