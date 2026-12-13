package core

import (
	"fmt"
	"strings"
)

// LoopStmt represents an indented loop block in Sugar (`loop:`).
type LoopStmt struct {
	Body []Stmt
}

// EmitReturn lowers a ReturnStmt into C99 statements.
// When inLoop is true, an expressionless `return` exits the enclosing loop via `break`;
// when `return <expr>` appears inside a loop, it captures `_sugar_loop_ret` and breaks.
// Outside a loop, it cleans up owned locals and returns from the function.
func EmitReturn(
	st ReturnStmt,
	fnName string,
	returnCType string,
	inLoop bool,
	indent string,
	emitExpr func(Expr) (string, error),
	emitCleanup func(string) string,
) (string, error) {
	var b strings.Builder

	if inLoop {
		if st.HasExpr {
			val, err := emitExpr(st.Expr)
			if err != nil {
				return "", err
			}
			b.WriteString(fmt.Sprintf("%s_sugar_loop_ret = %s;\n", indent, val))
		}
		b.WriteString(fmt.Sprintf("%sbreak;\n", indent))
		return b.String(), nil
	}

	if st.HasExpr {
		val, err := emitExpr(st.Expr)
		if err != nil {
			return "", err
		}
		if returnCType == "" {
			returnCType = "int"
		}
		b.WriteString(fmt.Sprintf("%s%s _sugar_ret = %s;\n", indent, returnCType, val))
		b.WriteString(emitCleanup(indent))
		b.WriteString(fmt.Sprintf("%sreturn _sugar_ret;\n", indent))
		return b.String(), nil
	}

	b.WriteString(emitCleanup(indent))
	if fnName == "main" {
		b.WriteString(fmt.Sprintf("%sreturn 0;\n", indent))
	} else {
		b.WriteString(fmt.Sprintf("%sreturn;\n", indent))
	}
	return b.String(), nil
}
