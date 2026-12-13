package oop

import (
	"strings"
	"testing"
)

func TestEmitEnumExplicitAndImplicitDiscriminants(t *testing.T) {
	got := EmitEnumC99(EnumDecl{
		Name:     "Status",
		Variants: []string{"Pending", "Active", "Closed", "Archived"},
		Values:   []int64{4, -1, 12, -1},
	})
	for _, want := range []string{
		"Status_Pending = 4", "Status_Active = 5",
		"Status_Closed = 12", "Status_Archived = 13",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in generated enum:\n%s", want, got)
		}
	}
}
