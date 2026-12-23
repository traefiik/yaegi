package assert

import "fmt"

// Diagnostic is the structured error type returned by every stage of the
// assertion pipeline: lexing, parsing, type checking, plan compilation and
// evaluation. Code names the failing stage so callers can classify errors
// without matching on message text.
type Diagnostic struct {
	Code string
	Pos  position
	Msg  string
	Expr string
}

func (d *Diagnostic) Error() string {
	where := ""
	if d.Pos.Line > 0 {
		where = fmt.Sprintf(" at %s", d.Pos)
	}
	if d.Expr != "" {
		return fmt.Sprintf("assert: %s: %s%s in %q", d.Code, d.Msg, where, d.Expr)
	}
	return fmt.Sprintf("assert: %s: %s%s", d.Code, d.Msg, where)
}

// diagnostic builds a Diagnostic for a node position.
func diagnostic(code string, pos position, format string, args ...any) *Diagnostic {
	return &Diagnostic{Code: code, Pos: pos, Msg: fmt.Sprintf(format, args...)}
}

// IsDiagnostic reports whether err is a Diagnostic with the given code.
func IsDiagnostic(err error, code string) bool {
	d, ok := err.(*Diagnostic)
	return ok && d.Code == code
}

// DiagnosticCodes lists the stable codes this package reports.
var DiagnosticCodes = []string{
	"lex",     // character that cannot start a token
	"parse",   // syntax error
	"type",    // type rule violation
	"unknown", // identifier not present in the environment
	"arity",   // wrong number of call arguments
	"result",  // expression does not produce a boolean
	"plan",    // plan compilation (ordering / size) failure
	"env",     // environment does not satisfy the compiled signature
	"eval",    // failure while the interpreter evaluates the lowered source
}
