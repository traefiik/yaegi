package assert

// checker assigns a type to every node of one expression tree and enforces
// the language's type rules before anything reaches the interpreter. Catching
// a broken rule at compile time turns what used to be an interpreter failure
// into a positioned diagnostic.
type checker struct {
	env   *TypeEnv
	types map[Expr]typ
}

func newChecker(env *TypeEnv) *checker {
	if env == nil {
		env = NewTypeEnv()
	}
	return &checker{env: env, types: map[Expr]typ{}}
}

// typeOf returns the type recorded for a node after check ran.
func (c *checker) typeOf(e Expr) typ { return c.types[e] }

// check type-checks e and records the type of every subexpression.
func (c *checker) check(e Expr) (typ, error) {
	t, err := c.checkInner(e)
	if err != nil {
		return typ{}, err
	}
	c.types[e] = t
	return t, nil
}

func (c *checker) checkInner(e Expr) (typ, error) {
	switch n := e.(type) {
	case *IntLit, *RuneLit:
		return typ{kind: kindInt}, nil
	case *FloatLit:
		return typ{kind: kindFloat}, nil
	case *StringLit:
		return typ{kind: kindString}, nil
	case *BoolLit:
		return typ{kind: kindBool}, nil
	case *NilLit:
		return typ{kind: kindAny}, nil
	case *Ident:
		t, ok := c.env.Lookup(n.Name)
		if !ok {
			return typ{}, diagnostic("unknown", n.Pos,
				"unknown identifier %q; environment provides %v", n.Name, c.env.Names())
		}
		return t, nil
	case *ParenExpr:
		return c.check(n.X)
	case *UnaryExpr:
		return c.checkUnary(n)
	case *BinaryExpr:
		return c.checkBinary(n)
	case *CallExpr:
		return c.checkCall(n)
	case *IndexExpr:
		return c.checkIndex(n)
	}
	return typ{}, diagnostic("type", position{}, "unsupported %s", nodeKind(e))
}

func (c *checker) checkUnary(n *UnaryExpr) (typ, error) {
	t, err := c.check(n.X)
	if err != nil {
		return typ{}, err
	}
	switch n.Op {
	case "!":
		if !isAnyOr(t.kind, kindBool) {
			return typ{}, diagnostic("type", n.Pos, "operator ! expects bool, got %s", t)
		}
		return typ{kind: kindBool}, nil
	case "-", "+":
		if !isNumeric(t.kind) {
			return typ{}, diagnostic("type", n.Pos, "operator %s expects a number, got %s", n.Op, t)
		}
		return t, nil
	}
	return typ{}, diagnostic("type", n.Pos, "unknown unary operator %q", n.Op)
}

func (c *checker) checkBinary(n *BinaryExpr) (typ, error) {
	lt, err := c.check(n.X)
	if err != nil {
		return typ{}, err
	}
	rt, err := c.check(n.Y)
	if err != nil {
		return typ{}, err
	}
	switch n.Op {
	case "&&", "||":
		if !isAnyOr(lt.kind, kindBool) || !isAnyOr(rt.kind, kindBool) {
			return typ{}, diagnostic("type", n.Pos, "operator %s expects bool operands, got %s and %s", n.Op, lt, rt)
		}
		return typ{kind: kindBool}, nil
	case "==", "!=":
		if !comparableTypes(lt, rt) {
			return typ{}, diagnostic("type", n.Pos, "cannot compare %s with %s using %s", lt, rt, n.Op)
		}
		return typ{kind: kindBool}, nil
	case "<", "<=", ">", ">=":
		if !orderedTypes(lt, rt) {
			return typ{}, diagnostic("type", n.Pos, "%s cannot order %s and %s", n.Op, lt, rt)
		}
		return typ{kind: kindBool}, nil
	case "+":
		if lt.kind == kindString || rt.kind == kindString {
			if !(isAnyOr(lt.kind, kindString) && isAnyOr(rt.kind, kindString)) {
				return typ{}, diagnostic("type", n.Pos, "operator + cannot add %s and %s", lt, rt)
			}
			return typ{kind: kindString}, nil
		}
		if !isNumeric(lt.kind) || !isNumeric(rt.kind) {
			return typ{}, diagnostic("type", n.Pos, "operator + cannot add %s and %s", lt, rt)
		}
		return numericJoin(lt, rt), nil
	case "-", "*", "/":
		if !isNumeric(lt.kind) || !isNumeric(rt.kind) {
			return typ{}, diagnostic("type", n.Pos, "operator %s expects numbers, got %s and %s", n.Op, lt, rt)
		}
		return numericJoin(lt, rt), nil
	case "%":
		if !isNumeric(lt.kind) || !isNumeric(rt.kind) {
			return typ{}, diagnostic("type", n.Pos, "operator %% expects integers, got %s and %s", lt, rt)
		}
		if lt.kind == kindFloat || rt.kind == kindFloat {
			return typ{}, diagnostic("type", n.Pos, "operator %% expects integers, got %s and %s", lt, rt)
		}
		return typ{kind: kindInt}, nil
	}
	return typ{}, diagnostic("type", n.Pos, "unknown binary operator %q", n.Op)
}

func (c *checker) checkCall(n *CallExpr) (typ, error) {
	if n.Name == "len" {
		if len(n.Args) != 1 {
			return typ{}, diagnostic("arity", n.Pos, "len expects 1 argument, got %d", len(n.Args))
		}
		at, err := c.check(n.Args[0])
		if err != nil {
			return typ{}, err
		}
		if at.kind != kindSlice && at.kind != kindString && at.kind != kindAny {
			return typ{}, diagnostic("type", n.Pos, "len expects a string or slice, got %s", at)
		}
		return typ{kind: kindInt}, nil
	}
	t, ok := c.env.Lookup(n.Name)
	if !ok {
		return typ{}, diagnostic("unknown", n.Pos,
			"unknown predicate %q; environment provides %v", n.Name, c.env.Names())
	}
	if t.kind != kindFunc || t.sig == nil {
		return typ{}, diagnostic("type", n.Pos, "%q is not callable (%s)", n.Name, t)
	}
	limit := len(t.sig.params)
	switch {
	case t.sig.variadic && len(n.Args) < limit-1:
		return typ{}, diagnostic("arity", n.Pos, "%s expects at least %d arguments, got %d", n.Name, limit-1, len(n.Args))
	case !t.sig.variadic && len(n.Args) != limit:
		return typ{}, diagnostic("arity", n.Pos, "%s expects %d arguments, got %d", n.Name, limit, len(n.Args))
	}
	for i, a := range n.Args {
		at, err := c.check(a)
		if err != nil {
			return typ{}, err
		}
		idx := i
		if idx >= limit {
			idx = limit - 1
		}
		if limit > 0 && !assignable(at, t.sig.params[idx]) {
			return typ{}, diagnostic("type", n.Pos, "argument %d of %s has type %s, want %s", i+1, n.Name, at, t.sig.params[idx])
		}
	}
	if len(t.sig.results) == 1 {
		return t.sig.results[0], nil
	}
	return typ{kind: kindAny}, nil
}

func (c *checker) checkIndex(n *IndexExpr) (typ, error) {
	xt, err := c.check(n.X)
	if err != nil {
		return typ{}, err
	}
	it, err := c.check(n.Index)
	if err != nil {
		return typ{}, err
	}
	if it.kind != kindInt && it.kind != kindAny {
		return typ{}, diagnostic("type", n.Pos, "index must be an integer, got %s", it)
	}
	switch xt.kind {
	case kindString:
		// Indexing a string yields its byte, an integer for comparisons
		// against rune literals.
		return typ{kind: kindInt}, nil
	case kindSlice:
		if xt.elem != nil {
			return *xt.elem, nil
		}
		return typ{kind: kindAny}, nil
	case kindAny:
		return typ{kind: kindAny}, nil
	}
	return typ{}, diagnostic("type", n.Pos, "cannot index %s", xt)
}
