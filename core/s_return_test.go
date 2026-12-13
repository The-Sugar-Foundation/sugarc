package core

import (
	"strings"
	"testing"
)

func TestEmitReturnUsesDeclaredCType(t *testing.T) {
	code, err := EmitReturn(
		ReturnStmt{HasExpr: true, Expr: IntExpr{Val: "7"}},
		"sample",
		"double",
		false,
		"",
		func(Expr) (string, error) { return "7", nil },
		func(string) string { return "" },
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(code, "double _sugar_ret = 7;") {
		t.Fatalf("return temporary did not preserve declared type: %s", code)
	}
}
