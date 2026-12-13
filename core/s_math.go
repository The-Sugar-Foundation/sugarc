package core

import "fmt"

// UnaryMathExpr represents unary arithmetic or bitwise operations (`-x`, `~x`).
type UnaryMathExpr struct {
	Op   string // "-", "~"
	Expr Expr
}

// BinaryMathExpr represents binary arithmetic, bitwise, or comparison operations
// following C99/Rust/C++ integer rules.
type BinaryMathExpr struct {
	Op    string
	Left  Expr
	Right Expr
}

// MathBuiltinExpr represents built-in integer math or checked-overflow helpers:
// `abs(x)`, `min(a, b)`, `max(a, b)`, `clamp(x, lo, hi)`,
// `checked_add(a, b)`, `checked_sub(a, b)`, `checked_mul(a, b)`.
type MathBuiltinExpr struct {
	Func string
	Args []Expr
}

// IsMathBinaryOp reports whether an operator belongs to Sugar's math/bitwise/comparison set.
func IsMathBinaryOp(op string) bool {
	switch op {
	case "+", "-", "*", "/", "%",
		"&", "|", "^", "<<", ">>",
		">", "<", ">=", "<=", "==", "!=":
		return true
	default:
		return false
	}
}

// IsMathBuiltin reports whether a function name is a built-in integer math helper.
func IsMathBuiltin(name string) bool {
	switch name {
	case "abs", "min", "max", "clamp", "checked_add", "checked_sub", "checked_mul":
		return true
	default:
		return false
	}
}

// EmitMathRuntimeHelpers emits C99 helper functions for built-in math and checked overflow.
func EmitMathRuntimeHelpers() string {
	return `static int sugar_abs_int(int x) {
    return x < 0 ? -x : x;
}

static int sugar_min_int(int a, int b) {
    return a < b ? a : b;
}

static int sugar_max_int(int a, int b) {
    return a > b ? a : b;
}

static int sugar_clamp_int(int x, int lo, int hi) {
    if (x < lo) return lo;
    if (x > hi) return hi;
    return x;
}

static int sugar_checked_add_int(int a, int b) {
    if ((b > 0 && a > INT_MAX - b) || (b < 0 && a < INT_MIN - b)) {
        fprintf(stderr, "sugar: integer overflow in checked_add\n");
        exit(1);
    }
    return a + b;
}

static int sugar_checked_sub_int(int a, int b) {
    if ((b < 0 && a > INT_MAX + b) || (b > 0 && a < INT_MIN + b)) {
        fprintf(stderr, "sugar: integer overflow in checked_sub\n");
        exit(1);
    }
    return a - b;
}

static int sugar_checked_mul_int(int a, int b) {
    if (a > 0 && b > 0 && a > INT_MAX / b) {
        fprintf(stderr, "sugar: integer overflow in checked_mul\n");
        exit(1);
    }
    if (a > 0 && b < 0 && b < INT_MIN / a) {
        fprintf(stderr, "sugar: integer overflow in checked_mul\n");
        exit(1);
    }
    if (a < 0 && b > 0 && a < INT_MIN / b) {
        fprintf(stderr, "sugar: integer overflow in checked_mul\n");
        exit(1);
    }
    if (a < 0 && b < 0 && (a == INT_MIN || b == INT_MIN || -a > INT_MAX / -b)) {
        fprintf(stderr, "sugar: integer overflow in checked_mul\n");
        exit(1);
    }
    return a * b;
}

`
}

// EmitUnaryMath lowers unary `-` and `~` into C99.
// Bitwise NOT casts to unsigned int first to avoid sign-bit undefinedness in C99.
func EmitUnaryMath(u UnaryMathExpr, emitExpr func(Expr) (string, error)) (string, error) {
	inner, err := emitExpr(u.Expr)
	if err != nil {
		return "", err
	}
	switch u.Op {
	case "-":
		return fmt.Sprintf("(-%s)", inner), nil
	case "~":
		return fmt.Sprintf("(int)(~((unsigned int)(%s)))", inner), nil
	case "!":
		return fmt.Sprintf("(!(%s))", inner), nil
	default:
		return "", fmt.Errorf("unsupported unary math operator %q", u.Op)
	}
}

// EmitBinaryMath lowers binary math, bitwise, and comparison expressions into C99.
func EmitBinaryMath(b BinaryMathExpr, emitExpr func(Expr) (string, error)) (string, error) {
	if !IsMathBinaryOp(b.Op) {
		return "", fmt.Errorf("unsupported math operator %q", b.Op)
	}
	left, err := emitExpr(b.Left)
	if err != nil {
		return "", err
	}
	right, err := emitExpr(b.Right)
	if err != nil {
		return "", err
	}
	switch b.Op {
	case "<<", ">>":
		return fmt.Sprintf("(int)(((unsigned int)(%s)) %s ((unsigned int)(%s)))", left, b.Op, right), nil
	case "&", "|", "^":
		return fmt.Sprintf("(int)(((unsigned int)(%s)) %s ((unsigned int)(%s)))", left, b.Op, right), nil
	default:
		return fmt.Sprintf("(%s %s %s)", left, b.Op, right), nil
	}
}

// EmitMathBuiltin lowers built-in integer math and checked-overflow calls into C99.
func EmitMathBuiltin(m MathBuiltinExpr, emitExpr func(Expr) (string, error)) (string, error) {
	expectedArgs := map[string]int{
		"abs":         1,
		"min":         2,
		"max":         2,
		"clamp":       3,
		"checked_add": 2,
		"checked_sub": 2,
		"checked_mul": 2,
	}
	want, ok := expectedArgs[m.Func]
	if !ok {
		return "", fmt.Errorf("unknown math built-in %q", m.Func)
	}
	if len(m.Args) != want {
		return "", fmt.Errorf("%s expects %d arguments, got %d", m.Func, want, len(m.Args))
	}

	var cArgs []string
	for _, arg := range m.Args {
		code, err := emitExpr(arg)
		if err != nil {
			return "", err
		}
		cArgs = append(cArgs, code)
	}

	switch m.Func {
	case "abs":
		return fmt.Sprintf("sugar_abs_int(%s)", cArgs[0]), nil
	case "min":
		return fmt.Sprintf("sugar_min_int(%s, %s)", cArgs[0], cArgs[1]), nil
	case "max":
		return fmt.Sprintf("sugar_max_int(%s, %s)", cArgs[0], cArgs[1]), nil
	case "clamp":
		return fmt.Sprintf("sugar_clamp_int(%s, %s, %s)", cArgs[0], cArgs[1], cArgs[2]), nil
	case "checked_add":
		return fmt.Sprintf("sugar_checked_add_int(%s, %s)", cArgs[0], cArgs[1]), nil
	case "checked_sub":
		return fmt.Sprintf("sugar_checked_sub_int(%s, %s)", cArgs[0], cArgs[1]), nil
	case "checked_mul":
		return fmt.Sprintf("sugar_checked_mul_int(%s, %s)", cArgs[0], cArgs[1]), nil
	default:
		return "", fmt.Errorf("unknown math built-in %q", m.Func)
	}
}
