package assert

import (
	"errors"
	"testing"
)

func TestCompileDependencies(t *testing.T) {
	env := mustEnv(t, map[string]any{
		"n": 1, "limit": 3, "flag": true, "xs": []string{"a"},
		"valid": func(s string) bool { return s == "ok" },
	})
	prog, err := Compile([]string{
		"n > 0",
		"n <= limit && flag",
		"len(xs) == 1 && valid(\"ok\")",
		"true",
	}, env)
	if err != nil {
		t.Fatal(err)
	}
	if prog.Len() != 4 {
		t.Fatalf("Len = %d", prog.Len())
	}
	if got, want := prog.Entry(0).Deps, []string{"n"}; len(got) != 1 || got[0] != want[0] {
		t.Fatalf("deps(0) = %v", got)
	}
	if e := prog.Entry(1); !e.DependsOn("n") || !e.DependsOn("limit") || !e.DependsOn("flag") || e.DependsOn("xs") {
		t.Fatalf("deps(1) = %v", e.Deps)
	}
	if got := prog.Entry(2).Deps; len(got) != 2 || got[0] != "valid" || got[1] != "xs" {
		t.Fatalf("deps(2) = %v", got)
	}
	if got := prog.Entry(3).Deps; len(got) != 0 {
		t.Fatalf("deps(3) = %v", got)
	}
	if got := prog.Requires(); len(got) != 5 {
		t.Fatalf("Requires = %v", got)
	}
}

func TestProgramEvalAll(t *testing.T) {
	env := map[string]any{"n": 2}
	envTypes := mustEnv(t, env)
	prog, err := Compile([]string{"n > 0", "n < 5"}, envTypes)
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.EvalAll(env); err != nil {
		t.Fatal(err)
	}
	fail, err := Compile([]string{"n > 0", "n > 5"}, envTypes)
	if err != nil {
		t.Fatal(err)
	}
	err = fail.EvalAll(env)
	var fa *failedAssertion
	if !errors.As(err, &fa) {
		t.Fatalf("EvalAll error = %v, want failedAssertion", err)
	}
	if err.Error() != "assert: failed: n > 5" {
		t.Fatalf("message = %q", err.Error())
	}
	if idx, err := fail.Evaluate(env); idx != 1 || !errors.As(err, &fa) {
		t.Fatalf("Evaluate = %d, %v", idx, err)
	}
}

func TestProgramEnvMismatch(t *testing.T) {
	envTypes := mustEnv(t, map[string]any{"n": 1})
	prog, err := Compile([]string{"n > 0"}, envTypes)
	if err != nil {
		t.Fatal(err)
	}
	if err := prog.EvalAll(map[string]any{}); err == nil {
		t.Fatal("missing env accepted")
	}
	if err := prog.EvalAll(map[string]any{"n": "text"}); err == nil {
		t.Fatal("type-changed env accepted")
	}
	if err := prog.EvalAll(map[string]any{"n": 5, "extra": true}); err != nil {
		t.Fatalf("extra env name rejected: %v", err)
	}
}

func TestCompileErrorsCarrySource(t *testing.T) {
	env := mustEnv(t, map[string]any{"n": 1})
	_, err := Compile([]string{"n > 0", "n >"}, env)
	if err == nil {
		t.Fatal("compile accepted malformed rule")
	}
	var d *Diagnostic
	if !errors.As(err, &d) || d.Expr != "n >" || d.Code != "parse" {
		t.Fatalf("err = %v", err)
	}
}

func TestValidate(t *testing.T) {
	env := mustEnv(t, map[string]any{"n": 1})
	if err := Validate([]string{"n > 0"}, env); err != nil {
		t.Fatal(err)
	}
	if err := Validate([]string{"n >"}, env); err == nil {
		t.Fatal("Validate accepted a syntax error")
	}
}

func TestEvalAllCompilesFirst(t *testing.T) {
	// A later syntax error must fail even when an earlier rule is false.
	if err := EvalAll([]string{"n > 1", "n > 5", "n +"}, map[string]any{"n": 2}); err == nil {
		t.Fatal("expected a compile error")
	}
	if err := EvalAll([]string{"n > 1", "n > 5"}, map[string]any{"n": 2}); err == nil || err.Error() != "assert: failed: n > 5" {
		t.Fatalf("err = %v", err)
	}
}

func TestEvalWithFuncPredicate(t *testing.T) {
	env := map[string]any{
		"size":  2,
		"valid": func(s string) bool { return s == "ok" },
	}
	if ok, err := Eval(`valid("ok") && size == 2`, env); err != nil || !ok {
		t.Fatalf("Eval = %v, %v", ok, err)
	}
	if ok, err := Eval(`valid("nope")`, env); err != nil || ok {
		t.Fatalf("Eval = %v, %v", ok, err)
	}
}
