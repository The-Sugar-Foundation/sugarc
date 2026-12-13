package input

import (
	"fmt"
	"strings"
	"unicode"
)

// GetStmt represents a `gets(target [, caption="..."])` input statement in Sugar
// that optionally prints a caption prompt and reads a value from stdin into `target`.
type GetStmt struct {
	Target     string
	HasCaption bool
	Caption    string
}

func escapeC99String(raw string) string {
	var b strings.Builder
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		switch ch {
		case '%':
			b.WriteString("%%")
		case '"':
			b.WriteString(`\"`)
		case '\\':
			if i+1 < len(raw) {
				switch raw[i+1] {
				case 'n':
					b.WriteString(`\n`)
					i++
					continue
				case 't':
					b.WriteString(`\t`)
					i++
					continue
				case '"':
					b.WriteString(`\"`)
					i++
					continue
				case '\\':
					b.WriteString(`\\`)
					i++
					continue
				}
			}
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if unicode.IsPrint(rune(ch)) {
				b.WriteByte(ch)
			}
		}
	}
	return b.String()
}

// EmitGet lowers a GetStmt into C99 `printf` (if a caption is present) and
// `scanf` code for the target variable's type.
func EmitGet(
	st GetStmt,
	typeKind string,
	isPointer bool,
	indent string,
) (string, error) {
	if st.Target == "" {
		return "", fmt.Errorf("gets requires a target variable name")
	}

	var out strings.Builder
	if st.HasCaption {
		escaped := escapeC99String(st.Caption)
		out.WriteString(fmt.Sprintf("%sprintf(\"%s\");\n", indent, escaped))
		out.WriteString(fmt.Sprintf("%sfflush(stdout);\n", indent))
	}

	targetExpr := st.Target
	if isPointer {
		targetExpr = fmt.Sprintf("(*%s)", st.Target)
	}
	rawTarget := stringsTrimParens(targetExpr)

	switch typeKind {
	case "bool":
		out.WriteString(fmt.Sprintf(
			"%s{ int _sugar_b = 0; if (scanf(\"%%d\", &_sugar_b) == 1) { %s = (_sugar_b != 0); } }\n",
			indent, targetExpr,
		))
	case "char":
		out.WriteString(fmt.Sprintf(
			"%sscanf(\" %%c\", &%s);\n",
			indent, rawTarget,
		))
	case "float":
		out.WriteString(fmt.Sprintf(
			"%sscanf(\"%%f\", &%s);\n",
			indent, rawTarget,
		))
	case "double":
		out.WriteString(fmt.Sprintf(
			"%sscanf(\"%%lf\", &%s);\n",
			indent, rawTarget,
		))
	case "i64":
		out.WriteString(fmt.Sprintf(
			"%s{ long long _sugar_v = 0; if (scanf(\"%%lld\", &_sugar_v) == 1) { %s = (int64_t)_sugar_v; } }\n",
			indent, targetExpr,
		))
	case "u32":
		out.WriteString(fmt.Sprintf(
			"%s{ unsigned int _sugar_v = 0; if (scanf(\"%%u\", &_sugar_v) == 1) { %s = (uint32_t)_sugar_v; } }\n",
			indent, targetExpr,
		))
	case "u64":
		out.WriteString(fmt.Sprintf(
			"%s{ unsigned long long _sugar_v = 0; if (scanf(\"%%llu\", &_sugar_v) == 1) { %s = (uint64_t)_sugar_v; } }\n",
			indent, targetExpr,
		))
	case "int", "i32":
		out.WriteString(fmt.Sprintf(
			"%sscanf(\"%%d\", &%s);\n",
			indent, rawTarget,
		))
	case "i8":
		out.WriteString(fmt.Sprintf(
			"%s{ int _sugar_v = 0; if (scanf(\"%%d\", &_sugar_v) == 1) { %s = (int8_t)_sugar_v; } }\n",
			indent, targetExpr,
		))
	case "i16":
		out.WriteString(fmt.Sprintf(
			"%s{ int _sugar_v = 0; if (scanf(\"%%d\", &_sugar_v) == 1) { %s = (int16_t)_sugar_v; } }\n",
			indent, targetExpr,
		))
	case "u8":
		out.WriteString(fmt.Sprintf(
			"%s{ unsigned int _sugar_v = 0; if (scanf(\"%%u\", &_sugar_v) == 1) { %s = (uint8_t)_sugar_v; } }\n",
			indent, targetExpr,
		))
	case "u16":
		out.WriteString(fmt.Sprintf(
			"%s{ unsigned int _sugar_v = 0; if (scanf(\"%%u\", &_sugar_v) == 1) { %s = (uint16_t)_sugar_v; } }\n",
			indent, targetExpr,
		))
	default:
		return "", fmt.Errorf("unsupported type %q for gets(%s)", typeKind, st.Target)
	}

	return out.String(), nil
}

func stringsTrimParens(expr string) string {
	if len(expr) >= 2 && expr[0] == '(' && expr[len(expr)-1] == ')' {
		return expr[1 : len(expr)-1]
	}
	return expr
}
