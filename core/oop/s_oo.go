package oop

import (
	"fmt"
	"strings"
)

type FieldDecl struct {
	Type    string
	Name    string
	Mutable bool
	Private bool
}

type MethodDecl struct {
	IsOverload bool
	OverloadOp string
	RetType    string
	Name       string
	Params     []string
	ParamTypes []string
	BodyLines  []string
}

type StructDecl struct {
	Name       string
	TypeParams []string
	Fields     []FieldDecl
	Methods    []MethodDecl
}

type ClassDecl struct {
	Name       string
	TypeParams []string
	Fields     []FieldDecl
	Methods    []MethodDecl
}

type EnumDecl struct {
	Name     string
	Variants []string
	// Values optionally stores explicit discriminants parallel to Variants.
	// Missing entries use the previous discriminant plus one.
	Values []int64
}

type MemberAccessExpr struct {
	Target      any
	Member      string
	IsMutBorrow bool
}

type DeclOverloadStmt struct {
	Kind string
	Name string
	Body []any
}

type Registry struct {
	Structs map[string]StructDecl
	Classes map[string]ClassDecl
	Enums   map[string]EnumDecl
}

func NewRegistry() *Registry {
	return &Registry{
		Structs: make(map[string]StructDecl),
		Classes: make(map[string]ClassDecl),
		Enums:   make(map[string]EnumDecl),
	}
}

func IsOOPType(kind string, reg *Registry) bool {
	if reg == nil {
		return false
	}
	_, isS := reg.Structs[kind]
	_, isC := reg.Classes[kind]
	_, isE := reg.Enums[kind]
	return isS || isC || isE
}

func EmitOOPRuntimeHelpers() string {
	var b strings.Builder
	b.Grow(1024)
	b.WriteString("/* Sugar OOP Runtime Helpers */\n")
	b.WriteString("#define SUGAR_MEMBER_READ(inst, field) ((inst).(field))\n")
	b.WriteString("#define SUGAR_MEMBER_MUT(inst_ptr, field) (&((inst_ptr)->(field)))\n\n")
	return b.String()
}

func EmitEnumC99(e EnumDecl) string {
	var b strings.Builder
	b.Grow(256)
	b.WriteString(fmt.Sprintf("typedef enum %s {\n", e.Name))
	var nextValue int64
	for i, v := range e.Variants {
		if i < len(e.Values) && e.Values[i] != -1 {
			nextValue = e.Values[i]
		}
		b.WriteString(fmt.Sprintf("    %s_%s = %d,\n", e.Name, v, nextValue))
		nextValue++
	}
	b.WriteString(fmt.Sprintf("} %s;\n\n", e.Name))
	return b.String()
}

func EmitStructOrClassC99(name string, fields []FieldDecl, mapType func(string) string) string {
	var b strings.Builder
	b.Grow(512)
	b.WriteString(fmt.Sprintf("typedef struct %s {\n", name))
	for _, f := range fields {
		cTyp := mapType(f.Type)
		b.WriteString(fmt.Sprintf("    %s %s;\n", cTyp, f.Name))
	}
	b.WriteString(fmt.Sprintf("} %s;\n\n", name))
	return b.String()
}

func EmitMemberAccess(
	expr MemberAccessExpr,
	targetType string,
	isMutating bool,
	isBorrowed bool,
	reg *Registry,
	emitExpr func(any) (string, error),
) (string, error) {
	tCode, err := emitExpr(expr.Target)
	if err != nil {
		return "", err
	}

	if reg != nil {
		if _, isClass := reg.Classes[targetType]; isClass && isMutating && !expr.IsMutBorrow && !isBorrowed {
			return "", fmt.Errorf("cannot mutate member '%s' of class '%s' without borrow_mut() or borrowed<%s>", expr.Member, targetType, targetType)
		}
	}

	if isBorrowed {
		return fmt.Sprintf("(%s->%s)", tCode, expr.Member), nil
	}
	return fmt.Sprintf("(%s.%s)", tCode, expr.Member), nil
}

func EmitOverloadCall(opOrName string, args []string) string {
	sanitized := strings.ReplaceAll(opOrName, "+", "plus")
	sanitized = strings.ReplaceAll(sanitized, "-", "minus")
	sanitized = strings.ReplaceAll(sanitized, "*", "mul")
	sanitized = strings.ReplaceAll(sanitized, "/", "div")
	sanitized = strings.ReplaceAll(sanitized, "==", "eq")
	sanitized = strings.ReplaceAll(sanitized, "!=", "neq")
	return fmt.Sprintf("sugar_decl_%s(%s)", sanitized, strings.Join(args, ", "))
}
