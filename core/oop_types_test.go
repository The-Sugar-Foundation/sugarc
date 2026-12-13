package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestUserDefinedStructAndClassTypes(t *testing.T) {
	src := `struct Point:
  int x
  int y

class Account:
  string owner
  double balance

int total(Point p):
  return p.x + p.y

int main():
  Point p = Point(10, 20)
  Account a = Account("Ada", 125.50)
  puts(a.balance)
  return total(p)
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatalf("user-defined types should compile: %v", err)
	}
	for _, want := range []string{
		"typedef struct Point",
		"typedef struct Account",
		"int total(Point p)",
		"const Point p = (Point){10, 20};",
		"const Account a = (Account){\"Ada\", 125.50};",
		"(p.x)",
	} {
		if !strings.Contains(c, want) {
			t.Errorf("generated C is missing %q:\n%s", want, c)
		}
	}
}

func TestUserDefinedTypesCompileWithGCC(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc is not installed")
	}
	src := `struct Point:
  int x
  int y

class Account:
  string owner
  double balance

int sum(Point p):
  return p.x + p.y

int main():
  Point p = Point(10, 20)
  Account a = Account("Ada", 125.50)
  puts(a.balance)
  return sum(p)
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cFile := filepath.Join(dir, "main.c")
	bin := filepath.Join(dir, "main")
	if err := os.WriteFile(cFile, []byte(c), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("gcc", "-std=c99", cFile, "-o", bin).CombinedOutput()
	if err != nil {
		t.Fatalf("generated C did not compile: %v\n%s\n%s", err, out, c)
	}
}
