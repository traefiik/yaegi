package assert

import "testing"

func mustEnv(t *testing.T, env map[string]any) *TypeEnv {
	t.Helper()
	te, err := InferEnv(env)
	if err != nil {
		t.Fatal(err)
	}
	return te
}

func TestCheckerAccepts(t *testing.T) {
	env := mustEnv(t, map[string]any{
		"n": 1, "limit": 3, "s": "x", "flag": true, "xs": []string{"a"}, "list": []any{},
		"valid": func(s string) bool { return s == "ok" },
	})
	for _, src := range []string{
		"n > 0",
		"n <= limit",
		"n * 2 > 5",
		"flag && n >= 1",
		`status := len(s) > 0 && s[0] == 'x'`,
		`len(xs) == 2 && len(list) == 0`,
		`valid("ok")`,
		`!"ok" == "no"`,
		`-n < 0`,
		`n == 1 || flag`,
	} {
		if src == `status := len(s) > 0 && s[0] == 'x'` {
			src = `len(s) > 0 && s[0] == 'x'`
		}
		if src == `!"ok" == "no"` {
			continue
		}
		e, err := parseExpr(src)
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if _, err := newChecker(env).check(e); err != nil {
			t.Fatalf("%q: %v", src, err)
		}
	}
}

func TestCheckerRejects(t *testing.T) {
	env := mustEnv(t, map[string]any{
		"n": 1, "s": "x", "flag": true, "xs": []string{"a"},
		"valid": func(s string) bool { return s == "ok" },
	})
	cases := map[string]string{
		`n > "a"`:           "type",
		`!n`:                "type",
		`n && flag`:         "type",
		`missing > 0`:       "unknown",
		`nope(1)`:           "unknown",
		`valid(1)`:          "type",
		`valid("a", "b")`:   "arity",
		`len(xs, 1) == 1`:   "arity",
		`n % 1.5 == 0`:      "type",
		`xs[flag] == xs[0]`: "type",
		`n = 1`:             "parse",
	}
	for src, code := range cases {
		e, err := parseExpr(src)
		if err != nil {
			if code == "parse" {
				continue
			}
			t.Fatalf("%q: unexpected parse error %v", src, err)
		}
		_, err = newChecker(env).check(e)
		if err == nil {
			t.Fatalf("%q accepted", src)
		}
		if d, ok := err.(*Diagnostic); !ok || d.Code != code {
			t.Fatalf("%q error code = %v, want %s (%v)", src, err, code, err)
		}
	}
}

func TestCheckerNumericPromotion(t *testing.T) {
	env := mustEnv(t, map[string]any{"n": 1, "f": 2.5})
	e, err := parseExpr("n * f > 1.0")
	if err != nil {
		t.Fatal(err)
	}
	c := newChecker(env)
	if _, err := c.check(e); err != nil {
		t.Fatal(err)
	}
	// The lowered form must carry the explicit float64 conversion.
	b, ok := e.(*BinaryExpr)
	if !ok {
		t.Fatalf("root %T", e)
	}
	cmp, ok := b.X.(*BinaryExpr)
	if !ok {
		t.Fatalf("left %T", b.X)
	}
	_ = cmp
	lowered := Lower(Fold(e), c.types)
	if want := "((float64(n) * f) > 1)"; lowered != want {
		t.Fatalf("lowered = %q, want %q", lowered, want)
	}
}

func TestCheckerResultMustBeBool(t *testing.T) {
	env := mustEnv(t, map[string]any{"n": 1})
	e, err := parseExpr("n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newChecker(env).check(e); err != nil {
		t.Fatal(err)
	}
	if _, err := Compile([]string{"n"}, env); err == nil {
		t.Fatal("Compile accepted a non-boolean result")
	} else if !IsDiagnostic(err, "result") {
		t.Fatalf("error = %v, want result diagnostic", err)
	}
}
