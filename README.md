# sugarc - Sugar Compiler

This file provides a detailed introduction to the Sugar programming language.

## Build

Requires Go 1.22+ and GCC (C99 Compatible)
Any other C99 compatible compiler is fine, but the main build command in ***main.go*** must be altered.

```sh
go test ./...
go build -o sugarc .
```

## Run a program

```sh
./sugarc -r test_program.sugar
```

Useful flags:

- `-r`: compile and run
- `-b`: compile to a native executable
- `-kc`: keep generated C99 source
- `-ec`: emit C99 only (combine with `-b`)
- ***note***: either `-b` or `-r` must always be part of a build command.

## Language features in this file

### Immutable by default

```sugar
int count = 10       // immutable
mutable int total = 0

total = count + 2   // allowed
// count = 11        // rejected by compiler
```

### User-defined functions and parameters

```sugar
int add(int left, int right):
  return left + right

int main():
  mutable int result = add(20, 22)
  return result
```

Function prototypes are emitted before function bodies, allowing calls to functions declared later in the source file.

### Logical operators

`&&`, `||`, and unary `!` are supported in expressions, alongside arithmetic, comparison, bitwise, and shift operators.

### `mem_free(bytes)` integer-width initializer

The requested example uses `mem_free(8)` to make an `int` declaration use 8-byte integer storage:

```sugar
int main():
  mutable int x = mem_free(8)
  x = 12
  return x
```

In this development build, `mem_free(1|2|4|8)` is a **storage-width initializer**, not a heap deallocator or general allocator. It emits a zero value with the corresponding fixed-width integer type (`int8_t`, `int16_t`, `int32_t`, or `int64_t`). The name is retained exactly as requested, but its semantics are intentionally narrow to match the example. It does not allocate heap memory. A separate explicit allocation/free API should be designed for heap memory.

### Borrow checking

The checker rejects reads after move, moves while borrowed, conflicting mutable/shared borrows, and writes while a borrow is active. For safety, borrow expressions are conservatively considered active through the containing function; this can reject some programs where a borrow is no longer used. Full last-use/NLL analysis and branch-sensitive ownership-state merging are not implemented yet.

## Current boundaries

This is not yet a complete production language implementation. In particular, the compiler still needs proper lexical block scopes and shadowing, branch-sensitive borrow-state merging, complete function-call signature/type checking, non-integer loop-return handling, integrated import-graph compilation, and more comprehensive diagnostics. The import parser/resolver from the prior development stage is retained in `core/s_imports.go`; it is not yet fully wired into the main compilation pipeline.


## User-defined structs and classes

Structs and classes are registered as compiler-known types before function signatures and bodies are emitted. They can be used as local variable types, function parameter types, and function return types.

```sugar
struct Point:
  int x
  int y

class Account:
  string owner
  double balance

int sum(Point p):
  return p.x + p.y

int main():
  Point origin = Point(10, 20)
  Account account = Account("Ada", 125.50)
  return sum(origin)
```

Both `struct` and `class` currently lower to C99 `typedef struct` layouts. The current class implementation does not yet provide inheritance, constructors, virtual dispatch, or automatic encapsulation; class declarations currently provide a distinct type name and record layout.


### Struct/class methods, `this`, and nested member types

Structs and classes may now contain methods and nested struct/class/enum declarations. Methods are lowered to ordinary C functions with a compiler-generated receiver parameter; `this` refers to that receiver inside the method body.

```sugar
struct Counter:
  mutable int value

  int get():
    return this.value

  int add(int amount):
    this.value = this.value + amount
    return this.get()

class Wallet:
  mutable int cents

  int balance():
    return this.cents

struct Ledger:
  struct Entry:
    int id
    int amount

  enum State:
    Open
    Closed

  Entry latest
  State state

int main():
  Counter counter = Counter(10)
  counter.add(5)
  Ledger_Entry entry = Ledger_Entry(1, 500)
  return counter.get() + entry.amount
```

- Method calls use instance syntax (`counter.add(5)`).
- `this.field` reads the current receiver's member.
- `this.field = value` and `instance.field = value` are allowed only for fields declared `mutable`.
- Nested types are flattened to qualified compiler names (`Ledger_Entry`, `Ledger_State`) for C99 emission.
- Methods are statically dispatched and lowered to names such as `Counter_add(Counter* this, int amount)`. There is no inheritance, virtual dispatch, or access-control system yet.

## Generic structs and classes (phase 1)

Generic type arguments are parsed recursively and may contain multiple parameters. Generic struct/class templates are specialised at compile time (monomorphised) when used in a local declaration, function parameter, or return type. Each concrete argument list produces a distinct C99 record type.

```sugar
struct Pair<T, U>:
  T First
  U Second

int main():
  Pair<int, double> sample = Pair(7, 2.5)
  puts(sample.First)
  puts(sample.Second)
  return 0
```

Generic structs and classes support direct and nested generic field substitutions, and generic class/struct methods are specialised alongside each concrete type. Generic functions, constraints, and general type inference are not implemented yet.

## Dynamic `Container<T>` (phase 2)

`Container<T>` is a growable heap-backed sequence. The current runtime stores signed 64-bit integer-like values, so `T` must be an integer type, `bool`, or `char`. It is not yet a general arbitrary-size/aligned object container.

```sugar
int main():
  mutable Container<int> values = Container()
  values.PushBack(10)
  values.PushFront(5)
  values.Insert(1, 7)

  puts(values.Size())       // 3
  puts(values.Get(1))       // 7
  puts(values[0])           // 5

  values.Remove(1)
  values.PopBack()
  values.Clear()
  values.Free()             // release the backing allocation
  return 0
```

Implemented methods: `PushBack`, `PushFront`, `PopBack`, `PopFront`, `Insert`, `Remove`, `Get`, `Set`, `Size`/`Len`, `Capacity`, `IsEmpty`, `Contains`, `IndexOf`, `Clear`, `Reverse`, and `Free`. Indexing (`values[i]`) is also supported. Invalid reads return zero; invalid insert/remove/set indices are ignored. Empty pops return zero. `Free()` releases storage; it is not automatically called at scope exit. Containers own a heap pointer and currently have shallow C value-copy semantics, so do not copy a live Container value and then free both copies.


## MIDS and `make_mutable<T>(object)`

Class members are immutable by default. A method declared with the `mutable`
modifier is a mutating method and may modify its receiver's immutable members.
Calling such a method requires the receiver binding to be made mutable first:

```sugar
Stack<int> values = Stack<int>()
make_mutable<Stack<int>>(values)
values.Push(10)
```

`make_mutable<T>(object)` is a compile-time mutability grant for a named object
binding. It evaluates to the same object and emits no runtime conversion. The
type argument must match the object's declared type. A mutating method called
before the grant is rejected. A `mutable` object declaration is also considered
mutable. This first implementation tracks the grant within a function's
lexical statement flow; branch-sensitive mutability analysis is not yet
implemented.
