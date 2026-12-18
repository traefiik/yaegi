package assert

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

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

func TestCorpus(t *testing.T) {
	f, err := os.Open("testdata/session.log")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	n := 0
	for sc.Scan() {
		var rec struct {
			Expr string         `json:"expr"`
			Env  map[string]any `json:"env"`
			Want *bool          `json:"want"`
		}
		if err := json.Unmarshal(sc.Bytes(), &rec); err != nil {
			t.Fatalf("corpus line: %v", err)
		}
		if rec.Expr == "" {
			continue
		}
		n++
		got, err := Eval(rec.Expr, rec.Env)
		if err != nil {
			t.Fatalf("Eval(%q): %v", rec.Expr, err)
		}
		if rec.Want != nil && got != *rec.Want {
			t.Errorf("Eval(%q) = %v, want %v", rec.Expr, got, *rec.Want)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("empty corpus")
	}
}
