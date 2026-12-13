package string

import (
	"fmt"
	"strings"
)

// IsStringType reports whether a Sugar type name denotes a string.
func IsStringType(kind string) bool {
	return kind == "string" || kind == "str"
}

// C99StringType returns the C99 representation for Sugar strings.
func C99StringType() string {
	return "const char*"
}

// EmitStringRuntimeHelpers emits lightweight C99 string helpers with zero external dependencies.
func EmitStringRuntimeHelpers() string {
	return `static inline size_t sugar_str_len(const char* s) {
    return s ? strlen(s) : 0;
}

static inline char sugar_str_at(const char* s, long long idx) {
    if (!s || idx < 0) return '\0';
    size_t len = strlen(s);
    if ((size_t)idx >= len) return '\0';
    return s[(size_t)idx];
}

static inline int sugar_str_eq(const char* a, const char* b) {
    if (!a || !b) return a == b;
    return strcmp(a, b) == 0;
}

static inline const char* sugar_str_concat(const char* a, const char* b) {
    if (!a) a = "";
    if (!b) b = "";
    size_t la = strlen(a);
    size_t lb = strlen(b);
    char* out = (char*)malloc(la + lb + 1);
    if (!out) return "";
    memcpy(out, a, la);
    memcpy(out + la, b, lb);
    out[la + lb] = '\0';
    return out;
}

static inline const char* sugar_str_slice(const char* s, long long start, long long end) {
    if (!s) return "";
    long long len = (long long)strlen(s);
    if (start < 0) start = 0;
    if (end > len) end = len;
    if (start >= end) return "";
    size_t n = (size_t)(end - start);
    char* out = (char*)malloc(n + 1);
    if (!out) return "";
    memcpy(out, s + start, n);
    out[n] = '\0';
    return out;
}

static inline int sugar_str_contains(const char* haystack, const char* needle) {
    if (!haystack || !needle) return 0;
    return strstr(haystack, needle) != NULL;
}

`
}

type StringIndexExpr struct {
	Target any
	Index  any
}

type StringBuiltinExpr struct {
	Func string
	Args []any
}

// IsStringBuiltin reports whether ident is a built-in string function.
func IsStringBuiltin(name string) bool {
	switch name {
	case "len", "StrCont", "StrSlice", "str_eq", "str_concat":
		return true
	default:
		return false
	}
}

// StringBuiltinReturnType returns the Sugar return type for a built-in string function.
func StringBuiltinReturnType(name string) string {
	switch name {
	case "len":
		return "int"
	case "StrCont", "str_eq":
		return "bool"
	case "StrSlice", "str_concat":
		return "string"
	default:
		return "string"
	}
}

// EmitStringIndex emits C99 code for indexing a string (`obj[0]` -> `sugar_str_at(...)`).
func EmitStringIndex(expr StringIndexExpr, emit func(any) (string, error)) (string, error) {
	tCode, err := emit(expr.Target)
	if err != nil {
		return "", err
	}
	iCode, err := emit(expr.Index)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sugar_str_at(%s, (long long)(%s))", tCode, iCode), nil
}

// EmitStringConcat emits C99 code for string concatenation (`+`).
func EmitStringConcat(left, right any, emit func(any) (string, error)) (string, error) {
	l, err := emit(left)
	if err != nil {
		return "", err
	}
	r, err := emit(right)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sugar_str_concat(%s, %s)", l, r), nil
}

// EmitStringComparison emits C99 code for `==` and `!=` on strings.
func EmitStringComparison(op string, left, right any, emit func(any) (string, error)) (string, error) {
	l, err := emit(left)
	if err != nil {
		return "", err
	}
	r, err := emit(right)
	if err != nil {
		return "", err
	}
	switch op {
	case "==":
		return fmt.Sprintf("(sugar_str_eq(%s, %s) != 0)", l, r), nil
	case "!=":
		return fmt.Sprintf("(sugar_str_eq(%s, %s) == 0)", l, r), nil
	default:
		return "", fmt.Errorf("unsupported string comparison operator %q", op)
	}
}

// EmitStringBuiltin emits C99 code for built-in string calls.
func EmitStringBuiltin(expr StringBuiltinExpr, emit func(any) (string, error)) (string, error) {
	var args []string
	for _, a := range expr.Args {
		c, err := emit(a)
		if err != nil {
			return "", err
		}
		args = append(args, c)
	}

	switch expr.Func {
	case "len":
		if len(args) != 1 {
			return "", fmt.Errorf("len expects 1 argument, got %d", len(args))
		}
		return fmt.Sprintf("(long long)sugar_str_len(%s)", args[0]), nil
	case "StrCont":
		if len(args) != 2 {
			return "", fmt.Errorf("StrCont expects 2 arguments, got %d", len(args))
		}
		return fmt.Sprintf("(sugar_str_contains(%s, %s) != 0)", args[0], args[1]), nil
	case "StrSlice":
		if len(args) != 3 {
			return "", fmt.Errorf("StrSlice expects 3 arguments, got %d", len(args))
		}
		return fmt.Sprintf("sugar_str_slice(%s, %s, %s)", args[0], args[1], args[2]), nil
	case "str_eq":
		if len(args) != 2 {
			return "", fmt.Errorf("str_eq expects 2 arguments, got %d", len(args))
		}
		return fmt.Sprintf("(sugar_str_eq(%s, %s) != 0)", args[0], args[1]), nil
	case "str_concat":
		if len(args) != 2 {
			return "", fmt.Errorf("str_concat expects 2 arguments, got %d", len(args))
		}
		return fmt.Sprintf("sugar_str_concat(%s, %s)", args[0], args[1]), nil
	default:
		return "", fmt.Errorf("unknown string builtin %q", strings.TrimSpace(expr.Func))
	}
}
