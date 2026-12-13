package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseImportDeclarationLevels(t *testing.T) {
	tests := []struct {
		line  string
		kind  ImportKind
		alias string
	}{
		{"import bookeeper", ImportPackage, "Bookeeper"},
		{"import bookeeper.Bookeeper", ImportModule, "Bookeeper"},
		{"import bookeeper.Records", ImportModule, "Records"},
		{"import bookeeper.Records.find", ImportSymbol, "find"},
		{"import bookeeper.Records.find as lookup", ImportSymbol, "lookup"},
	}
	for _, tt := range tests {
		got, err := ParseImportDeclaration(tt.line, 4)
		if err != nil {
			t.Fatalf("%q: %v", tt.line, err)
		}
		if got.Kind != tt.kind || got.Alias != tt.alias {
			t.Errorf("%q: got kind=%v alias=%q", tt.line, got.Kind, got.Alias)
		}
	}
}

func TestParseImportDeclarationsPreservesOtherSource(t *testing.T) {
	src := "import bookeeper.Records\n\nint main():\n  return 0\n"
	imports, body, err := ParseImportDeclarations(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(imports) != 1 {
		t.Fatalf("expected 1 import, got %d", len(imports))
	}
	if !strings.Contains(body, "int main()") || strings.Contains(body, "import bookeeper") {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestModuleResolverLoadsDependenciesOnce(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "bookeeper")
	if err := os.MkdirAll(pkg, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(path, src string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "app.sugar"), "import bookeeper.Records\nint main():\n  return 0\n")
	write(filepath.Join(pkg, "Records.sugar"), "int create():\n  return 1\n")
	resolver := NewModuleResolver(dir)
	graph, err := resolver.Load(filepath.Join(dir, "app.sugar"))
	if err != nil {
		t.Fatal(err)
	}
	if len(graph.Ordered) != 2 {
		t.Fatalf("expected 2 modules, got %d", len(graph.Ordered))
	}
	if graph.Ordered[0].Name != "Records" {
		t.Fatalf("dependency should load first, got %q", graph.Ordered[0].Name)
	}
}

func TestModuleResolverDetectsCycles(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "pkg")
	if err := os.MkdirAll(pkg, 0755); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(pkg, "A.sugar")
	b := filepath.Join(pkg, "B.sugar")
	if err := os.WriteFile(a, []byte("import pkg.B\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("import pkg.A\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := NewModuleResolver(dir).Load(a)
	if err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("expected cycle error, got %v", err)
	}
}
