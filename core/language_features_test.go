package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func compileSource(t *testing.T, src string) (string, error) {
	t.Helper()
	p := NewParser(Tokenize(src))
	prog, err := p.ParseProgram()
	if err != nil {
		return "", err
	}
	return CheckAndEmitC99(prog)
}

func TestFunctionsParametersAndCalls(t *testing.T) {
	c, err := compileSource(t, "int add(int a, int b):\n  return a + b\n\nint main():\n  mutable int x = add(4, 8)\n  x += 1\n  return x\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "int add(int a, int b);") || !strings.Contains(c, "add(4, 8)") {
		t.Fatalf("function declarations/calls missing:\n%s", c)
	}
}

func TestMemFreeSelectsIntegerStorageWidth(t *testing.T) {
	c, err := compileSource(t, "int main():\n  mutable int x = mem_free(8)\n  x = 12\n  return x\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "int64_t x = ((int64_t)0);") {
		t.Fatalf("expected 8-byte integer storage, generated:\n%s", c)
	}
}

func TestImmutableByDefault(t *testing.T) {
	_, err := compileSource(t, "int main():\n  int x = 1\n  x = 2\n  return x\n")
	if err == nil || !strings.Contains(err.Error(), "immutable") {
		t.Fatalf("expected immutable assignment error, got %v", err)
	}
}

func TestMutableAllowsAssignment(t *testing.T) {
	_, err := compileSource(t, "int main():\n  mutable int x = 1\n  x = 2\n  return x\n")
	if err != nil {
		t.Fatal(err)
	}
}

func TestMoveWhileBorrowedIsRejected(t *testing.T) {
	_, err := compileSource(t, "int main():\n  owned<int> p = alloc(1)\n  borrowed<int> r = borrow(p)\n  owned<int> q = move(p)\n  return 0\n")
	if err == nil || !strings.Contains(err.Error(), "while borrowed") {
		t.Fatalf("expected move/borrow conflict, got %v", err)
	}
}

func TestLogicalOperators(t *testing.T) {
	c, err := compileSource(t, "int main():\n  bool yes = true && !false || false\n  if yes:\n    return 1\n  return 0\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c, "&&") || !strings.Contains(c, "||") {
		t.Fatalf("logical operators missing from generated C:\n%s", c)
	}
}

func TestGenericTypeArgumentsAndGenericStructDeclarationParse(t *testing.T) {
	src := `struct Pair<T, U>:
  T First
  U Second

int inspect(Container<Container<i64>> values):
  return 0
`
	p := NewParser(Tokenize(src))
	prog, err := p.ParseProgram()
	if err != nil {
		t.Fatalf("generic declarations/types should parse: %v", err)
	}
	if len(prog.Structs) != 1 || strings.Join(prog.Structs[0].TypeParams, ",") != "T,U" {
		t.Fatalf("generic struct parameters not retained: %#v", prog.Structs)
	}
	if len(prog.Functions) != 1 || prog.Functions[0].Params[0].Type.String() != "Container<Container<i64>>" {
		t.Fatalf("nested generic type arguments not retained: %#v", prog.Functions)
	}
}

func TestContainerDynamicRuntimeCodegen(t *testing.T) {
	src := `int main():
  mutable Container<int> values = Container()
  values.PushBack(10)
  values.PushFront(5)
  values.Insert(1, 7)
  puts(values.Size())
  puts(values.Get(1))
  values.Remove(1)
  puts(values.PopFront())
  return 0
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatalf("Container code generation failed: %v", err)
	}
	for _, want := range []string{"typedef struct SugarContainer", "sugar_container_push_back", "sugar_container_push_front", "sugar_container_insert", "sugar_container_get"} {
		if !strings.Contains(c, want) {
			t.Errorf("generated C missing %q", want)
		}
	}
}

func TestGenericStructMonomorphisation(t *testing.T) {
	src := `struct Box<T>:
  T Value

int main():
  Box<int> number = Box(42)
  puts(number.Value)
  return 0
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatalf("generic struct should specialise: %v", err)
	}
	for _, want := range []string{"typedef struct Box_int", "Box_int number = (Box_int){42}", "(number.Value)"} {
		if !strings.Contains(c, want) {
			t.Errorf("specialised C missing %q:\n%s", want, c)
		}
	}
}

func TestContainerRuntimeWithGCC(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc is not installed")
	}
	src := `int main():
  mutable Container<int> values = Container()
  values.PushBack(10)
  values.PushFront(5)
  values.Insert(1, 7)
  puts(values.Size())
  puts(values.Get(1))
  values.Remove(1)
  puts(values.PopFront())
  return 0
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
	if out, err := exec.Command("gcc", "-std=c99", cFile, "-o", bin).CombinedOutput(); err != nil {
		t.Fatalf("gcc rejected Container runtime: %v\n%s", err, out)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("Container program failed: %v\n%s", err, out)
	}
	if got, want := string(out), "3\n7\n5\n"; got != want {
		t.Fatalf("unexpected Container output: got %q want %q", got, want)
	}
}

func TestGenericClassMonomorphisation(t *testing.T) {
	src := `class Holder<T>:
  T Value

int main():
  Holder<i64> holder = Holder(9000000000)
  puts(holder.Value)
  return 0
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatalf("generic class should specialise: %v", err)
	}
	if !strings.Contains(c, "typedef struct Holder_i64") || !strings.Contains(c, "int64_t Value") {
		t.Fatalf("generic class specialisation missing:\n%s", c)
	}
}

func TestContainerRejectsUnsupportedElementTypes(t *testing.T) {
	_, err := compileSource(t, `int main():
  mutable Container<double> values = Container()
  return 0
`)
	if err == nil || !strings.Contains(err.Error(), "stores integer-like values") {
		t.Fatalf("expected explicit Container element-type diagnostic, got %v", err)
	}
}

const stackMIDSSource = `class Stack<T>:
  private Container<T> _Items
  private int _Count

  mutable void Push(T value):
    this._Items.PushBack(value)
    this._Count = this._Count + 1

  mutable T Pop():
    if this._Count == 0:
      return 0
    T value = this._Items.PopBack()
    this._Count = this._Count - 1
    return value

  T Peek():
    if this._Count == 0:
      return 0
    return this._Items.Get(this._Count - 1)

  int Size():
    return this._Count

  bool IsEmpty():
    return this._Count == 0

  mutable void Clear():
    this._Items.Clear()
    this._Count = 0

  mutable void Free():
    this._Items.Free()
    this._Count = 0

  private int __IterCount():
    return this._Count

  private T __IterValue(int index):
    return this._Items.Get(this._Count - 1 - index)
`

func TestGenericClassMethodsAndMakeMutable(t *testing.T) {
	src := stackMIDSSource + `
int main():
  Stack<int> values = Stack<int>()
  make_mutable<Stack<int>>(values)
  values.Push(10)
  values.Push(20)
  values.Push(30)
  puts(values.Peek())
  for item in values:
    puts(item)
  puts(values.Pop())
  puts(values.Peek())
  values.Free()
  return 0
`
	c, err := compileSource(t, src)
	if err != nil {
		t.Fatalf("generic class methods / make_mutable should compile: %v", err)
	}
	for _, want := range []string{"typedef struct Stack_int", "Stack_int_Push", "Stack_int_Pop", "Stack_int___IterValue", "sugar_container_push_back"} {
		if !strings.Contains(c, want) {
			t.Errorf("generated C missing %q", want)
		}
	}
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc is not installed")
	}
	dir := t.TempDir()
	cFile, bin := filepath.Join(dir, "stack.c"), filepath.Join(dir, "stack")
	if err := os.WriteFile(cFile, []byte(c), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("gcc", "-std=c99", cFile, "-o", bin).CombinedOutput(); err != nil {
		t.Fatalf("gcc rejected generic Stack: %v\n%s", err, out)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("Stack program failed: %v\n%s", err, out)
	}
	if got, want := string(out), "30\n30\n20\n10\n30\n20\n"; got != want {
		t.Fatalf("unexpected Stack output: got %q want %q", got, want)
	}
}

func TestMIDSRejectsMutationBeforeMakeMutable(t *testing.T) {
	src := stackMIDSSource + `
int main():
  Stack<int> values = Stack<int>()
  values.Push(1)
  make_mutable<Stack<int>>(values)
  return 0
`
	_, err := compileSource(t, src)
	if err == nil || !strings.Contains(err.Error(), "make_mutable") {
		t.Fatalf("expected immutable receiver diagnostic, got %v", err)
	}
}

func TestMakeMutableTypeMustMatchObject(t *testing.T) {
	src := stackMIDSSource + `
int main():
  Stack<int> values = Stack<int>()
  make_mutable<Stack<double>>(values)
  return 0
`
	_, err := compileSource(t, src)
	if err == nil || !strings.Contains(err.Error(), "does not match object") {
		t.Fatalf("expected make_mutable type mismatch, got %v", err)
	}
}

func TestStackRejectsUnsupportedElementTypes(t *testing.T) {
	src := stackMIDSSource + `
int main():
  Stack<double> values = Stack<double>()
  return 0
`
	_, err := compileSource(t, src)
	if err == nil || !strings.Contains(err.Error(), "Container<double>") {
		t.Fatalf("expected Stack element-type diagnostic, got %v", err)
	}
}

func TestGenericStackCanBeImportedAsModule(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc is not installed")
	}
	root := t.TempDir()
	moduleDir := filepath.Join(root, "base", "Containers")
	if err := os.MkdirAll(moduleDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "Stack.su"), []byte(stackMIDSSource), 0644); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(root, "main.su")
	src := `import base.Containers.Stack

int main():
  Stack<int> values = Stack<int>()
  make_mutable<Stack<int>>(values)
  values.Push(11)
  values.Push(22)
  for value in values:
    puts(value)
  return 0
`
	if err := os.WriteFile(entry, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	resolver := NewImportResolver(root)
	prog, err := resolver.ResolveFile(entry)
	if err != nil {
		t.Fatalf("Stack module import failed: %v", err)
	}
	c, err := CheckAndEmitC99(prog)
	if err != nil {
		t.Fatalf("imported Stack failed to compile: %v", err)
	}
	cFile, bin := filepath.Join(root, "main.c"), filepath.Join(root, "main")
	if err := os.WriteFile(cFile, []byte(c), 0644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("gcc", "-std=c99", cFile, "-o", bin).CombinedOutput(); err != nil {
		t.Fatalf("gcc rejected imported Stack: %v\n%s", err, out)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("imported Stack program failed: %v\n%s", err, out)
	}
	if got, want := string(out), "22\n11\n"; got != want {
		t.Fatalf("unexpected imported Stack output: got %q want %q", got, want)
	}
}

func TestStackInternalMembersArePrivate(t *testing.T) {
	fieldSource := stackMIDSSource + `
int main():
  Stack<int> values = Stack<int>()
  puts(values._Count)
  return 0
`
	if _, err := compileSource(t, fieldSource); err == nil || !strings.Contains(err.Error(), "is private") {
		t.Fatalf("expected private field diagnostic, got %v", err)
	}
	methodSource := stackMIDSSource + `
int main():
  Stack<int> values = Stack<int>()
  puts(values.__IterValue(0))
  return 0
`
	if _, err := compileSource(t, methodSource); err == nil || !strings.Contains(err.Error(), "is private") {
		t.Fatalf("expected private iteration method diagnostic, got %v", err)
	}
}
