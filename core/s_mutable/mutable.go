package s_mutable

import (
	"fmt"
	"strings"
)

// CompoundAssignStmt represents `target <op> expr` where `<op>` is one of
// `=`, `+=`, `-=`, `*=`, `/=`, `%=`.
type CompoundAssignStmt struct {
	Target string
	Op     string // "=", "+=", "-=", "*=", "/=", "%="
	Expr   any
}

// IsCompoundAssignOp reports whether an operator is a valid Sugar assignment/compound-assignment operator.
func IsCompoundAssignOp(op string) bool {
	switch op {
	case "=", "+=", "-=", "*=", "/=", "%=":
		return true
	default:
		return false
	}
}

// BindingTable tracks mutability for variables declared in a function scope.
// All bindings are immutable by default unless declared with the `mutable` keyword.
type BindingTable struct {
	mutableByName map[string]bool
}

// NewBindingTable creates a mutability tracker for a function.
func NewBindingTable(capacity int) *BindingTable {
	if capacity < 8 {
		capacity = 8
	}
	return &BindingTable{
		mutableByName: make(map[string]bool, capacity),
	}
}

// Register records whether a newly declared variable is mutable.
func (bt *BindingTable) Register(name string, isMutable bool) {
	bt.mutableByName[name] = isMutable
}

// IsMutable reports whether a variable was declared with `mutable`.
func (bt *BindingTable) IsMutable(name string) (bool, bool) {
	m, ok := bt.mutableByName[name]
	return m, ok
}

// CheckMutate verifies that `name` exists and is declared `mutable` before mutating it.
func (bt *BindingTable) CheckMutate(name string) error {
	m, ok := bt.mutableByName[name]
	if !ok {
		return fmt.Errorf("cannot mutate unknown variable %q", name)
	}
	if !m {
		return fmt.Errorf("cannot assign to immutable variable %q; declare it with `mutable`", name)
	}
	return nil
}

// EmitCompoundAssign checks mutability and emits C99 code for `=` or compound assignments (`+=`, `-=`, `*=`, `/=`, `%=`).
func (bt *BindingTable) EmitCompoundAssign(
	st CompoundAssignStmt,
	isPointerTarget bool,
	indent string,
	emitExpr func(any) (string, error),
) (string, error) {
	if !IsCompoundAssignOp(st.Op) {
		return "", fmt.Errorf("unsupported assignment operator %q", st.Op)
	}
	if err := bt.CheckMutate(st.Target); err != nil {
		return "", err
	}
	rhs, err := emitExpr(st.Expr)
	if err != nil {
		return "", err
	}

	lhs := st.Target
	if isPointerTarget {
		lhs = fmt.Sprintf("(*%s)", st.Target)
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("%s%s %s %s;\n", indent, lhs, st.Op, rhs))
	return b.String(), nil
}
