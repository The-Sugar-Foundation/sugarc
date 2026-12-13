package borrow

import (
	"fmt"
	"strings"
)

// ExprChecker abstracts expression validation and C99 lowering so `borrow` stays decoupled.
type ExprChecker interface {
	CheckAndEmitExpr(expr any, buf *Buffer) (string, error)
}

// StmtNode abstracts AST statements visited by the checker/emitter.
type StmtNode interface{}

// DeclInfo describes a variable declaration for the borrow buffer.
type DeclInfo struct {
	Name string
	Kind SlotKind
	Init any
}

// IfInfo describes a conditional block.
type IfInfo struct {
	Cond any
	Then []StmtNode
	Else []StmtNode
}

// LoopInfo describes a loop block.
type LoopInfo struct {
	Body []StmtNode
}

// ReturnInfo describes a return/loop-exit statement.
type ReturnInfo struct {
	HasExpr bool
	Expr    any
}

// FunctionPlan holds the statements and metadata for one Sugar function.
type FunctionPlan struct {
	Name string
	Body []StmtNode
}

// EmitCleanup writes C99 `free(...)` calls for active owned variables.
func EmitCleanup(buf *Buffer, indent string) string {
	var b strings.Builder
	for _, name := range buf.OwnedNamesInReverse() {
		b.WriteString(fmt.Sprintf("%sfree(%s);\n", indent, name))
	}
	return b.String()
}

// EmitFunctionBody checks ownership/borrows and emits C99 statements for a function body.
func EmitFunctionBody(
	fn FunctionPlan,
	buf *Buffer,
	indent string,
	exprChk ExprChecker,
	emitDecl func(decl DeclInfo, initC99 string, indent string) (string, error),
	emitReturn func(ret ReturnInfo, fnName string, inLoop bool, indent string, emitExpr func(any) (string, error), cleanup func(string) string) (string, error),
	emitCustom func(node StmtNode, ind string, emitExpr func(any) (string, error)) (string, bool, error),
) (string, error) {
	var emitExpr func(e any) (string, error)
	emitExpr = func(e any) (string, error) {
		return exprChk.CheckAndEmitExpr(e, buf)
	}

	cleanup := func(ind string) string {
		return EmitCleanup(buf, ind)
	}

	var emitStmts func(stmts []StmtNode, ind string, inLoop bool) (string, error)
	emitStmts = func(stmts []StmtNode, ind string, inLoop bool) (string, error) {
		var b strings.Builder
		for _, s := range stmts {
			if emitCustom != nil {
				customOut, handled, err := emitCustom(s, ind, emitExpr)
				if err != nil {
					return "", err
				}
				if handled {
					b.WriteString(customOut)
					continue
				}
			}

			switch st := s.(type) {
			case DeclInfo:
				initCode, err := emitExpr(st.Init)
				if err != nil {
					return "", err
				}
				if err := buf.Declare(st.Name, st.Kind); err != nil {
					return "", err
				}
				line, err := emitDecl(st, initCode, ind)
				if err != nil {
					return "", err
				}
				b.WriteString(line)
			case ReturnInfo:
				line, err := emitReturn(st, fn.Name, inLoop, ind, emitExpr, cleanup)
				if err != nil {
					return "", err
				}
				b.WriteString(line)
			case LoopInfo:
				b.WriteString(fmt.Sprintf("%sint _sugar_loop_ret = 0;\n", ind))
				b.WriteString(fmt.Sprintf("%swhile (1) {\n", ind))
				body, err := emitStmts(st.Body, ind+"    ", true)
				if err != nil {
					return "", err
				}
				b.WriteString(body)
				b.WriteString(fmt.Sprintf("%s}\n", ind))
			case IfInfo:
				condCode, err := emitExpr(st.Cond)
				if err != nil {
					return "", err
				}
				b.WriteString(fmt.Sprintf("%sif (%s) {\n", ind, condCode))
				thenCode, err := emitStmts(st.Then, ind+"    ", inLoop)
				if err != nil {
					return "", err
				}
				b.WriteString(thenCode)
				b.WriteString(fmt.Sprintf("%s}", ind))
				if len(st.Else) > 0 {
					b.WriteString(" else {\n")
					elseCode, err := emitStmts(st.Else, ind+"    ", inLoop)
					if err != nil {
						return "", err
					}
					b.WriteString(elseCode)
					b.WriteString(fmt.Sprintf("%s}", ind))
				}
				b.WriteString("\n")
			default:
				return "", fmt.Errorf("unsupported statement node %T", s)
			}
		}
		return b.String(), nil
	}

	return emitStmts(fn.Body, indent, false)
}
