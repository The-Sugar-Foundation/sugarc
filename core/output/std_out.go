package output

import (
	"fmt"
	"strings"
)

type PutStmt struct {
	RawText string
	Expr    any
}

type FormattedArg struct {
	Format string
	Expr   string
}

func FormatForSugarType(sugarType string, cExpr string) FormattedArg {
	switch sugarType {
	case "string", "str":
		return FormattedArg{
			Format: "%s",
			Expr:   fmt.Sprintf("(%s ? %s : \"\")", cExpr, cExpr),
		}
	case "char", "chr":
		return FormattedArg{
			Format: "%c",
			Expr:   cExpr,
		}
	case "bool":
		return FormattedArg{
			Format: "%s",
			Expr:   fmt.Sprintf("((%s) ? \"true\" : \"false\")", cExpr),
		}
	case "float", "f32", "double", "f64":
		return FormattedArg{
			Format: "%.6g",
			Expr:   fmt.Sprintf("(double)(%s)", cExpr),
		}
	case "u64", "usize":
		return FormattedArg{
			Format: "%llu",
			Expr:   fmt.Sprintf("(unsigned long long)(%s)", cExpr),
		}
	default:
		return FormattedArg{
			Format: "%lld",
			Expr:   fmt.Sprintf("(long long)(%s)", cExpr),
		}
	}
}

func escapePrintfString(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			b.WriteString("\\\\")
		case '"':
			b.WriteString("\\\"")
		case '\n':
			b.WriteString("\\n")
		case '\t':
			b.WriteString("\\t")
		case '\r':
			b.WriteString("\\r")
		case '%':
			b.WriteString("%%")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

type interpSegment struct {
	isVar bool
	value string
}

func parseInterpolation(raw string) (segments []interpSegment, hasInterp bool, err error) {
	i := 0
	var lit strings.Builder
	lit.Grow(len(raw))
	for i < len(raw) {
		if raw[i] == '$' && i+1 < len(raw) && raw[i+1] == '{' {
			end := strings.IndexByte(raw[i+2:], '}')
			if end < 0 {
				return nil, false, fmt.Errorf("unclosed ${...} in string %q", raw)
			}
			varName := strings.TrimSpace(raw[i+2 : i+2+end])
			if varName == "" {
				return nil, false, fmt.Errorf("empty ${} placeholder in string %q", raw)
			}
			hasInterp = true
			if lit.Len() > 0 {
				segments = append(segments, interpSegment{isVar: false, value: lit.String()})
				lit.Reset()
			}
			segments = append(segments, interpSegment{isVar: true, value: varName})
			i = i + 2 + end + 1
			continue
		}
		lit.WriteByte(raw[i])
		i++
	}
	if lit.Len() > 0 {
		segments = append(segments, interpSegment{isVar: false, value: lit.String()})
	}
	return segments, hasInterp, nil
}

func EmitPut(
	st PutStmt,
	indent string,
	resolveExpr func(target any) (FormattedArg, error),
) (string, error) {
	if st.Expr == nil {
		segs, hasInterp, err := parseInterpolation(st.RawText)
		if err != nil {
			return "", err
		}
		if !hasInterp {
			return fmt.Sprintf("%sfputs(\"%s\\n\", stdout);\n", indent, escapePrintfString(st.RawText)), nil
		}
		var fmtBuf strings.Builder
		fmtBuf.Grow(len(st.RawText) + 16)
		var args []string
		for _, seg := range segs {
			if !seg.isVar {
				fmtBuf.WriteString(escapePrintfString(seg.value))
				continue
			}
			if resolveExpr == nil {
				return "", fmt.Errorf("cannot resolve interpolated variable %q", seg.value)
			}
			arg, err := resolveExpr(seg.value)
			if err != nil {
				return "", err
			}
			fmtBuf.WriteString(arg.Format)
			args = append(args, arg.Expr)
		}
		fmtBuf.WriteString("\\n")
		if len(args) == 0 {
			return fmt.Sprintf("%sfputs(\"%s\", stdout);\n", indent, fmtBuf.String()), nil
		}
		return fmt.Sprintf("%sfprintf(stdout, \"%s\", %s);\n", indent, fmtBuf.String(), strings.Join(args, ", ")), nil
	}

	arg, err := resolveExpr(st.Expr)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%sfprintf(stdout, \"%s\\n\", %s);\n", indent, arg.Format, arg.Expr), nil
}
