package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestStructMethodsAndThis(t *testing.T) {
	src := `struct Counter:
  mutable int value
  int get():
    return this.value
  int add(int amount):
    this.value = this.value + amount
    return this.value

int main():
  Counter c = Counter(4)
  c.add(3)
  return c.get()
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "Counter_add(Counter* this, int amount)") {
		t.Fatalf("missing method implementation:\n%s", c)
	}
	if !strings.Contains(c, "this->value") {
		t.Fatalf("missing this member access:\n%s", c)
	}
	if _, err := exec.LookPath("gcc"); err == nil {
		dir := t.TempDir()
		cf := filepath.Join(dir, "main.c")
		bin := filepath.Join(dir, "main")
		if err := os.WriteFile(cf, []byte(c), 0644); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("gcc", "-std=c99", cf, "-o", bin).CombinedOutput()
		if err != nil {
			t.Fatalf("gcc: %v\n%s\n%s", err, out, c)
		}
		if out, err = exec.Command(bin).CombinedOutput(); err != nil {
			if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 7 {
				t.Fatalf("run: %v %s", err, out)
			}
		}
	}
}

func TestNestedTypes(t *testing.T) {
	src := `struct Outer:
  struct Inner:
    int value
  enum State:
    Ready
    Done
  Inner child
  State state
  int value

int main():
  Outer_Inner item = Outer_Inner(7)
  return item.value
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "typedef struct Outer_Inner") || !strings.Contains(c, "typedef enum Outer_State") || !strings.Contains(c, "Outer_Inner child") || !strings.Contains(c, "Outer_State state") {
		t.Fatalf("nested declarations missing:\n%s", c)
	}
}

func TestClassMethodsAndThisCalls(t *testing.T) {
	src := `class Wallet:
  mutable int cents
  int balance():
    return this.cents
  int add(int amount):
    this.cents = this.cents + amount
    return this.balance()

int main():
  Wallet w = Wallet(100)
  return w.add(25)
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "Wallet_balance(Wallet* this)") || !strings.Contains(c, "Wallet_add(Wallet* this, int amount)") {
		t.Fatalf("class methods missing:\n%s", c)
	}
	if _, err := exec.LookPath("gcc"); err == nil {
		dir := t.TempDir()
		cf := filepath.Join(dir, "main.c")
		bin := filepath.Join(dir, "main")
		if err := os.WriteFile(cf, []byte(c), 0644); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("gcc", "-std=c99", cf, "-o", bin).CombinedOutput()
		if err != nil {
			t.Fatalf("gcc: %v\n%s\n%s", err, out, c)
		}
		if out, err = exec.Command(bin).CombinedOutput(); err != nil {
			if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 125 {
				t.Fatalf("run: %v %s", err, out)
			}
		}
	}
}

func TestThisMethodCallAsStatement(t *testing.T) {
	src := `struct Counter:
  mutable int value
  int get():
    return this.value
  int refresh():
    this.get()
    return this.value
int main():
  Counter c = Counter(8)
  return c.refresh()
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "Counter_get(this)") && !strings.Contains(c, "Counter_get(") {
		t.Fatalf("expected this.get() to emit a method call:\n%s", c)
	}
}

func TestEnumExplicitDiscriminants(t *testing.T) {
	src := `enum Status:
  Pending = 4
  Active
  Closed = 12
  Archived

int main():
  return 0
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Status_Pending = 4", "Status_Active = 5", "Status_Closed = 12", "Status_Archived = 13"} {
		if !strings.Contains(c, want) {
			t.Fatalf("missing %q in generated C:\n%s", want, c)
		}
	}
}

func TestEnumQualifiedVariantExpression(t *testing.T) {
	src := `enum Status:
  Pending = 4
  Active
  Closed

int main():
  Status status = Status.Pending
  if status == Status.Active:
    return 1
  return 0
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Status_Pending", "Status_Active"} {
		if !strings.Contains(c, want) {
			t.Fatalf("expected generated C to contain %q:\n%s", want, c)
		}
	}
}
