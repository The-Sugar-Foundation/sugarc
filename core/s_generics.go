package core

import (
	"fmt"
	"strings"
)

// IsAnyType reports whether a type name is Sugar's generic `Any` type.
func IsAnyType(kind string) bool {
	return kind == "Any" || kind == "any"
}

// EmitAnyRuntimeHelpers emits a lightweight C99 tagged value (`SugarAny`)
// so `Any` can hold ints, floats, bools, chars, strings, or pointers safely.
func EmitAnyRuntimeHelpers() string {
	return `typedef enum {
    SUGAR_ANY_VOID = 0,
    SUGAR_ANY_INT,
    SUGAR_ANY_FLOAT,
    SUGAR_ANY_BOOL,
    SUGAR_ANY_CHAR,
    SUGAR_ANY_STR,
    SUGAR_ANY_PTR
} SugarAnyTag;

typedef struct {
    SugarAnyTag tag;
    union {
        long long i_val;
        double f_val;
        int b_val;
        char c_val;
        const char* s_val;
        void* p_val;
    } as;
} SugarAny;

static inline SugarAny sugar_any_none(void) {
    SugarAny v;
    memset(&v, 0, sizeof(v));
    v.tag = SUGAR_ANY_VOID;
    return v;
}

static inline SugarAny sugar_any_from_int(long long x) {
    SugarAny v = sugar_any_none();
    v.tag = SUGAR_ANY_INT;
    v.as.i_val = x;
    return v;
}

static inline SugarAny sugar_any_from_float(double x) {
    SugarAny v = sugar_any_none();
    v.tag = SUGAR_ANY_FLOAT;
    v.as.f_val = x;
    return v;
}

static inline SugarAny sugar_any_from_bool(int x) {
    SugarAny v = sugar_any_none();
    v.tag = SUGAR_ANY_BOOL;
    v.as.b_val = x ? 1 : 0;
    return v;
}

static inline SugarAny sugar_any_from_char(char x) {
    SugarAny v = sugar_any_none();
    v.tag = SUGAR_ANY_CHAR;
    v.as.c_val = x;
    return v;
}

static inline SugarAny sugar_any_from_str(const char* x) {
    SugarAny v = sugar_any_none();
    v.tag = SUGAR_ANY_STR;
    v.as.s_val = x;
    return v;
}

static inline SugarAny sugar_any_from_ptr(void* x) {
    SugarAny v = sugar_any_none();
    v.tag = SUGAR_ANY_PTR;
    v.as.p_val = x;
    return v;
}

static inline const char* sugar_any_type_name(SugarAny v) {
    switch (v.tag) {
        case SUGAR_ANY_VOID: return "void";
        case SUGAR_ANY_INT: return "integer";
        case SUGAR_ANY_FLOAT: return "floating-point";
        case SUGAR_ANY_BOOL: return "boolean";
        case SUGAR_ANY_CHAR: return "character";
        case SUGAR_ANY_STR: return "string";
        case SUGAR_ANY_PTR: return "pointer";
        default: return "unknown";
    }
}

static inline void sugar_any_type_error(SugarAny v, const char* expected) {
    fprintf(stderr, "sugar: Any contains %s; cannot use it as %s\n", sugar_any_type_name(v), expected);
    abort();
}

static inline int sugar_any_is_number(SugarAny v) {
    return v.tag == SUGAR_ANY_INT || v.tag == SUGAR_ANY_FLOAT ||
           v.tag == SUGAR_ANY_BOOL || v.tag == SUGAR_ANY_CHAR;
}

static inline long long sugar_any_to_int(SugarAny v) {
    if (v.tag == SUGAR_ANY_INT) return v.as.i_val;
    if (v.tag == SUGAR_ANY_FLOAT) return (long long)v.as.f_val;
    if (v.tag == SUGAR_ANY_BOOL) return (long long)v.as.b_val;
    if (v.tag == SUGAR_ANY_CHAR) return (long long)v.as.c_val;
    sugar_any_type_error(v, "an integer");
    return 0;
}

static inline double sugar_any_to_float(SugarAny v) {
    if (v.tag == SUGAR_ANY_FLOAT) return v.as.f_val;
    if (v.tag == SUGAR_ANY_INT) return (double)v.as.i_val;
    if (v.tag == SUGAR_ANY_BOOL) return (double)v.as.b_val;
    if (v.tag == SUGAR_ANY_CHAR) return (double)v.as.c_val;
    sugar_any_type_error(v, "a number");
    return 0.0;
}

static inline int sugar_any_to_bool(SugarAny v) {
    if (v.tag == SUGAR_ANY_BOOL) return v.as.b_val != 0;
    if (sugar_any_is_number(v)) return sugar_any_to_float(v) != 0.0;
    if (v.tag == SUGAR_ANY_PTR) return v.as.p_val != NULL;
    if (v.tag == SUGAR_ANY_STR) return v.as.s_val != NULL && v.as.s_val[0] != '\0';
    sugar_any_type_error(v, "a boolean");
    return 0;
}

static inline void* sugar_any_to_ptr(SugarAny v) {
    if (v.tag == SUGAR_ANY_PTR) return v.as.p_val;
    if (v.tag == SUGAR_ANY_STR) return (void*)v.as.s_val;
    sugar_any_type_error(v, "a pointer or string");
    return NULL;
}

static inline const char* sugar_any_to_string(SugarAny v) {
    if (v.tag == SUGAR_ANY_STR) return v.as.s_val;
    sugar_any_type_error(v, "a string");
    return NULL;
}

static inline int sugar_any_is(SugarAny v, SugarAnyTag tag) {
    return v.tag == tag;
}

`
}

// BoxExprForAny wraps a C99 expression into a `SugarAny` value based on its inferred Sugar type.
func BoxExprForAny(sugarKind string, cExpr string) string {
	if sugarKind == "Any" || sugarKind == "any" {
		return cExpr
	}
	switch sugarKind {
	case "float", "double":
		return fmt.Sprintf("sugar_any_from_float((double)(%s))", cExpr)
	case "bool":
		return fmt.Sprintf("sugar_any_from_bool((%s))", cExpr)
	case "char":
		return fmt.Sprintf("sugar_any_from_char((char)(%s))", cExpr)
	case "string", "str":
		return fmt.Sprintf("sugar_any_from_str((const char*)(%s))", cExpr)
	case "owned", "borrowed":
		return fmt.Sprintf("sugar_any_from_ptr((void*)(%s))", cExpr)
	default:
		return fmt.Sprintf("sugar_any_from_int((long long)(%s))", cExpr)
	}
}

// UnboxExprFromAny converts a `SugarAny` C99 expression into the requested target Sugar type.
func UnboxExprFromAny(targetKind string, cExpr string) string {
	if IsAnyType(targetKind) {
		return cExpr
	}
	switch targetKind {
	case "float":
		return fmt.Sprintf("(float)sugar_any_to_float(%s)", cExpr)
	case "double":
		return fmt.Sprintf("sugar_any_to_float(%s)", cExpr)
	case "bool":
		return fmt.Sprintf("(sugar_any_to_bool(%s) != 0)", cExpr)
	case "char":
		return fmt.Sprintf("(char)sugar_any_to_int(%s)", cExpr)
	case "string", "str":
		return fmt.Sprintf("sugar_any_to_string(%s)", cExpr)
	case "owned", "borrowed":
		return fmt.Sprintf("sugar_any_to_ptr(%s)", cExpr)
	default:
		return fmt.Sprintf("(%s)sugar_any_to_int(%s)", strings.TrimSpace(targetKind), cExpr)
	}
}
