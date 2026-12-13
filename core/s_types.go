package core

import (
	"fmt"
	"strings"
)

// TypeRef represents a Sugar type, such as `int`, `i64`, `u32`, `bool`, `char`,
// `float`, `double`, `owned<T>`, or `borrowed<T>`.
type TypeRef struct {
	Kind  string
	Inner *TypeRef  // legacy single-argument representation
	Args  []TypeRef // arbitrary generic arguments, including nested types
}

func (t TypeRef) String() string {
	args := t.Args
	if len(args) == 0 && t.Inner != nil {
		args = []TypeRef{*t.Inner}
	}
	if len(args) == 0 {
		return t.Kind
	}
	parts := make([]string, len(args))
	for i := range args {
		parts[i] = args[i].String()
	}
	return fmt.Sprintf("%s<%s>", t.Kind, strings.Join(parts, ", "))
}

// IsPrimitiveType reports whether a keyword is a built-in scalar value type.
func IsPrimitiveType(kind string) bool {
	switch kind {
	case "int",
		"i8", "i16", "i32", "i64",
		"u8", "u16", "u32", "u64",
		"bool", "char", "float", "double":
		return true
	default:
		return false
	}
}

// IsWrapperType reports whether a type wraps another type (`owned<T>`, `borrowed<T>`).
func IsWrapperType(kind string) bool {
	return kind == "owned" || kind == "borrowed"
}

// IsPointerLike reports whether the type lowers to a C99 pointer (`T*`).
func (t TypeRef) IsPointerLike() bool {
	return IsWrapperType(t.Kind)
}

// IsIntegerType reports whether the type is a signed or unsigned integer type.
func (t TypeRef) IsIntegerType() bool {
	switch t.Kind {
	case "int", "i8", "i16", "i32", "i64", "u8", "u16", "u32", "u64":
		return true
	default:
		return false
	}
}

// IsFloatingType reports whether the type is a floating-point type (`float`, `double`).
func (t TypeRef) IsFloatingType() bool {
	return t.Kind == "float" || t.Kind == "double"
}

// IsNumericType reports whether the type supports numeric arithmetic.
func (t TypeRef) IsNumericType() bool {
	return t.IsIntegerType() || t.IsFloatingType()
}

// C99Type lowers a Sugar TypeRef into its corresponding C99 type string.
func (t TypeRef) C99Type() (string, error) {
	switch t.Kind {
	case "int":
		return "int", nil
	case "i8":
		return "int8_t", nil
	case "i16":
		return "int16_t", nil
	case "i32":
		return "int32_t", nil
	case "i64":
		return "int64_t", nil
	case "u8":
		return "uint8_t", nil
	case "u16":
		return "uint16_t", nil
	case "u32":
		return "uint32_t", nil
	case "u64":
		return "uint64_t", nil
	case "bool":
		return "bool", nil
	case "char":
		return "char", nil
	case "float":
		return "float", nil
	case "double":
		return "double", nil
	case "owned", "borrowed":
		if t.Inner == nil {
			return "", fmt.Errorf("%s requires an inner type", t.Kind)
		}
		innerC, err := t.Inner.C99Type()
		if err != nil {
			return "", err
		}
		return innerC + "*", nil
	default:
		return "", fmt.Errorf("unknown type %q", t.Kind)
	}
}

// C99ZeroExpr returns a C99 literal representing a zero/default value for the type.
func (t TypeRef) C99ZeroExpr() (string, error) {
	switch t.Kind {
	case "int", "i8", "i16", "i32", "i64", "u8", "u16", "u32", "u64":
		return "0", nil
	case "bool":
		return "false", nil
	case "char":
		return "'\\0'", nil
	case "float":
		return "0.0f", nil
	case "double":
		return "0.0", nil
	case "owned", "borrowed":
		return "NULL", nil
	default:
		return "", fmt.Errorf("unknown type %q", t.Kind)
	}
}

// EmitTypeRuntimeHelpers emits C99 headers and generic `alloc` helpers for typed values.
func EmitTypeRuntimeHelpers() string {
	return `#include <stdbool.h>
#include <stdint.h>

#define SUGAR_ALLOC(type_t, val) \
    sugar_alloc_##type_t((val))

static int* sugar_alloc_int(int val) {
    int* p = (int*)malloc(sizeof(int));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static int8_t* sugar_alloc_i8(int8_t val) {
    int8_t* p = (int8_t*)malloc(sizeof(int8_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static int16_t* sugar_alloc_i16(int16_t val) {
    int16_t* p = (int16_t*)malloc(sizeof(int16_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static int32_t* sugar_alloc_i32(int32_t val) {
    int32_t* p = (int32_t*)malloc(sizeof(int32_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static int64_t* sugar_alloc_i64(int64_t val) {
    int64_t* p = (int64_t*)malloc(sizeof(int64_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static uint8_t* sugar_alloc_u8(uint8_t val) {
    uint8_t* p = (uint8_t*)malloc(sizeof(uint8_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static uint16_t* sugar_alloc_u16(uint16_t val) {
    uint16_t* p = (uint16_t*)malloc(sizeof(uint16_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static uint32_t* sugar_alloc_u32(uint32_t val) {
    uint32_t* p = (uint32_t*)malloc(sizeof(uint32_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static uint64_t* sugar_alloc_u64(uint64_t val) {
    uint64_t* p = (uint64_t*)malloc(sizeof(uint64_t));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static bool* sugar_alloc_bool(bool val) {
    bool* p = (bool*)malloc(sizeof(bool));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static char* sugar_alloc_char(char val) {
    char* p = (char*)malloc(sizeof(char));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static float* sugar_alloc_float(float val) {
    float* p = (float*)malloc(sizeof(float));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

static double* sugar_alloc_double(double val) {
    double* p = (double*)malloc(sizeof(double));
    if (!p) { fprintf(stderr, "sugar: out of memory\n"); exit(1); }
    *p = val;
    return p;
}

`
}
