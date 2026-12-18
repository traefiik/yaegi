package assert

import "testing"

func TestEval(t *testing.T) {
	cases := []struct {
		expr    string
		env     map[string]any
		want    bool
		wantErr bool
	}{
		{"n > 0", map[string]any{"n": 2}, true, false},
		{"n > 0", map[string]any{"n": 0}, false, false},
		{`status == "complete"`, map[string]any{"status": "complete"}, true, false},
		{"len(xs) == 2", map[string]any{"xs": []string{"a", "b"}}, true, false},
		{"flag && n >= 1", map[string]any{"flag": true, "n": 1}, true, false},
		{"n", map[string]any{"n": 2}, false, true},
		{"missing", map[string]any{"n": 2}, false, true},
	}
	for _, c := range cases {
		got, err := Eval(c.expr, c.env)
		if (err != nil) != c.wantErr {
			t.Fatalf("Eval(%q) error = %v, wantErr %v", c.expr, err, c.wantErr)
		}
		if !c.wantErr && got != c.want {
			t.Fatalf("Eval(%q) = %v, want %v", c.expr, got, c.want)
		}
	}
}

func TestEvalFunc(t *testing.T) {
	env := map[string]any{
		"size":  2,
		"valid": func(s string) bool { return s == "ok" },
	}
	if got, err := Eval(`valid("ok") && size == 2`, env); err != nil || !got {
		t.Fatalf("Eval with func env = %v, %v; want true", got, err)
	}
	if got, err := Eval(`valid("nope")`, env); err != nil || got {
		t.Fatalf("Eval with func env = %v, %v; want false", got, err)
	}
}

func TestEvalAll(t *testing.T) {
	env := map[string]any{"n": 1}
	if err := EvalAll([]string{"n == 1", "n < 5"}, env); err != nil {
		t.Fatalf("EvalAll: %v", err)
	}
	if err := EvalAll([]string{"n == 1", "n > 5"}, env); err == nil {
		t.Fatal("EvalAll accepted a false assertion")
	}
	if err := EvalAll([]string{"n == 1", "n +"}, env); err == nil {
		t.Fatal("EvalAll accepted an invalid expression")
	}
}
