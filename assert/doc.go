// Package assert evaluates boolean Go expressions over a small set of named
// values. It backs the "x-assertions" schema extension: cross-field
// constraints that JSON Schema cannot express are written as Go expressions
// next to the schema and checked with the embedded interpreter.
//
// # Pipeline
//
// An assertion goes through five stages before anything is executed:
//
//		source ──lex──▶ tokens ──parse──▶ AST ──check──▶ typed AST
//		       ──fold──▶ optimised AST ──lower──▶ canonical Go source ──▶ yaegi
//
//	  - The lexer (token.go) and parser (parser.go) implement a small Go
//	    expression subset: literals, identifiers, arithmetic and comparison
//	    operators, && and ||, calls to named predicates, and indexing.
//	  - The checker (checker.go) binds identifiers against a TypeEnv
//	    (scope.go), applies the operator typing rules (types.go) and rejects
//	    expressions that cannot produce a boolean.
//	  - Fold (fold.go) collapses constant subexpressions and applies the
//	    boolean identities that hold for every environment.
//	  - Lower (lower.go) prints the typed tree back into canonical Go source,
//	    inserting the float64 conversions the checker accepted implicitly.
//	  - The backend (backend.go) binds the environment into a fresh yaegi
//	    interpreter and evaluates the lowered expression.
//
// Compile (plan.go) runs the first four stages for a whole rule set and
// returns a Program with per-rule dependency metadata; Eval and EvalAll are
// the convenience entry points that compile and run in one call.
package assert
