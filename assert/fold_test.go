package assert

import "testing"

func TestFoldConstants(t *testing.T) {
	cases := map[string]string{
		"1 + 1 == 2":        "true",
		"2 * 3 < 5":         "false",
		`"a" + "b" == "ab"`: "true",
		"!false":            "true",
		"-1 < 0":            "true",
		"10 % 3 == 1":       "true",
		"1 / 2 == 0":        "true",
		"1.5 * 2 == 3.0":    "true",
	}
	for src, want := range cases {
		e, err := parseExpr(src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if got := String(Fold(e)); got != want {
			t.Fatalf("Fold(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestFoldIdentities(t *testing.T) {
	for src, want := range map[string]string{
		"true && ok":  "ok",
		"false && ok": "false",
		"true || ok":  "true",
		"false || ok": "ok",
		"ok && true":  "ok",
		"ok || false": "ok",
	} {
		e, err := parseExpr(src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if got := String(Fold(e)); got != want {
			t.Fatalf("Fold(%q) = %q, want %q", src, got, want)
		}
	}
}

func TestFoldKeepsVariables(t *testing.T) {
	e, err := parseExpr("n > 0 && 1 + 1 == 2")
	if err != nil {
		t.Fatal(err)
	}
	if got := String(Fold(e)); got != "(n > 0)" {
		t.Fatalf("Fold = %q", got)
	}
}

func TestFoldDoesNotFoldDivisionByZero(t *testing.T) {
	e, err := parseExpr("1 / 0 == 0")
	if err != nil {
		t.Fatal(err)
	}
	folded := Fold(e)
	if _, ok := folded.(*BoolLit); ok {
		t.Fatalf("division by zero folded to %v", folded)
	}
}
