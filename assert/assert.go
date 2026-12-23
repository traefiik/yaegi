package assert

import "errors"

// Eval evaluates expr with every entry of env bound as an identifier and
// reports whether the expression yields the boolean true.
//
// A false result is reported as (false, nil). Any failure to lex, parse,
// type-check or evaluate the expression is returned as an error.
func Eval(expr string, env map[string]any) (bool, error) {
	envTypes, err := InferEnv(env)
	if err != nil {
		return false, err
	}
	prog, err := Compile([]string{expr}, envTypes)
	if err != nil {
		return false, err
	}
	if err := prog.EvalAll(env); err != nil {
		var failed *failedAssertion
		if errors.As(err, &failed) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// EvalAll evaluates exprs in order and stops at the first expression that
// fails to compile, does not yield a boolean, or yields false. The returned
// error is "assert: failed: <expr>" for a false rule.
func EvalAll(exprs []string, env map[string]any) error {
	envTypes, err := InferEnv(env)
	if err != nil {
		return err
	}
	prog, err := Compile(exprs, envTypes)
	if err != nil {
		return err
	}
	return prog.EvalAll(env)
}

// Validate compiles exprs against env without evaluating them; it is the
// schema-loading entry point used when the assertion set is fixed ahead of
// the observations it will later be run against.
func Validate(exprs []string, env *TypeEnv) error {
	_, err := Compile(exprs, env)
	return err
}
