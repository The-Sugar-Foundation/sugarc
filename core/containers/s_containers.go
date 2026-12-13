package containers

import (
	"fmt"
	"strings"
)

type ContainerKind int

const (
	ContainerNone ContainerKind = iota
	ContainerList
	ContainerTuple
	ContainerArray
)

type ContainerExpr struct {
	Kind     ContainerKind
	ElemType string
	Elements []any
}

type ContainerIndexExpr struct {
	Target any
	Index  any
}

type ContainerMemberCallExpr struct {
	Target any
	Member string
	Args   []any
}

type ContainerForStmt struct {
	HasExplicitType bool
	VarType         string
	VarName         string
	Iterable        any
	Body            []any
}

func ClassifyContainerType(typeName string) ContainerKind {
	switch typeName {
	case "list":
		return ContainerList
	case "tuple":
		return ContainerTuple
	case "array":
		return ContainerArray
	default:
		return ContainerNone
	}
}

func IsContainerType(typeName string) bool {
	return ClassifyContainerType(typeName) != ContainerNone
}

func IsIndexedContainer(kind ContainerKind) bool {
	return kind == ContainerList || kind == ContainerArray
}

// EmitDynamicContainerRuntime provides a growable, homogeneous sequence of
// signed 64-bit values. Container<T> currently accepts integer-like T values;
// generic type metadata is retained by the compiler for later specialisation.
func EmitDynamicContainerRuntime() string {
	return `typedef struct SugarContainer { long long* data; size_t len; size_t cap; } SugarContainer;
static inline void sugar_container_reserve(SugarContainer* c, size_t n) {
    if (n <= c->cap) return;
    size_t cap = c->cap ? c->cap : 4;
    while (cap < n) cap *= 2;
    long long* p = (long long*)realloc(c->data, cap * sizeof(long long));
    if (!p) { fputs("sugar: container allocation failed\\n", stderr); exit(1); }
    c->data = p; c->cap = cap;
}
static inline void sugar_container_push_back(SugarContainer* c, long long v) {
    sugar_container_reserve(c, c->len + 1); c->data[c->len++] = v;
}
static inline void sugar_container_push_front(SugarContainer* c, long long v) {
    sugar_container_reserve(c, c->len + 1);
    memmove(c->data + 1, c->data, c->len * sizeof(long long)); c->data[0] = v; c->len++;
}
static inline long long sugar_container_pop_back(SugarContainer* c) {
    if (!c || !c->len) return 0; return c->data[--c->len];
}
static inline long long sugar_container_pop_front(SugarContainer* c) {
    if (!c || !c->len) return 0; long long v = c->data[0];
    memmove(c->data, c->data + 1, (--c->len) * sizeof(long long)); return v;
}
static inline void sugar_container_insert(SugarContainer* c, long long i, long long v) {
    if (i < 0 || (size_t)i > c->len) return; sugar_container_reserve(c, c->len + 1);
    memmove(c->data + i + 1, c->data + i, (c->len - (size_t)i) * sizeof(long long)); c->data[i] = v; c->len++;
}
static inline void sugar_container_remove(SugarContainer* c, long long i) {
    if (!c || i < 0 || (size_t)i >= c->len) return;
    memmove(c->data + i, c->data + i + 1, (c->len - (size_t)i - 1) * sizeof(long long)); c->len--;
}
static inline long long sugar_container_get(SugarContainer c, long long i) {
    return (i < 0 || (size_t)i >= c.len) ? 0 : c.data[i];
}
static inline void sugar_container_set(SugarContainer* c, long long i, long long v) {
    if (c && i >= 0 && (size_t)i < c->len) c->data[i] = v;
}
static inline long long sugar_container_size(SugarContainer c) { return (long long)c.len; }
static inline long long sugar_container_capacity(SugarContainer c) { return (long long)c.cap; }
static inline bool sugar_container_is_empty(SugarContainer c) { return c.len == 0; }
static inline bool sugar_container_contains(SugarContainer c, long long v) {
    for (size_t i=0;i<c.len;i++) if (c.data[i] == v) return true; return false;
}
static inline long long sugar_container_index_of(SugarContainer c, long long v) {
    for (size_t i=0;i<c.len;i++) if (c.data[i] == v) return (long long)i; return -1;
}
static inline void sugar_container_clear(SugarContainer* c) { if (c) c->len = 0; }
static inline void sugar_container_reverse(SugarContainer* c) {
    if (!c) return; for (size_t i=0,j=c->len;i<j && i<--j;i++) { long long t=c->data[i]; c->data[i]=c->data[j]; c->data[j]=t; }
}
static inline void sugar_container_free(SugarContainer* c) { if (c) { free(c->data); c->data=NULL; c->len=0; c->cap=0; } }
`
}

func EmitDynamicContainerMember(target any, member string, args []any, emitExpr func(any) (string, error)) (string, error) {
	t, err := emitExpr(target)
	if err != nil {
		return "", err
	}
	a := make([]string, len(args))
	for i := range args {
		a[i], err = emitExpr(args[i])
		if err != nil {
			return "", err
		}
	}
	ptr := "&(" + t + ")"
	switch member {
	case "PushBack", "push_back":
		if len(a) == 1 {
			return fmt.Sprintf("(sugar_container_push_back(%s, (long long)(%s)), 0)", ptr, a[0]), nil
		}
	case "PushFront", "push_front":
		if len(a) == 1 {
			return fmt.Sprintf("(sugar_container_push_front(%s, (long long)(%s)), 0)", ptr, a[0]), nil
		}
	case "PopBack", "pop_back":
		if len(a) == 0 {
			return fmt.Sprintf("sugar_container_pop_back(%s)", ptr), nil
		}
	case "PopFront", "pop_front":
		if len(a) == 0 {
			return fmt.Sprintf("sugar_container_pop_front(%s)", ptr), nil
		}
	case "Insert", "insert":
		if len(a) == 2 {
			return fmt.Sprintf("(sugar_container_insert(%s, (long long)(%s), (long long)(%s)), 0)", ptr, a[0], a[1]), nil
		}
	case "Remove", "remove":
		if len(a) == 1 {
			return fmt.Sprintf("(sugar_container_remove(%s, (long long)(%s)), 0)", ptr, a[0]), nil
		}
	case "Get", "get":
		if len(a) == 1 {
			return fmt.Sprintf("sugar_container_get(%s, (long long)(%s))", t, a[0]), nil
		}
	case "Set", "set":
		if len(a) == 2 {
			return fmt.Sprintf("(sugar_container_set(%s, (long long)(%s), (long long)(%s)), 0)", ptr, a[0], a[1]), nil
		}
	case "Size", "size", "Len", "len":
		if len(a) == 0 {
			return fmt.Sprintf("sugar_container_size(%s)", t), nil
		}
	case "Capacity", "capacity":
		if len(a) == 0 {
			return fmt.Sprintf("sugar_container_capacity(%s)", t), nil
		}
	case "IsEmpty", "is_empty":
		if len(a) == 0 {
			return fmt.Sprintf("sugar_container_is_empty(%s)", t), nil
		}
	case "Contains", "contains":
		if len(a) == 1 {
			return fmt.Sprintf("sugar_container_contains(%s, (long long)(%s))", t, a[0]), nil
		}
	case "IndexOf", "index_of":
		if len(a) == 1 {
			return fmt.Sprintf("sugar_container_index_of(%s, (long long)(%s))", t, a[0]), nil
		}
	case "Clear", "clear":
		if len(a) == 0 {
			return fmt.Sprintf("(sugar_container_clear(%s), 0)", ptr), nil
		}
	case "Reverse", "reverse":
		if len(a) == 0 {
			return fmt.Sprintf("(sugar_container_reverse(%s), 0)", ptr), nil
		}
	case "Free", "free":
		if len(a) == 0 {
			return fmt.Sprintf("(sugar_container_free(%s), 0)", ptr), nil
		}
	}
	return "", fmt.Errorf("unknown Container method %q or invalid argument count", member)
}

func EmitDynamicContainerIndex(target, index any, emitExpr func(any) (string, error)) (string, error) {
	t, e := emitExpr(target)
	if e != nil {
		return "", e
	}
	i, e := emitExpr(index)
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("sugar_container_get(%s, (long long)(%s))", t, i), nil
}

func EmitContainerRuntimeHelpers() string {
	var b strings.Builder
	b.Grow(3072)
	b.WriteString(`/* Sugar Iterable Containers Runtime (list: immutable/indexed, tuple: mutable/object, array: mutable/indexed) */
typedef struct SugarList {
    const long long* items;
    const char* const* str_items;
    long long len;
    int is_str;
} SugarList;

typedef struct SugarArray {
    long long* items;
    const char** str_items;
    long long len;
    int is_str;
} SugarArray;

typedef struct SugarTuple {
    long long a;
    long long b;
    const char* label;
    long long count;
} SugarTuple;

static inline long long sugar_list_len(SugarList l) {
    return l.len;
}

static inline long long sugar_list_at_int(SugarList l, long long idx) {
    if (!l.items || idx < 0 || idx >= l.len) return 0LL;
    return l.items[idx];
}

static inline const char* sugar_list_at_str(SugarList l, long long idx) {
    if (!l.str_items || idx < 0 || idx >= l.len) return "";
    return l.str_items[idx] ? l.str_items[idx] : "";
}

static inline long long sugar_array_len(SugarArray a) {
    return a.len;
}

static inline long long sugar_array_at_int(SugarArray a, long long idx) {
    if (!a.items || idx < 0 || idx >= a.len) return 0LL;
    return a.items[idx];
}

static inline const char* sugar_array_at_str(SugarArray a, long long idx) {
    if (!a.str_items || idx < 0 || idx >= a.len) return "";
    return a.str_items[idx] ? a.str_items[idx] : "";
}

static inline void sugar_array_set_int(SugarArray a, long long idx, long long val) {
    if (a.items && idx >= 0 && idx < a.len) {
        a.items[idx] = val;
    }
}

static inline SugarTuple sugar_tuple_transform_swap(SugarTuple t) {
    long long tmp = t.a;
    t.a = t.b;
    t.b = tmp;
    return t;
}

static inline SugarTuple sugar_tuple_transform_scale(SugarTuple t, long long factor) {
    t.a *= factor;
    t.b *= factor;
    return t;
}

`)
	return b.String()
}

func EmitContainerIndex(
	expr ContainerIndexExpr,
	targetKind ContainerKind,
	elemType string,
	emitExpr func(any) (string, error),
) (string, error) {
	if targetKind == ContainerTuple {
		return "", fmt.Errorf("tuples are not indexed in Sugar; use member functions or field access instead")
	}
	tCode, err := emitExpr(expr.Target)
	if err != nil {
		return "", err
	}
	iCode, err := emitExpr(expr.Index)
	if err != nil {
		return "", err
	}
	isStr := elemType == "string" || elemType == "str"
	switch targetKind {
	case ContainerList:
		if isStr {
			return fmt.Sprintf("sugar_list_at_str(%s, (long long)(%s))", tCode, iCode), nil
		}
		return fmt.Sprintf("sugar_list_at_int(%s, (long long)(%s))", tCode, iCode), nil
	case ContainerArray:
		if isStr {
			return fmt.Sprintf("sugar_array_at_str(%s, (long long)(%s))", tCode, iCode), nil
		}
		return fmt.Sprintf("sugar_array_at_int(%s, (long long)(%s))", tCode, iCode), nil
	default:
		return "", fmt.Errorf("unsupported container index target")
	}
}

func EmitContainerMemberCall(
	expr ContainerMemberCallExpr,
	targetKind ContainerKind,
	emitExpr func(any) (string, error),
) (string, error) {
	tCode, err := emitExpr(expr.Target)
	if err != nil {
		return "", err
	}
	var cArgs []string
	for _, a := range expr.Args {
		ac, err := emitExpr(a)
		if err != nil {
			return "", err
		}
		cArgs = append(cArgs, ac)
	}

	switch targetKind {
	case ContainerTuple:
		switch expr.Member {
		case "swap":
			return fmt.Sprintf("sugar_tuple_transform_swap(%s)", tCode), nil
		case "scale":
			factor := "1"
			if len(cArgs) > 0 {
				factor = cArgs[0]
			}
			return fmt.Sprintf("sugar_tuple_transform_scale(%s, (long long)(%s))", tCode, factor), nil
		default:
			if len(cArgs) == 0 {
				return fmt.Sprintf("sugar_tuple_%s(%s)", expr.Member, tCode), nil
			}
			return fmt.Sprintf("sugar_tuple_%s(%s, %s)", expr.Member, tCode, strings.Join(cArgs, ", ")), nil
		}
	case ContainerList:
		if expr.Member == "len" {
			return fmt.Sprintf("sugar_list_len(%s)", tCode), nil
		}
	case ContainerArray:
		if expr.Member == "len" {
			return fmt.Sprintf("sugar_array_len(%s)", tCode), nil
		}
	}
	return "", fmt.Errorf("unknown member function '%s' on container", expr.Member)
}

func EmitContainerLiteral(
	expr ContainerExpr,
	emitExpr func(any) (string, error),
) (string, error) {
	var items []string
	for _, el := range expr.Elements {
		c, err := emitExpr(el)
		if err != nil {
			return "", err
		}
		items = append(items, c)
	}
	n := len(items)
	switch expr.Kind {
	case ContainerList:
		if expr.ElemType == "string" || expr.ElemType == "str" {
			arrLit := "{NULL}"
			if n > 0 {
				arrLit = fmt.Sprintf("(const char*[]){ %s }", strings.Join(items, ", "))
			}
			return fmt.Sprintf("(SugarList){ .str_items = %s, .len = %dLL, .is_str = 1 }", arrLit, n), nil
		}
		arrLit := "{0LL}"
		if n > 0 {
			arrLit = fmt.Sprintf("(const long long[]){ %s }", strings.Join(items, ", "))
		}
		return fmt.Sprintf("(SugarList){ .items = %s, .len = %dLL, .is_str = 0 }", arrLit, n), nil
	case ContainerArray:
		if expr.ElemType == "string" || expr.ElemType == "str" {
			arrLit := "{NULL}"
			if n > 0 {
				arrLit = fmt.Sprintf("(const char*[]){ %s }", strings.Join(items, ", "))
			}
			return fmt.Sprintf("(SugarArray){ .str_items = %s, .len = %dLL, .is_str = 1 }", arrLit, n), nil
		}
		arrLit := "{0LL}"
		if n > 0 {
			arrLit = fmt.Sprintf("(long long[]){ %s }", strings.Join(items, ", "))
		}
		return fmt.Sprintf("(SugarArray){ .items = %s, .len = %dLL, .is_str = 0 }", arrLit, n), nil
	case ContainerTuple:
		aVal := "0LL"
		bVal := "0LL"
		if n > 0 {
			aVal = fmt.Sprintf("(long long)(%s)", items[0])
		}
		if n > 1 {
			bVal = fmt.Sprintf("(long long)(%s)", items[1])
		}
		return fmt.Sprintf("(SugarTuple){ .a = %s, .b = %s, .count = %dLL }", aVal, bVal, n), nil
	default:
		return "", fmt.Errorf("unsupported container kind")
	}
}

func EmitContainerFor(
	st ContainerForStmt,
	kind ContainerKind,
	elemType string,
	ind string,
	emitExpr func(any) (string, error),
	emitBlock func(innerInd string) (string, error),
) (string, error) {
	iterCode, err := emitExpr(st.Iterable)
	if err != nil {
		return "", err
	}
	varType := elemType
	if st.HasExplicitType && st.VarType != "" {
		varType = st.VarType
	}
	if varType == "" {
		varType = "int"
	}
	cVarType := "long long"
	if varType == "string" || varType == "str" {
		cVarType = "const char*"
	} else if varType == "char" || varType == "chr" {
		cVarType = "char"
	} else if varType == "float" || varType == "double" {
		cVarType = "double"
	}

	innerInd := ind + "    "
	var b strings.Builder
	b.Grow(320)

	switch kind {
	case ContainerList:
		lVar := "__sugar_list_" + st.VarName
		idxVar := "__sugar_l_idx_" + st.VarName
		b.WriteString(fmt.Sprintf("%sSugarList %s = (%s);\n", ind, lVar, iterCode))
		b.WriteString(fmt.Sprintf("%sfor (long long %s = 0; %s < %s.len; %s++) {\n", ind, idxVar, idxVar, lVar, idxVar))
		if varType == "string" || varType == "str" {
			b.WriteString(fmt.Sprintf("%s%s %s = sugar_list_at_str(%s, %s);\n", innerInd, cVarType, st.VarName, lVar, idxVar))
		} else {
			b.WriteString(fmt.Sprintf("%s%s %s = (%s)sugar_list_at_int(%s, %s);\n", innerInd, cVarType, st.VarName, cVarType, lVar, idxVar))
		}
	case ContainerArray:
		aVar := "__sugar_arr_" + st.VarName
		idxVar := "__sugar_a_idx_" + st.VarName
		b.WriteString(fmt.Sprintf("%sSugarArray %s = (%s);\n", ind, aVar, iterCode))
		b.WriteString(fmt.Sprintf("%sfor (long long %s = 0; %s < %s.len; %s++) {\n", ind, idxVar, idxVar, aVar, idxVar))
		if varType == "string" || varType == "str" {
			b.WriteString(fmt.Sprintf("%s%s %s = sugar_array_at_str(%s, %s);\n", innerInd, cVarType, st.VarName, aVar, idxVar))
		} else {
			b.WriteString(fmt.Sprintf("%s%s %s = (%s)sugar_array_at_int(%s, %s);\n", innerInd, cVarType, st.VarName, cVarType, aVar, idxVar))
		}
	case ContainerTuple:
		tVar := "__sugar_tup_" + st.VarName
		idxVar := "__sugar_t_idx_" + st.VarName
		b.WriteString(fmt.Sprintf("%sSugarTuple %s = (%s);\n", ind, tVar, iterCode))
		b.WriteString(fmt.Sprintf("%sfor (long long %s = 0; %s < %s.count; %s++) {\n", ind, idxVar, idxVar, tVar, idxVar))
		b.WriteString(fmt.Sprintf("%s%s %s = (%s)(%s == 0 ? %s.a : %s.b);\n", innerInd, cVarType, st.VarName, cVarType, idxVar, tVar, tVar))
	}

	bodyCode, err := emitBlock(innerInd)
	if err != nil {
		return "", err
	}
	b.WriteString(bodyCode)
	b.WriteString(fmt.Sprintf("%s}\n", ind))
	return b.String(), nil
}
