package core

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"sugar/core/borrow"
	s_containers "sugar/core/containers"
	"sugar/core/input"
	s_oop "sugar/core/oop"
	"sugar/core/output"
	"sugar/core/s_mutable"
	s_string "sugar/core/string"
)

// --- Lexer ---

type TokenKind int

const (
	TokEOF TokenKind = iota
	TokIdent
	TokInt
	TokFloat
	TokChar
	TokString
	TokColon       // :
	TokSemi        // ;
	TokComma       // ,
	TokLParen      // (
	TokRParen      // )
	TokLBracket    // [
	TokRBracket    // ]
	TokLBrace      // {
	TokRBrace      // }
	TokLAngle      // <
	TokRAngle      // >
	TokDot         // .
	TokDotDot      // ..
	TokAssign      // =
	TokPlus        // +
	TokMinus       // -
	TokStar        // *
	TokSlash       // /
	TokPercent     // %
	TokPlusAssign  // +=
	TokMinusAssign // -=
	TokStarAssign  // *=
	TokSlashAssign // /=
	TokPctAssign   // %=
	TokAmp         // &
	TokPipe        // |
	TokCaret       // ^
	TokTilde       // ~
	TokLShift      // <<
	TokRShift      // >>
	TokBang        // !
	TokAndAnd      // &&
	TokOrOr        // ||
	TokEQ          // ==
	TokNEQ         // !=
	TokLTE         // <=
	TokGTE         // >=
	TokIndent
	TokDedent
	TokNewline
)

func (k TokenKind) String() string {
	switch k {
	case TokEOF:
		return "EOF"
	case TokIdent:
		return "identifier"
	case TokInt:
		return "integer"
	case TokFloat:
		return "float"
	case TokChar:
		return "char"
	case TokString:
		return "string"
	case TokColon:
		return "':'"
	case TokSemi:
		return "';'"
	case TokComma:
		return "','"
	case TokLParen:
		return "'('"
	case TokRParen:
		return "')'"
	case TokLBracket:
		return "'['"
	case TokRBracket:
		return "']'"
	case TokLBrace:
		return "'{'"
	case TokRBrace:
		return "'}'"
	case TokLAngle:
		return "'<'"
	case TokRAngle:
		return "'>'"
	case TokDot:
		return "'.'"
	case TokDotDot:
		return "'..'"
	case TokAssign:
		return "'='"
	case TokIndent:
		return "indent"
	case TokDedent:
		return "dedent"
	case TokNewline:
		return "newline"
	default:
		return fmt.Sprintf("token(%d)", int(k))
	}
}

type Token struct {
	Kind TokenKind
	Lex  string
	Line int
}

func Tokenize(src string) []Token {
	src = strings.ReplaceAll(src, "\r\n", "\n")

	var stripped strings.Builder
	stripped.Grow(len(src))
	inBlockComment := false
	for i := 0; i < len(src); i++ {
		if !inBlockComment && i+1 < len(src) && src[i] == '/' && src[i+1] == '*' {
			inBlockComment = true
			i++
			continue
		}
		if inBlockComment && i+1 < len(src) && src[i] == '*' && src[i+1] == '/' {
			inBlockComment = false
			i++
			continue
		}
		if inBlockComment {
			if src[i] == '\n' {
				stripped.WriteByte('\n')
			}
			continue
		}
		stripped.WriteByte(src[i])
	}

	lines := strings.Split(stripped.String(), "\n")
	tokens := make([]Token, 0, len(lines)*4)
	indentStack := []int{0}

	for lineIdx, raw := range lines {
		lineNum := lineIdx + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
			continue
		}

		indent := 0
		for _, ch := range raw {
			if ch == ' ' {
				indent++
			} else if ch == '\t' {
				indent += 2
			} else {
				break
			}
		}

		top := indentStack[len(indentStack)-1]
		if indent > top {
			indentStack = append(indentStack, indent)
			tokens = append(tokens, Token{Kind: TokIndent, Lex: "", Line: lineNum})
		} else if indent < top {
			for len(indentStack) > 1 && indentStack[len(indentStack)-1] > indent {
				indentStack = indentStack[:len(indentStack)-1]
				tokens = append(tokens, Token{Kind: TokDedent, Lex: "", Line: lineNum})
			}
		}

		i := indent
		for i < len(raw) {
			ch := raw[i]
			if ch == ' ' || ch == '\t' {
				i++
				continue
			}
			if ch == '#' || (ch == '/' && i+1 < len(raw) && raw[i+1] == '/') {
				break
			}
			if ch == '\'' {
				i++
				var sb strings.Builder
				if i < len(raw) && raw[i] == '\\' && i+1 < len(raw) {
					sb.WriteByte(raw[i])
					sb.WriteByte(raw[i+1])
					i += 2
				} else if i < len(raw) {
					sb.WriteByte(raw[i])
					i++
				}
				if i < len(raw) && raw[i] == '\'' {
					i++
				}
				tokens = append(tokens, Token{Kind: TokChar, Lex: sb.String(), Line: lineNum})
				continue
			}
			if ch == '"' {
				i++
				var sb strings.Builder
				for i < len(raw) && raw[i] != '"' {
					if raw[i] == '\\' && i+1 < len(raw) {
						i++
						switch raw[i] {
						case 'n':
							sb.WriteByte('\n')
						case 't':
							sb.WriteByte('\t')
						case '"':
							sb.WriteByte('"')
						case '\\':
							sb.WriteByte('\\')
						default:
							sb.WriteByte(raw[i])
						}
						i++
						continue
					}
					sb.WriteByte(raw[i])
					i++
				}
				if i < len(raw) && raw[i] == '"' {
					i++
				}
				tokens = append(tokens, Token{Kind: TokString, Lex: sb.String(), Line: lineNum})
				continue
			}
			if i+1 < len(raw) {
				two := raw[i : i+2]
				twoMap := map[string]TokenKind{
					"..": TokDotDot,
					"&&": TokAndAnd,
					"||": TokOrOr,
					"+=": TokPlusAssign,
					"-=": TokMinusAssign,
					"*=": TokStarAssign,
					"/=": TokSlashAssign,
					"%=": TokPctAssign,
					"==": TokEQ,
					"!=": TokNEQ,
					"<=": TokLTE,
					">=": TokGTE,
					"<<": TokLShift,
					">>": TokRShift,
				}
				if k, ok := twoMap[two]; ok {
					tokens = append(tokens, Token{Kind: k, Lex: two, Line: lineNum})
					i += 2
					continue
				}
			}
			if unicode.IsDigit(rune(ch)) {
				start := i
				isFloat := false
				for i < len(raw) && (unicode.IsDigit(rune(raw[i])) || (raw[i] == '.' && !isFloat && i+1 < len(raw) && unicode.IsDigit(rune(raw[i+1])))) {
					if raw[i] == '.' {
						isFloat = true
					}
					i++
				}
				kind := TokInt
				if isFloat {
					kind = TokFloat
				}
				tokens = append(tokens, Token{Kind: kind, Lex: raw[start:i], Line: lineNum})
				continue
			}
			if unicode.IsLetter(rune(ch)) || ch == '_' {
				start := i
				for i < len(raw) && (unicode.IsLetter(rune(raw[i])) || unicode.IsDigit(rune(raw[i])) || raw[i] == '_') {
					i++
				}
				tokens = append(tokens, Token{Kind: TokIdent, Lex: raw[start:i], Line: lineNum})
				continue
			}

			single := map[byte]TokenKind{
				':': TokColon,
				';': TokSemi,
				',': TokComma,
				'(': TokLParen,
				')': TokRParen,
				'[': TokLBracket,
				']': TokRBracket,
				'{': TokLBrace,
				'}': TokRBrace,
				'<': TokLAngle,
				'>': TokRAngle,
				'.': TokDot,
				'=': TokAssign,
				'+': TokPlus,
				'-': TokMinus,
				'*': TokStar,
				'/': TokSlash,
				'%': TokPercent,
				'&': TokAmp,
				'|': TokPipe,
				'^': TokCaret,
				'~': TokTilde,
				'!': TokBang,
			}
			if k, ok := single[ch]; ok {
				tokens = append(tokens, Token{Kind: k, Lex: string(ch), Line: lineNum})
				i++
				continue
			}
			i++
		}
		tokens = append(tokens, Token{Kind: TokNewline, Lex: "\n", Line: lineNum})
	}

	for len(indentStack) > 1 {
		indentStack = indentStack[:len(indentStack)-1]
		tokens = append(tokens, Token{Kind: TokDedent, Lex: "", Line: len(lines)})
	}
	tokens = append(tokens, Token{Kind: TokEOF, Lex: "", Line: len(lines)})
	return tokens
}

// --- AST ---

type Expr interface{}

type IntExpr struct{ Val string }
type FloatExpr struct{ Val string }
type BoolExpr struct{ Val bool }
type CharExpr struct{ Val string }
type StringExpr struct{ Val string }
type VarExpr struct{ Name string }
type CallExpr struct {
	Callee string
	Args   []Expr
}

// MakeMutableExpr is a compile-time mutability grant for one object binding.
// It evaluates to the same object; the compiler uses it to permit mutating
// methods and member writes on that binding.
type MakeMutableExpr struct {
	Type   TypeRef
	Target Expr
}
type MethodCallExpr struct {
	Target Expr
	Method string
	Args   []Expr
}
type MemberAssignStmt struct {
	Target Expr
	Member string
	Value  Expr
}
type MoveExpr struct{ Target string }
type DerefExpr struct{ Inner Expr }
type AllocExpr struct {
	AllocType TypeRef
	Arg       Expr
}
type BorrowExpr struct {
	Target  string
	Mutable bool
}
type BinaryExpr struct {
	Op    string
	Left  Expr
	Right Expr
}

type Stmt interface{}

type CallStmt struct {
	Call CallExpr
	Expr Expr
}

type VarDeclStmt struct {
	Mutable bool
	Type    TypeRef
	Name    string
	Init    Expr
}

type ReturnStmt struct {
	HasExpr bool
	Expr    Expr
}

type IfStmt struct {
	Cond Expr
	Then []Stmt
	Else []Stmt
}

type Param struct {
	Type TypeRef
	Name string
}

type Function struct {
	RetType  TypeRef
	Name     string
	Params   []Param
	Body     []Stmt
	Mutating bool // true for methods declared with the `mutable` modifier
	Private  bool // true for methods declared with the `private` modifier
}

type Program struct {
	Imports   []ImportDecl
	Structs   []s_oop.StructDecl
	Classes   []s_oop.ClassDecl
	Enums     []s_oop.EnumDecl
	Functions []Function
}

// --- Parser ---

type Parser struct {
	toks        []Token
	pos         int
	typeScope   string
	nestedTypes map[string]bool
}

func NewParser(toks []Token) *Parser {
	return &Parser{toks: toks, nestedTypes: make(map[string]bool)}
}

func (p *Parser) cur() Token {
	if p.pos >= len(p.toks) {
		return Token{Kind: TokEOF}
	}
	return p.toks[p.pos]
}

func (p *Parser) peek(offset int) Token {
	idx := p.pos + offset
	if idx < 0 || idx >= len(p.toks) {
		return Token{Kind: TokEOF}
	}
	return p.toks[idx]
}

func (p *Parser) eat(k TokenKind) (Token, error) {
	t := p.cur()
	if t.Kind != k {
		return t, fmt.Errorf("line %d: expected %s, got %s (%q)", t.Line, k.String(), t.Kind.String(), t.Lex)
	}
	p.pos++
	return t, nil
}

func (p *Parser) skipNewlines() {
	for p.cur().Kind == TokNewline {
		p.pos++
	}
}

func (p *Parser) eatTypeClose() error {
	if p.cur().Kind == TokRAngle {
		p.pos++
		return nil
	}
	if p.cur().Kind == TokRShift {
		tok := p.cur()
		tok.Kind = TokRAngle
		tok.Lex = ">"
		p.toks[p.pos] = tok
		p.toks = append(p.toks[:p.pos+1], append([]Token{tok}, p.toks[p.pos+1:]...)...)
		p.pos++
		return nil
	}
	return fmt.Errorf("line %d: expected '>', got %s (%q)", p.cur().Line, p.cur().Kind.String(), p.cur().Lex)
}

func (p *Parser) parseType() (TypeRef, error) {
	t, err := p.eat(TokIdent)
	if err != nil {
		return TypeRef{}, err
	}
	typeName := t.Lex
	if p.typeScope != "" && p.nestedTypes[p.typeScope+"."+typeName] {
		typeName = p.typeScope + "_" + typeName
	}
	for p.cur().Kind == TokDot {
		p.pos++
		seg, err := p.eat(TokIdent)
		if err != nil {
			return TypeRef{}, err
		}
		typeName += "_" + seg.Lex
	}
	if p.cur().Kind == TokLAngle {
		p.pos++
		args := make([]TypeRef, 0, 2)
		for {
			arg, err := p.parseType()
			if err != nil {
				return TypeRef{}, err
			}
			args = append(args, arg)
			if p.cur().Kind == TokComma {
				p.pos++
				continue
			}
			break
		}
		if err := p.eatTypeClose(); err != nil {
			return TypeRef{}, err
		}
		result := TypeRef{Kind: typeName, Args: args}
		if len(args) == 1 {
			inner := args[0]
			result.Inner = &inner
		}
		return result, nil
	}
	return TypeRef{Kind: typeName}, nil
}

func (p *Parser) parseArgList() ([]Expr, error) {
	if _, err := p.eat(TokLParen); err != nil {
		return nil, err
	}
	var args []Expr
	if p.cur().Kind == TokRParen {
		p.pos++
		return args, nil
	}
	for {
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
		if p.cur().Kind == TokComma {
			p.pos++
			continue
		}
		if _, err := p.eat(TokRParen); err != nil {
			return nil, err
		}
		break
	}
	return args, nil
}

// parseDeclBracketTarget parses `[target-type]` for `decl name [target-type] { code }`.
// Handles forms like `[int]`, `[list<int>]`, `[array<string>]`, `[tuple]`, or `[...]`.
func (p *Parser) parseDeclBracketTarget() (string, error) {
	if _, err := p.eat(TokLBracket); err != nil {
		return "", err
	}
	var parts []string
	depth := 1
	for depth > 0 && p.cur().Kind != TokEOF {
		t := p.cur()
		if t.Kind == TokLBracket {
			depth++
			parts = append(parts, t.Lex)
			p.pos++
			continue
		}
		if t.Kind == TokRBracket {
			depth--
			if depth == 0 {
				p.pos++
				break
			}
			parts = append(parts, t.Lex)
			p.pos++
			continue
		}
		if t.Kind != TokNewline && t.Kind != TokIndent && t.Kind != TokDedent {
			parts = append(parts, t.Lex)
		}
		p.pos++
	}
	return strings.TrimSpace(strings.Join(parts, "")), nil
}

// parseDeclBraceBody parses `{ code }` for `decl name [target-type] { code }`.
// Captures raw/tokenized body lines inside `{ ... }` and also parses statements when possible.
func (p *Parser) parseDeclBraceBody() ([]any, string, error) {
	if _, err := p.eat(TokLBrace); err != nil {
		return nil, "", err
	}
	var rawLines []string
	var curLine []string
	var stmts []Stmt
	braceDepth := 1

	for braceDepth > 0 && p.cur().Kind != TokEOF {
		t := p.cur()
		if t.Kind == TokLBrace {
			braceDepth++
			curLine = append(curLine, "{")
			p.pos++
			continue
		}
		if t.Kind == TokRBrace {
			braceDepth--
			if braceDepth == 0 {
				if len(curLine) > 0 {
					rawLines = append(rawLines, strings.Join(curLine, " "))
				}
				p.pos++
				break
			}
			curLine = append(curLine, "}")
			p.pos++
			continue
		}
		if t.Kind == TokNewline {
			if len(curLine) > 0 {
				rawLines = append(rawLines, strings.Join(curLine, " "))
				curLine = nil
			}
			p.pos++
			continue
		}
		if t.Kind == TokIndent || t.Kind == TokDedent {
			p.pos++
			continue
		}
		if t.Kind == TokSemi {
			if len(curLine) > 0 {
				rawLines = append(rawLines, strings.Join(curLine, " "))
				curLine = nil
			}
			p.pos++
			continue
		}
		curLine = append(curLine, t.Lex)
		p.pos++
	}

	rawCode := strings.Join(rawLines, "\n")
	anyBody := make([]any, 0, len(stmts)+1)
	for _, s := range stmts {
		anyBody = append(anyBody, s)
	}
	if rawCode != "" {
		anyBody = append(anyBody, rawCode)
	}
	return anyBody, rawCode, nil
}

func (p *Parser) parsePostfix(expr Expr) (Expr, error) {
	for {
		if p.cur().Kind == TokLBracket {
			p.pos++
			idxExpr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokRBracket); err != nil {
				return nil, err
			}
			expr = s_containers.ContainerIndexExpr{Target: expr, Index: idxExpr}
			continue
		}
		if p.cur().Kind == TokDot {
			p.pos++
			seg, err := p.eat(TokIdent)
			if err != nil {
				return nil, err
			}
			if p.cur().Kind == TokLParen {
				rawArgs, err := p.parseArgList()
				if err != nil {
					return nil, err
				}
				anyArgs := make([]any, len(rawArgs))
				for i, a := range rawArgs {
					anyArgs[i] = a
				}
				expr = MethodCallExpr{Target: expr, Method: seg.Lex, Args: rawArgs}
				continue
			}
			expr = s_oop.MemberAccessExpr{
				Target: expr,
				Member: seg.Lex,
			}
			continue
		}
		break
	}
	return expr, nil
}

func (p *Parser) parsePrimary() (Expr, error) {
	t := p.cur()
	var expr Expr
	switch t.Kind {
	case TokLBracket:
		p.pos++
		var elems []any
		if p.cur().Kind != TokRBracket {
			for {
				el, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				elems = append(elems, el)
				if p.cur().Kind == TokComma {
					p.pos++
					continue
				}
				break
			}
		}
		if _, err := p.eat(TokRBracket); err != nil {
			return nil, err
		}
		expr = s_containers.ContainerExpr{
			Kind:     s_containers.ContainerList,
			Elements: elems,
		}
	case TokLParen:
		p.pos++
		first, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.cur().Kind == TokComma {
			elems := []any{first}
			for p.cur().Kind == TokComma {
				p.pos++
				if p.cur().Kind == TokRParen {
					break
				}
				nextEl, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				elems = append(elems, nextEl)
			}
			if _, err := p.eat(TokRParen); err != nil {
				return nil, err
			}
			expr = s_containers.ContainerExpr{
				Kind:     s_containers.ContainerTuple,
				Elements: elems,
			}
			break
		}
		if _, err := p.eat(TokRParen); err != nil {
			return nil, err
		}
		expr = first
	case TokMinus, TokTilde, TokBang:
		p.pos++
		inner, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		expr = UnaryMathExpr{Op: t.Lex, Expr: inner}
	case TokInt:
		p.pos++
		expr = IntExpr{Val: t.Lex}
	case TokFloat:
		p.pos++
		expr = FloatExpr{Val: t.Lex}
	case TokChar:
		p.pos++
		expr = CharExpr{Val: t.Lex}
	case TokString:
		p.pos++
		expr = StringExpr{Val: t.Lex}
	case TokStar:
		p.pos++
		inner, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		expr = DerefExpr{Inner: inner}
	case TokIdent:
		p.pos++
		if t.Lex == "true" || t.Lex == "false" {
			expr = BoolExpr{Val: t.Lex == "true"}
			break
		}
		if t.Lex == "make_mutable" && p.cur().Kind == TokLAngle {
			p.pos++
			mutableType, err := p.parseType()
			if err != nil {
				return nil, err
			}
			if err := p.eatTypeClose(); err != nil {
				return nil, err
			}
			args, err := p.parseArgList()
			if err != nil {
				return nil, err
			}
			if len(args) != 1 {
				return nil, fmt.Errorf("line %d: make_mutable<T> expects exactly one object", t.Line)
			}
			if _, ok := args[0].(VarExpr); !ok {
				return nil, fmt.Errorf("line %d: make_mutable<T> requires a named object variable", t.Line)
			}
			expr = MakeMutableExpr{Type: mutableType, Target: args[0]}
			break
		}
		if t.Lex == "array" && p.cur().Kind == TokLAngle {
			p.pos++
			elemTyp, err := p.parseType()
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokRAngle); err != nil {
				return nil, err
			}
			rawArgs, err := p.parseArgList()
			if err != nil {
				return nil, err
			}
			anyArgs := make([]any, len(rawArgs))
			for i, a := range rawArgs {
				anyArgs[i] = a
			}
			expr = s_containers.ContainerExpr{
				Kind:     s_containers.ContainerArray,
				ElemType: elemTyp.Kind,
				Elements: anyArgs,
			}
			break
		}
		if t.Lex == "mem_free" {
			if _, err := p.eat(TokLParen); err != nil {
				return nil, err
			}
			byteExpr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokRParen); err != nil {
				return nil, err
			}
			expr = MemFreeExpr{Bytes: byteExpr}
			break
		}
		if t.Lex == "alloc" {
			allocTyp := TypeRef{Kind: "int"}
			if p.cur().Kind == TokLAngle {
				p.pos++
				parsedTyp, err := p.parseType()
				if err != nil {
					return nil, err
				}
				if _, err := p.eat(TokRAngle); err != nil {
					return nil, err
				}
				allocTyp = parsedTyp
			}
			if _, err := p.eat(TokLParen); err != nil {
				return nil, err
			}
			arg, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokRParen); err != nil {
				return nil, err
			}
			expr = AllocExpr{AllocType: allocTyp, Arg: arg}
			break
		}
		if (t.Lex == "borrow" || t.Lex == "borrow_mut") && p.cur().Kind == TokLParen {
			p.pos++
			target, err := p.eat(TokIdent)
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokRParen); err != nil {
				return nil, err
			}
			expr = BorrowExpr{Target: target.Lex, Mutable: t.Lex == "borrow_mut"}
			break
		}
		if t.Lex == "move" && p.cur().Kind == TokLParen {
			p.pos++
			target, err := p.eat(TokIdent)
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokRParen); err != nil {
				return nil, err
			}
			expr = MoveExpr{Target: target.Lex}
			break
		}
		if s_string.IsStringBuiltin(t.Lex) && p.cur().Kind == TokLParen {
			rawArgs, err := p.parseArgList()
			if err != nil {
				return nil, err
			}
			anyArgs := make([]any, len(rawArgs))
			for i, a := range rawArgs {
				anyArgs[i] = a
			}
			expr = s_string.StringBuiltinExpr{Func: t.Lex, Args: anyArgs}
			break
		}
		if IsMathBuiltin(t.Lex) && p.cur().Kind == TokLParen {
			args, err := p.parseArgList()
			if err != nil {
				return nil, err
			}
			expr = MathBuiltinExpr{Func: t.Lex, Args: args}
			break
		}
		name := t.Lex
		if p.cur().Kind == TokLAngle {
			start := p.pos
			p.pos++
			args := []TypeRef{}
			valid := true
			for {
				arg, parseErr := p.parseType()
				if parseErr != nil {
					valid = false
					break
				}
				args = append(args, arg)
				if p.cur().Kind == TokComma {
					p.pos++
					continue
				}
				if closeErr := p.eatTypeClose(); closeErr != nil {
					valid = false
				}
				break
			}
			if valid && p.cur().Kind == TokLParen {
				genericType := TypeRef{Kind: name, Args: args}
				callArgs, callErr := p.parseArgList()
				if callErr != nil {
					return nil, callErr
				}
				expr = CallExpr{Callee: genericConcreteName(genericType), Args: callArgs}
				break
			}
			p.pos = start
		}
		if p.cur().Kind == TokLParen {
			args, err := p.parseArgList()
			if err != nil {
				return nil, err
			}
			expr = CallExpr{Callee: name, Args: args}
			break
		}
		expr = VarExpr{Name: name}
	default:
		return nil, fmt.Errorf("line %d: unexpected token %s (%q) in expression", t.Line, t.Kind.String(), t.Lex)
	}
	return p.parsePostfix(expr)
}

func (p *Parser) parseMultiplicative() (Expr, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		t := p.cur()
		if t.Kind == TokStar || t.Kind == TokSlash || t.Kind == TokPercent {
			p.pos++
			right, err := p.parsePrimary()
			if err != nil {
				return nil, err
			}
			left = BinaryMathExpr{Op: t.Lex, Left: left, Right: right}
		} else {
			break
		}
	}
	return left, nil
}

func (p *Parser) parseAdditive() (Expr, error) {
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}
	for {
		t := p.cur()
		if t.Kind == TokPlus || t.Kind == TokMinus {
			p.pos++
			right, err := p.parseMultiplicative()
			if err != nil {
				return nil, err
			}
			left = BinaryMathExpr{Op: t.Lex, Left: left, Right: right}
		} else {
			break
		}
	}
	return left, nil
}

func (p *Parser) parseShift() (Expr, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	for {
		t := p.cur()
		if t.Kind == TokLShift || t.Kind == TokRShift {
			p.pos++
			right, err := p.parseAdditive()
			if err != nil {
				return nil, err
			}
			left = BinaryMathExpr{Op: t.Lex, Left: left, Right: right}
		} else {
			break
		}
	}
	return left, nil
}

func (p *Parser) parseBitwiseAnd() (Expr, error) {
	left, err := p.parseShift()
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == TokAmp {
		p.pos++
		right, err := p.parseShift()
		if err != nil {
			return nil, err
		}
		left = BinaryMathExpr{Op: "&", Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseBitwiseXor() (Expr, error) {
	left, err := p.parseBitwiseAnd()
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == TokCaret {
		p.pos++
		right, err := p.parseBitwiseAnd()
		if err != nil {
			return nil, err
		}
		left = BinaryMathExpr{Op: "^", Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseBitwiseOr() (Expr, error) {
	left, err := p.parseBitwiseXor()
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == TokPipe {
		p.pos++
		right, err := p.parseBitwiseXor()
		if err != nil {
			return nil, err
		}
		left = BinaryMathExpr{Op: "|", Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseExpr() (Expr, error) {
	left, err := p.parseBitwiseOr()
	if err != nil {
		return nil, err
	}
	t := p.cur()
	switch t.Kind {
	case TokRAngle, TokLAngle, TokGTE, TokLTE, TokEQ, TokNEQ:
		p.pos++
		right, err := p.parseBitwiseOr()
		if err != nil {
			return nil, err
		}
		left = BinaryMathExpr{Op: t.Lex, Left: left, Right: right}
	}
	for p.cur().Kind == TokAndAnd {
		p.pos++
		right, err := p.parseBitwiseOr()
		if err != nil {
			return nil, err
		}
		left = BinaryExpr{Op: "&&", Left: left, Right: right}
	}
	for p.cur().Kind == TokOrOr {
		p.pos++
		right, err := p.parseBitwiseOr()
		if err != nil {
			return nil, err
		}
		left = BinaryExpr{Op: "||", Left: left, Right: right}
	}
	return left, nil
}

func (p *Parser) parseBlock() ([]Stmt, error) {
	p.skipNewlines()
	if _, err := p.eat(TokIndent); err != nil {
		return nil, err
	}
	stmts := make([]Stmt, 0, 8)
	for {
		p.skipNewlines()
		t := p.cur()
		if t.Kind == TokDedent || t.Kind == TokEOF {
			if t.Kind == TokDedent {
				p.pos++
			}
			break
		}
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
	}
	return stmts, nil
}

func isAssignToken(k TokenKind) bool {
	switch k {
	case TokAssign, TokPlusAssign, TokMinusAssign, TokStarAssign, TokSlashAssign, TokPctAssign:
		return true
	default:
		return false
	}
}

func (p *Parser) parseIfStmt() (IfStmt, error) {
	p.pos++
	cond, err := p.parseExpr()
	if err != nil {
		return IfStmt{}, err
	}
	if _, err := p.eat(TokColon); err != nil {
		return IfStmt{}, err
	}
	var thenStmts []Stmt
	if p.cur().Kind == TokNewline {
		thenStmts, err = p.parseBlock()
		if err != nil {
			return IfStmt{}, err
		}
	} else {
		s, err := p.parseStmt()
		if err != nil {
			return IfStmt{}, err
		}
		thenStmts = []Stmt{s}
	}

	p.skipNewlines()
	var elseStmts []Stmt
	if p.cur().Kind == TokIdent && p.cur().Lex == "else" {
		p.pos++
		if p.cur().Kind == TokIdent && p.cur().Lex == "if" {
			nestedIf, err := p.parseIfStmt()
			if err != nil {
				return IfStmt{}, err
			}
			elseStmts = []Stmt{nestedIf}
		} else {
			if _, err := p.eat(TokColon); err != nil {
				return IfStmt{}, err
			}
			if p.cur().Kind == TokNewline {
				elseStmts, err = p.parseBlock()
				if err != nil {
					return IfStmt{}, err
				}
			} else {
				s, err := p.parseStmt()
				if err != nil {
					return IfStmt{}, err
				}
				elseStmts = []Stmt{s}
			}
		}
	}
	return IfStmt{Cond: cond, Then: thenStmts, Else: elseStmts}, nil
}

// parseDeclStmt handles `decl name [target-type] { code }` cleanly and permissively.
func (p *Parser) parseDeclStmt() (Stmt, error) {
	p.pos++ // consume 'decl'
	opTok, err := p.eat(TokIdent)
	if err != nil {
		return nil, err
	}
	targetType := ""
	if p.cur().Kind == TokLBracket {
		targetType, err = p.parseDeclBracketTarget()
		if err != nil {
			return nil, err
		}
	} else if p.cur().Kind == TokLParen {
		// Backward-compatibility skip for parenthesized lists if encountered
		p.pos++
		depth := 1
		for depth > 0 && p.cur().Kind != TokEOF {
			if p.cur().Kind == TokLParen {
				depth++
			} else if p.cur().Kind == TokRParen {
				depth--
			}
			p.pos++
		}
	}
	var anyBody []any
	if p.cur().Kind == TokLBrace {
		anyBody, _, err = p.parseDeclBraceBody()
		if err != nil {
			return nil, err
		}
	} else if p.cur().Kind == TokColon {
		p.pos++
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		anyBody = make([]any, len(body))
		for i, b := range body {
			anyBody[i] = b
		}
	}
	kindName := opTok.Lex
	if targetType != "" {
		kindName = targetType
	}
	return s_oop.DeclOverloadStmt{Kind: kindName, Name: opTok.Lex, Body: anyBody}, nil
}

func (p *Parser) parseStmt() (Stmt, error) {
	t := p.cur()
	if t.Kind == TokIdent && t.Lex == "decl" {
		return p.parseDeclStmt()
	}
	if t.Kind == TokIdent && t.Lex == "for" {
		return p.parseForStmt()
	}
	if t.Kind == TokIdent && t.Lex == "pass" {
		return p.parsePassStmt(), nil
	}
	if t.Kind == TokIdent && t.Lex == "match" {
		return p.parseMatchStmt()
	}
	if t.Kind == TokIdent && t.Lex == "puts" {
		p.pos++
		if _, err := p.eat(TokLParen); err != nil {
			return nil, err
		}
		var putStmt output.PutStmt
		if p.cur().Kind == TokString {
			strTok := p.cur()
			p.pos++
			putStmt = output.PutStmt{RawText: strTok.Lex}
		} else {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			putStmt = output.PutStmt{Expr: expr}
		}
		if _, err := p.eat(TokRParen); err != nil {
			return nil, err
		}
		return putStmt, nil
	}

	if t.Kind == TokIdent && t.Lex == "gets" {
		p.pos++
		if _, err := p.eat(TokLParen); err != nil {
			return nil, err
		}
		targetTok, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		getStmt := input.GetStmt{Target: targetTok.Lex}
		if p.cur().Kind == TokComma {
			p.pos++
			paramName, err := p.eat(TokIdent)
			if err != nil {
				return nil, err
			}
			if paramName.Lex != "caption" {
				return nil, fmt.Errorf("line %d: unexpected parameter %q in gets", paramName.Line, paramName.Lex)
			}
			if _, err := p.eat(TokAssign); err != nil {
				return nil, err
			}
			capTok, err := p.eat(TokString)
			if err != nil {
				return nil, err
			}
			getStmt.HasCaption = true
			getStmt.Caption = capTok.Lex
		}
		if _, err := p.eat(TokRParen); err != nil {
			return nil, err
		}
		return getStmt, nil
	}

	if t.Kind == TokIdent && t.Lex == "return" {
		p.pos++
		if p.cur().Kind == TokNewline || p.cur().Kind == TokDedent || p.cur().Kind == TokEOF {
			return ReturnStmt{HasExpr: false}, nil
		}
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return ReturnStmt{HasExpr: true, Expr: expr}, nil
	}

	if t.Kind == TokIdent && t.Lex == "loop" {
		p.pos++
		if _, err := p.eat(TokColon); err != nil {
			return nil, err
		}
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		return LoopStmt{Body: body}, nil
	}

	if t.Kind == TokIdent && t.Lex == "if" {
		return p.parseIfStmt()
	}

	if t.Kind == TokIdent && p.peek(1).Kind == TokDot && p.peek(2).Kind == TokIdent && p.peek(3).Kind == TokAssign {
		target := VarExpr{Name: t.Lex}
		p.pos += 2
		member, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		p.pos++ // '='
		value, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return MemberAssignStmt{Target: target, Member: member.Lex, Value: value}, nil
	}
	if t.Kind == TokIdent && isAssignToken(p.peek(1).Kind) {
		target := t.Lex
		p.pos++
		opTok := p.cur()
		p.pos++
		rhs, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return s_mutable.CompoundAssignStmt{
			Target: target,
			Op:     opTok.Lex,
			Expr:   rhs,
		}, nil
	}

	if t.Kind == TokIdent && (p.peek(1).Kind == TokLParen || p.peek(1).Kind == TokDot || p.peek(1).Kind == TokLBracket || (t.Lex == "make_mutable" && p.peek(1).Kind == TokLAngle)) {
		// Parse the complete expression, not just a primary. This is important
		// for receiver calls such as this.method(), chained calls, and calls
		// whose receiver is itself a member/index expression.
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		switch call := expr.(type) {
		case CallExpr:
			return CallStmt{Call: call}, nil
		case MethodCallExpr:
			return CallStmt{Expr: call}, nil
		case s_containers.ContainerMemberCallExpr:
			return CallStmt{Call: CallExpr{Callee: "container_" + call.Member, Args: []Expr{call.Target}}}, nil
		case MakeMutableExpr:
			return CallStmt{Expr: call}, nil
		default:
			return nil, fmt.Errorf("line %d: expected function or method call statement, got %T", t.Line, expr)
		}
	}

	isMutable := false
	if t.Kind == TokIdent && t.Lex == "mutable" {
		isMutable = true
		p.pos++
	}
	typ, err := p.parseType()
	if err != nil {
		return nil, err
	}
	nameTok, err := p.eat(TokIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.eat(TokAssign); err != nil {
		return nil, err
	}
	initExpr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if call, ok := initExpr.(CallExpr); ok && typ.Kind != "Container" && len(typ.Args) > 0 && call.Callee == typ.Kind {
		call.Callee = genericConcreteName(typ)
		initExpr = call
	}
	if typ.Kind == "Container" {
		if _, ok := initExpr.(CallExpr); ok { /* Container() creates an empty dynamic container */
		}
	}
	if s_containers.IsContainerType(typ.Kind) {
		if cLit, ok := initExpr.(s_containers.ContainerExpr); ok {
			cLit.Kind = s_containers.ClassifyContainerType(typ.Kind)
			if typ.Inner != nil {
				cLit.ElemType = typ.Inner.Kind
			}
			initExpr = cLit
		}
	}
	return VarDeclStmt{Mutable: isMutable, Type: typ, Name: nameTok.Lex, Init: initExpr}, nil
}

func (p *Parser) parseParams() ([]Param, error) {
	if _, err := p.eat(TokLParen); err != nil {
		return nil, err
	}
	var params []Param
	if p.cur().Kind == TokRParen {
		p.pos++
		return params, nil
	}
	for {
		ptyp, err := p.parseType()
		if err != nil {
			return nil, err
		}
		pname, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		params = append(params, Param{Type: ptyp, Name: pname.Lex})
		if p.cur().Kind == TokComma {
			p.pos++
			continue
		}
		if _, err := p.eat(TokRParen); err != nil {
			return nil, err
		}
		break
	}
	return params, nil
}

func (p *Parser) parseTypeParams() ([]string, error) {
	if p.cur().Kind != TokLAngle {
		return nil, nil
	}
	p.pos++
	var params []string
	seen := map[string]bool{}
	for {
		tok, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		if seen[tok.Lex] {
			return nil, fmt.Errorf("line %d: duplicate generic parameter %q", tok.Line, tok.Lex)
		}
		seen[tok.Lex] = true
		params = append(params, tok.Lex)
		if p.cur().Kind == TokComma {
			p.pos++
			continue
		}
		if _, err := p.eat(TokRAngle); err != nil {
			return nil, err
		}
		break
	}
	return params, nil
}

func (p *Parser) parseOOPBody(prog *Program, owner string) ([]s_oop.FieldDecl, error) {
	previousScope := p.typeScope
	p.typeScope = owner
	defer func() { p.typeScope = previousScope }()
	if _, err := p.eat(TokColon); err != nil {
		return nil, err
	}
	p.skipNewlines()
	if _, err := p.eat(TokIndent); err != nil {
		return nil, err
	}
	var fields []s_oop.FieldDecl
	for {
		p.skipNewlines()
		t := p.cur()
		if t.Kind == TokDedent || t.Kind == TokEOF {
			if t.Kind == TokDedent {
				p.pos++
			}
			break
		}
		if t.Kind == TokIdent && (t.Lex == "struct" || t.Lex == "class") {
			kind := t.Lex
			p.pos++
			nameTok, err := p.eat(TokIdent)
			if err != nil {
				return nil, err
			}
			nestedName := owner + "_" + nameTok.Lex
			p.nestedTypes[owner+"."+nameTok.Lex] = true
			nestedFields, err := p.parseOOPBody(prog, nestedName)
			if err != nil {
				return nil, err
			}
			decl := s_oop.StructDecl{Name: nestedName, Fields: nestedFields}
			if kind == "class" {
				prog.Classes = append(prog.Classes, s_oop.ClassDecl{Name: nestedName, Fields: nestedFields})
			} else {
				prog.Structs = append(prog.Structs, decl)
			}
			continue
		}
		if t.Kind == TokIdent && t.Lex == "enum" {
			p.pos++
			nameTok, err := p.eat(TokIdent)
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokColon); err != nil {
				return nil, err
			}
			p.skipNewlines()
			if _, err := p.eat(TokIndent); err != nil {
				return nil, err
			}
			var variants []string
			var values []int64
			for {
				p.skipNewlines()
				if p.cur().Kind == TokDedent || p.cur().Kind == TokEOF {
					if p.cur().Kind == TokDedent {
						p.pos++
					}
					break
				}
				v, err := p.eat(TokIdent)
				if err != nil {
					return nil, err
				}
				variants = append(variants, v.Lex)
				value := int64(-1)
				if p.cur().Kind == TokAssign {
					p.pos++
					negative := false
					if p.cur().Kind == TokMinus {
						negative = true
						p.pos++
					}
					num, err := p.eat(TokInt)
					if err != nil {
						return nil, fmt.Errorf("line %d: enum discriminant must be an integer literal", p.cur().Line)
					}
					parsed, parseErr := strconv.ParseInt(num.Lex, 0, 64)
					if parseErr != nil {
						return nil, fmt.Errorf("line %d: invalid enum discriminant %q", num.Line, num.Lex)
					}
					if negative {
						parsed = -parsed
					}
					value = parsed
				}
				values = append(values, value)
			}
			p.nestedTypes[owner+"."+nameTok.Lex] = true
			prog.Enums = append(prog.Enums, s_oop.EnumDecl{Name: owner + "_" + nameTok.Lex, Variants: variants, Values: values})
			continue
		}
		isMut := false
		isPrivate := false
		for p.cur().Kind == TokIdent && (p.cur().Lex == "mutable" || p.cur().Lex == "private") {
			if p.cur().Lex == "mutable" {
				isMut = true
			} else {
				isPrivate = true
			}
			p.pos++
		}
		typ, err := p.parseType()
		if err != nil {
			return nil, err
		}
		nameTok, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		if p.cur().Kind == TokLParen {
			params, err := p.parseParams()
			if err != nil {
				return nil, err
			}
			if _, err := p.eat(TokColon); err != nil {
				return nil, err
			}
			body, err := p.parseBlock()
			if err != nil {
				return nil, err
			}
			recvType := TypeRef{Kind: "borrowed", Inner: &TypeRef{Kind: owner}}
			methodParams := make([]Param, 0, len(params)+1)
			methodParams = append(methodParams, Param{Type: recvType, Name: "this"})
			methodParams = append(methodParams, params...)
			prog.Functions = append(prog.Functions, Function{RetType: typ, Name: owner + "_" + nameTok.Lex, Params: methodParams, Body: body, Mutating: isMut, Private: isPrivate})
			continue
		}
		if p.cur().Kind == TokAssign {
			p.pos++
			if _, err := p.parseExpr(); err != nil {
				return nil, err
			}
		}
		fields = append(fields, s_oop.FieldDecl{Type: typ.String(), Name: nameTok.Lex, Mutable: isMut, Private: isPrivate})
	}
	return fields, nil
}

func (p *Parser) parseImportStmt() ([]ImportDecl, error) {
	p.pos++ // consume 'import'
	first, err := p.eat(TokIdent)
	if err != nil {
		return nil, err
	}
	basePath := []string{first.Lex}
	for p.cur().Kind == TokDot {
		p.pos++
		seg, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		basePath = append(basePath, seg.Lex)
	}
	// Support colon-block imports: import pkg.sub: (indented item list)
	if p.cur().Kind == TokColon {
		p.pos++
		p.skipNewlines()
		if _, err := p.eat(TokIndent); err != nil {
			return nil, err
		}
		var decls []ImportDecl
		for {
			p.skipNewlines()
			t := p.cur()
			if t.Kind == TokDedent || t.Kind == TokEOF {
				if t.Kind == TokDedent {
					p.pos++
				}
				break
			}
			itemTok, err := p.eat(TokIdent)
			if err != nil {
				return nil, err
			}
			fullPath := append(append([]string{}, basePath...), itemTok.Lex)
			if p.cur().Kind == TokIdent && p.cur().Lex == "as" {
				p.pos++
				if _, err := p.eat(TokIdent); err != nil {
					return nil, err
				}
			}
			decls = append(decls, ImportDecl{Path: fullPath})
		}
		return decls, nil
	}
	if p.cur().Kind == TokIdent && p.cur().Lex == "as" {
		p.pos++
		if _, err := p.eat(TokIdent); err != nil {
			return nil, err
		}
	}
	for p.cur().Kind == TokNewline || p.cur().Kind == TokSemi {
		p.pos++
	}
	return []ImportDecl{{Path: basePath}}, nil
}

func (p *Parser) ParseProgram() (Program, error) {
	var prog Program
	for {
		p.skipNewlines()
		t := p.cur()
		if t.Kind == TokEOF {
			break
		}
		if t.Kind == TokIdent && t.Lex == "import" {
			imps, err := p.parseImportStmt()
			if err != nil {
				return prog, err
			}
			prog.Imports = append(prog.Imports, imps...)
			continue
		}
		if t.Kind == TokIdent && t.Lex == "decl" {
			declStmt, err := p.parseDeclStmt()
			if err != nil {
				return prog, err
			}
			if d, ok := declStmt.(s_oop.DeclOverloadStmt); ok {
				prog.Functions = append(prog.Functions, Function{
					RetType: TypeRef{Kind: "void"},
					Name:    "__sugar_decl_" + sanitizeDeclIdent(d.Kind) + "_" + sanitizeDeclIdent(d.Name),
					Body:    []Stmt{d},
				})
			}
			continue
		}
		if t.Kind == TokIdent && t.Lex == "enum" {
			p.pos++
			nameTok, err := p.eat(TokIdent)
			if err != nil {
				return prog, err
			}
			if _, err := p.eat(TokColon); err != nil {
				return prog, err
			}
			p.skipNewlines()
			if _, err := p.eat(TokIndent); err != nil {
				return prog, err
			}
			var variants []string
			var values []int64
			for {
				p.skipNewlines()
				vt := p.cur()
				if vt.Kind == TokDedent || vt.Kind == TokEOF {
					if vt.Kind == TokDedent {
						p.pos++
					}
					break
				}
				vTok, err := p.eat(TokIdent)
				if err != nil {
					return prog, err
				}
				variants = append(variants, vTok.Lex)
				value := int64(-1)
				if p.cur().Kind == TokAssign {
					p.pos++
					negative := false
					if p.cur().Kind == TokMinus {
						negative = true
						p.pos++
					}
					num, err := p.eat(TokInt)
					if err != nil {
						return prog, fmt.Errorf("line %d: enum discriminant must be an integer literal", p.cur().Line)
					}
					parsed, parseErr := strconv.ParseInt(num.Lex, 0, 64)
					if parseErr != nil {
						return prog, fmt.Errorf("line %d: invalid enum discriminant %q", num.Line, num.Lex)
					}
					if negative {
						parsed = -parsed
					}
					value = parsed
				}
				values = append(values, value)
				p.skipNewlines()
			}
			prog.Enums = append(prog.Enums, s_oop.EnumDecl{Name: nameTok.Lex, Variants: variants, Values: values})
			continue
		}
		if t.Kind == TokIdent && t.Lex == "struct" {
			p.pos++
			nameTok, err := p.eat(TokIdent)
			if err != nil {
				return prog, err
			}
			typeParams, err := p.parseTypeParams()
			if err != nil {
				return prog, err
			}
			fields, err := p.parseOOPBody(&prog, nameTok.Lex)
			if err != nil {
				return prog, err
			}
			prog.Structs = append(prog.Structs, s_oop.StructDecl{Name: nameTok.Lex, TypeParams: typeParams, Fields: fields})
			continue
		}
		if t.Kind == TokIdent && t.Lex == "class" {
			p.pos++
			nameTok, err := p.eat(TokIdent)
			if err != nil {
				return prog, err
			}
			typeParams, err := p.parseTypeParams()
			if err != nil {
				return prog, err
			}
			fields, err := p.parseOOPBody(&prog, nameTok.Lex)
			if err != nil {
				return prog, err
			}
			prog.Classes = append(prog.Classes, s_oop.ClassDecl{Name: nameTok.Lex, TypeParams: typeParams, Fields: fields})
			continue
		}
		retType, err := p.parseType()
		if err != nil {
			return prog, err
		}
		nameTok, err := p.eat(TokIdent)
		if err != nil {
			return prog, err
		}
		params, err := p.parseParams()
		if err != nil {
			return prog, err
		}
		if _, err := p.eat(TokColon); err != nil {
			return prog, err
		}
		body, err := p.parseBlock()
		if err != nil {
			return prog, err
		}
		prog.Functions = append(prog.Functions, Function{
			RetType: retType,
			Name:    nameTok.Lex,
			Params:  params,
			Body:    body,
		})
	}
	return prog, nil
}

// --- Type & Borrow Parameter Helpers ---

func sugarTypeToC99(t TypeRef, userTypes ...map[string]bool) (string, error) {
	known := map[string]bool{}
	if len(userTypes) > 0 && userTypes[0] != nil {
		known = userTypes[0]
	}
	if t.Kind == "void" {
		return "void", nil
	}
	if t.Kind == "Container" {
		return "SugarContainer", nil
	}
	if len(t.Args) > 0 {
		return genericConcreteName(t), nil
	}
	switch s_containers.ClassifyContainerType(t.Kind) {
	case s_containers.ContainerList:
		return "SugarList", nil
	case s_containers.ContainerArray:
		return "SugarArray", nil
	case s_containers.ContainerTuple:
		return "SugarTuple", nil
	}
	if s_string.IsStringType(t.Kind) {
		return s_string.C99StringType(), nil
	}
	if IsAnyType(t.Kind) {
		return "SugarAny", nil
	}
	if t.Kind == "borrowed" || t.Kind == "owned" {
		if t.Inner == nil {
			return "", fmt.Errorf("%s requires an inner type", t.Kind)
		}
		innerC, err := sugarTypeToC99(*t.Inner, known)
		if err != nil {
			return "", err
		}
		if t.Kind == "borrowed" && (t.Inner.IsPointerLike() || IsAnyType(t.Inner.Kind) || s_string.IsStringType(t.Inner.Kind)) {
			return innerC, nil
		}
		return innerC + "*", nil
	}
	if known[t.Kind] {
		return t.Kind, nil
	}
	return t.C99Type()
}

func isBorrowedParam(t TypeRef) bool {
	return t.Kind == "borrowed" && t.Inner != nil && !t.Inner.IsPointerLike() && !IsAnyType(t.Inner.Kind) && !s_string.IsStringType(t.Inner.Kind)
}

type funcSigInfo struct {
	RetType  TypeRef
	Params   []Param
	Mutating bool
	Private  bool
}

// --- Ownership & Borrow Checker + C99 Codegen ---

type coreExprEmitter struct {
	buf             *borrow.Buffer
	declTypes       map[string]TypeRef
	paramRefs       map[string]bool
	funcSigs        map[string]funcSigInfo
	oopReg          *s_oop.Registry
	mutableObjects  map[string]bool
	currentMutating bool
	currentType     string
}

func (c *coreExprEmitter) emit(e Expr) (string, error) {
	return c.CheckAndEmitExpr(e, c.buf)
}

func (c *coreExprEmitter) emitAny(x any) (string, error) {
	return c.CheckAndEmitExpr(x, c.buf)
}

func sanitizeDeclIdent(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' {
			b.WriteByte(c)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func sanitizeCallee(callee string) string {
	return strings.ReplaceAll(callee, ".", "_")
}

func (c *coreExprEmitter) readVarExpr(name string) (string, error) {
	if err := c.buf.CheckRead(name); err != nil {
		return "", err
	}
	if c.paramRefs[name] {
		return fmt.Sprintf("(*%s)", name), nil
	}
	return name, nil
}

func (c *coreExprEmitter) inferType(expr any) string {
	if v, ok := expr.(VarExpr); ok {
		if typ, exists := c.declTypes[v.Name]; exists {
			if typ.Kind == "borrowed" && typ.Inner != nil {
				typ = *typ.Inner
			}
			if typ.Kind == "Container" {
				return "Container"
			}
			if len(typ.Args) > 0 {
				return genericConcreteName(typ)
			}
			return typ.Kind
		}
	}
	if member, ok := expr.(s_oop.MemberAccessExpr); ok {
		owner := c.inferType(member.Target)
		if c.oopReg != nil {
			if cl, exists := c.oopReg.Classes[owner]; exists {
				for _, f := range cl.Fields {
					if f.Name == member.Member {
						if strings.HasPrefix(f.Type, "Container<") {
							return "Container"
						}
						return f.Type
					}
				}
			}
			if st, exists := c.oopReg.Structs[owner]; exists {
				for _, f := range st.Fields {
					if f.Name == member.Member {
						if strings.HasPrefix(f.Type, "Container<") {
							return "Container"
						}
						return f.Type
					}
				}
			}
		}
	}
	if mc, ok := expr.(MethodCallExpr); ok {
		name := sanitizeCallee(c.inferType(mc.Target) + "_" + mc.Method)
		if sig, exists := c.funcSigs[name]; exists {
			return sig.RetType.Kind
		}
	}
	if call, ok := expr.(CallExpr); ok {
		if call.Callee == "Container" {
			return "Container"
		}
		if c.oopReg != nil {
			if _, ok := c.oopReg.Structs[call.Callee]; ok {
				return call.Callee
			}
			if _, ok := c.oopReg.Classes[call.Callee]; ok {
				return call.Callee
			}
		}
		name := sanitizeCallee(call.Callee)
		if sig, ok := c.funcSigs[name]; ok {
			return sig.RetType.Kind
		}
		if sig, ok := c.funcSigs[call.Callee]; ok {
			return sig.RetType.Kind
		}
	}
	return inferExprType(expr, c.declTypes)
}

func (c *coreExprEmitter) emitCallArg(arg Expr, expectedType TypeRef) (string, error) {
	code, err := c.emit(arg)
	if err != nil {
		return "", err
	}
	argKind := c.inferType(arg)

	if expectedType.Kind == "borrowed" {
		if isBorrowedParam(expectedType) {
			if v, ok := arg.(VarExpr); ok && c.paramRefs[v.Name] {
				return v.Name, nil
			}
			if argKind == "borrowed" || argKind == "owned" {
				return code, nil
			}
			return fmt.Sprintf("&(%s)", code), nil
		}
		return code, nil
	}

	if IsAnyType(expectedType.Kind) {
		return BoxExprForAny(argKind, code), nil
	}

	if IsAnyType(argKind) && !IsAnyType(expectedType.Kind) {
		targetKind := expectedType.Kind
		if expectedType.Inner != nil {
			targetKind = expectedType.Inner.Kind
		}
		return UnboxExprFromAny(targetKind, code), nil
	}

	return code, nil
}

func (c *coreExprEmitter) CheckAndEmitExpr(expr any, buf *borrow.Buffer) (string, error) {
	if name, ok := expr.(string); ok {
		return c.readVarExpr(name)
	}
	switch v := expr.(type) {
	case s_containers.ContainerExpr:
		return s_containers.EmitContainerLiteral(v, c.emitAny)
	case s_containers.ContainerIndexExpr:
		if c.inferType(v.Target) == "Container" {
			return s_containers.EmitDynamicContainerIndex(v.Target, v.Index, c.emitAny)
		}
		tKind := s_containers.ClassifyContainerType(c.inferType(v.Target))
		if tKind != s_containers.ContainerNone {
			elemTyp := "int"
			if tRef, ok := c.declTypes[fmt.Sprint(v.Target)]; ok && tRef.Inner != nil {
				elemTyp = tRef.Inner.Kind
			}
			return s_containers.EmitContainerIndex(v, tKind, elemTyp, c.emitAny)
		}
		return s_string.EmitStringIndex(s_string.StringIndexExpr{Target: v.Target, Index: v.Index}, c.emitAny)
	case s_containers.ContainerMemberCallExpr:
		tKind := s_containers.ClassifyContainerType(c.inferType(v.Target))
		return s_containers.EmitContainerMemberCall(v, tKind, c.emitAny)
	case s_oop.MemberAccessExpr:
		targetType := c.inferType(v.Target)
		if c.oopReg != nil && targetType != c.currentType {
			fields := []s_oop.FieldDecl{}
			if cl, ok := c.oopReg.Classes[targetType]; ok {
				fields = cl.Fields
			}
			if st, ok := c.oopReg.Structs[targetType]; ok {
				fields = st.Fields
			}
			for _, field := range fields {
				if field.Name == v.Member && field.Private {
					return "", fmt.Errorf("member %s.%s is private", targetType, v.Member)
				}
			}
		}
		// Enum variants use qualified syntax (EnumName.VariantName). They are
		// constants, not runtime member accesses on a variable named EnumName.
		if enumName, ok := v.Target.(VarExpr); ok && c.oopReg != nil {
			if enumDecl, exists := c.oopReg.Enums[enumName.Name]; exists {
				for _, variant := range enumDecl.Variants {
					if variant == v.Member {
						return fmt.Sprintf("%s_%s", enumName.Name, variant), nil
					}
				}
				return "", fmt.Errorf("unknown variant '%s' for enum '%s'", v.Member, enumName.Name)
			}
		}
		targetType = c.inferType(v.Target)
		isBorrowed := false
		if ve, ok := v.Target.(VarExpr); ok {
			if tRef, exists := c.declTypes[ve.Name]; exists && tRef.Kind == "borrowed" {
				isBorrowed = true
			}
		}
		return s_oop.EmitMemberAccess(v, targetType, v.IsMutBorrow, isBorrowed, c.oopReg, c.emitAny)
	case s_string.StringIndexExpr:
		return s_string.EmitStringIndex(v, c.emitAny)
	case s_string.StringBuiltinExpr:
		return s_string.EmitStringBuiltin(v, c.emitAny)
	case IntExpr:
		return v.Val, nil
	case FloatExpr:
		return v.Val, nil
	case BoolExpr:
		if v.Val {
			return "true", nil
		}
		return "false", nil
	case CharExpr:
		return fmt.Sprintf("'%s'", v.Val), nil
	case StringExpr:
		return fmt.Sprintf("%q", v.Val), nil
	case VarExpr:
		if v.Name == "this" {
			return "this", nil
		}
		if strings.Contains(v.Name, ".") {
			parts := strings.Split(v.Name, ".")
			if len(parts) == 2 {
				if en, ok := c.oopReg.Enums[parts[0]]; ok {
					for _, variant := range en.Variants {
						if variant == parts[1] {
							return fmt.Sprintf("%s_%s", parts[0], parts[1]), nil
						}
					}
				}
			}
			return sanitizeDeclIdent(v.Name), nil
		}
		return c.readVarExpr(v.Name)
	case MakeMutableExpr:
		if _, ok := v.Target.(VarExpr); !ok {
			return "", fmt.Errorf("make_mutable<T> requires a named object variable")
		}
		if target, ok := v.Target.(VarExpr); ok {
			if actual, exists := c.declTypes[target.Name]; exists {
				if actual.Kind == "borrowed" && actual.Inner != nil {
					actual = *actual.Inner
				}
				if genericConcreteName(v.Type) != genericConcreteName(actual) {
					return "", fmt.Errorf("make_mutable type %s does not match object %s of type %s", v.Type.String(), target.Name, actual.String())
				}
			}
		}
		return c.emit(v.Target)
	case MethodCallExpr:
		targetType := c.inferType(v.Target)
		if targetType != "Container" && s_containers.ClassifyContainerType(targetType) == s_containers.ContainerNone {
			calleeName := sanitizeCallee(targetType + "_" + v.Method)
			if sig, exists := c.funcSigs[calleeName]; exists && sig.Private && c.currentType != targetType {
				return "", fmt.Errorf("method %s.%s is private", targetType, v.Method)
			}
			if sig, exists := c.funcSigs[calleeName]; exists && sig.Mutating {
				allowed := false
				if target, ok := v.Target.(VarExpr); ok {
					allowed = c.mutableObjects[target.Name]
				}
				if target, ok := v.Target.(VarExpr); ok && target.Name == "this" && c.currentMutating {
					allowed = true
				}
				if !allowed {
					displayType := targetType
					if target, ok := v.Target.(VarExpr); ok {
						if typ, exists := c.declTypes[target.Name]; exists {
							if typ.Kind == "borrowed" && typ.Inner != nil {
								typ = *typ.Inner
							}
							displayType = typ.String()
						}
					}
					return "", fmt.Errorf("cannot call mutating method %s on immutable %s; call make_mutable<%s>(object) first", v.Method, targetType, displayType)
				}
			}
		}
		if targetType == "Container" || s_containers.ClassifyContainerType(targetType) != s_containers.ContainerNone {
			if targetType == "Container" {
				containerArgs := make([]any, len(v.Args))
				for i, arg := range v.Args {
					containerArgs[i] = arg
				}
				return s_containers.EmitDynamicContainerMember(v.Target, v.Method, containerArgs, c.emitAny)
			}
			containerArgs := make([]any, len(v.Args))
			for i, arg := range v.Args {
				containerArgs[i] = arg
			}
			return s_containers.EmitContainerMemberCall(s_containers.ContainerMemberCallExpr{Target: v.Target, Member: v.Method, Args: containerArgs}, s_containers.ClassifyContainerType(targetType), c.emitAny)
		}
		callee := sanitizeCallee(targetType + "_" + v.Method)
		args := make([]string, 0, len(v.Args)+1)
		targetCode, err := c.emit(v.Target)
		if err != nil {
			return "", err
		}
		if tv, ok := v.Target.(VarExpr); ok && tv.Name == "this" {
			args = append(args, targetCode)
		} else {
			args = append(args, "&("+targetCode+")")
		}
		sig, hasSig := c.funcSigs[callee]
		for i, arg := range v.Args {
			var code string
			if hasSig && i+1 < len(sig.Params) {
				code, err = c.emitCallArg(arg, sig.Params[i+1].Type)
			} else {
				code, err = c.emit(arg)
			}
			if err != nil {
				return "", err
			}
			args = append(args, code)
		}
		return fmt.Sprintf("%s(%s)", callee, strings.Join(args, ", ")), nil
	case CallExpr:
		if v.Callee == "Container" {
			return "(SugarContainer){0}", nil
		}
		if _, isStruct := c.oopReg.Structs[v.Callee]; isStruct {
			var cArgs []string
			for _, arg := range v.Args {
				code, err := c.emit(arg)
				if err != nil {
					return "", err
				}
				cArgs = append(cArgs, code)
			}
			return fmt.Sprintf("(%s){%s}", v.Callee, strings.Join(cArgs, ", ")), nil
		}
		if _, isClass := c.oopReg.Classes[v.Callee]; isClass {
			var cArgs []string
			for _, arg := range v.Args {
				code, err := c.emit(arg)
				if err != nil {
					return "", err
				}
				cArgs = append(cArgs, code)
			}
			return fmt.Sprintf("(%s){%s}", v.Callee, strings.Join(cArgs, ", ")), nil
		}
		cName := sanitizeCallee(v.Callee)
		sig, hasSig := c.funcSigs[cName]
		if !hasSig {
			sig, hasSig = c.funcSigs[v.Callee]
		}
		var cArgs []string
		for idx, arg := range v.Args {
			var code string
			var err error
			if hasSig && idx < len(sig.Params) {
				code, err = c.emitCallArg(arg, sig.Params[idx].Type)
			} else {
				code, err = c.emit(arg)
			}
			if err != nil {
				return "", err
			}
			cArgs = append(cArgs, code)
		}
		return fmt.Sprintf("%s(%s)", cName, strings.Join(cArgs, ", ")), nil
	case MoveExpr:
		if err := buf.MarkMove(v.Target); err != nil {
			return "", err
		}
		if c.paramRefs[v.Target] {
			return fmt.Sprintf("(*%s)", v.Target), nil
		}
		return v.Target, nil
	case DerefExpr:
		inner, err := c.emit(v.Inner)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(*%s)", inner), nil
	case MemFreeExpr:
		return EmitMemFree(v, c.emit)
	case AllocExpr:
		arg, err := c.emit(v.Arg)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("SUGAR_ALLOC(%s, %s)", v.AllocType.Kind, arg), nil
	case BorrowExpr:
		if v.Mutable {
			if err := buf.AcquireMutBorrow(v.Target); err != nil {
				return "", err
			}
		} else {
			if err := buf.AcquireImmBorrow(v.Target); err != nil {
				return "", err
			}
		}
		if c.paramRefs[v.Target] {
			return v.Target, nil
		}
		slot, _ := buf.Lookup(v.Target)
		if slot != nil && slot.Kind == borrow.SlotOwned {
			return v.Target, nil
		}
		return fmt.Sprintf("&%s", v.Target), nil
	case UnaryMathExpr:
		return EmitUnaryMath(v, c.emit)
	case BinaryMathExpr:
		lt := c.inferType(v.Left)
		rt := c.inferType(v.Right)
		if v.Op == "+" && (s_string.IsStringType(lt) || s_string.IsStringType(rt)) {
			return s_string.EmitStringConcat(v.Left, v.Right, c.emitAny)
		}
		if (v.Op == "==" || v.Op == "!=") && (s_string.IsStringType(lt) || s_string.IsStringType(rt)) {
			return s_string.EmitStringComparison(v.Op, v.Left, v.Right, c.emitAny)
		}
		return EmitBinaryMath(v, c.emit)
	case MathBuiltinExpr:
		return EmitMathBuiltin(v, c.emit)
	case BinaryExpr:
		l, err := c.emit(v.Left)
		if err != nil {
			return "", err
		}
		r, err := c.emit(v.Right)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s %s %s)", l, v.Op, r), nil
	default:
		return "", fmt.Errorf("unsupported expression %T", expr)
	}
}

func inferExprType(expr any, declTypes map[string]TypeRef) string {
	if name, ok := expr.(string); ok {
		if t, exists := declTypes[name]; exists {
			if isBorrowedParam(t) && t.Inner != nil {
				return t.Inner.Kind
			}
			return t.Kind
		}
		return "int"
	}
	switch v := expr.(type) {
	case s_containers.ContainerExpr:
		switch v.Kind {
		case s_containers.ContainerList:
			return "list"
		case s_containers.ContainerArray:
			return "array"
		case s_containers.ContainerTuple:
			return "tuple"
		}
		return "list"
	case s_containers.ContainerIndexExpr:
		if ve, ok := v.Target.(VarExpr); ok {
			if tRef, exists := declTypes[ve.Name]; exists && tRef.Inner != nil {
				return tRef.Inner.Kind
			}
		}
		return "int"
	case s_containers.ContainerMemberCallExpr:
		if v.Member == "len" {
			return "int"
		}
		return inferExprType(v.Target, declTypes)
	case s_oop.MemberAccessExpr:
		return "int"
	case s_string.StringIndexExpr:
		return "char"
	case s_string.StringBuiltinExpr:
		return s_string.StringBuiltinReturnType(v.Func)
	case CallExpr:
		return "Any"
	case IntExpr:
		return "int"
	case FloatExpr:
		return "double"
	case BoolExpr:
		return "bool"
	case CharExpr:
		return "char"
	case StringExpr:
		return "string"
	case VarExpr:
		if t, exists := declTypes[v.Name]; exists {
			if isBorrowedParam(t) && t.Inner != nil {
				return t.Inner.Kind
			}
			return t.Kind
		}
		return "int"
	case MoveExpr:
		if t, exists := declTypes[v.Target]; exists {
			if isBorrowedParam(t) && t.Inner != nil {
				return t.Inner.Kind
			}
			return t.Kind
		}
		return "owned"
	case BorrowExpr:
		return "borrowed"
	case AllocExpr, MemFreeExpr:
		return "owned"
	case DerefExpr:
		switch inner := v.Inner.(type) {
		case VarExpr:
			if t, exists := declTypes[inner.Name]; exists && t.Inner != nil {
				return t.Inner.Kind
			}
		}
		return "int"
	case UnaryMathExpr:
		return inferExprType(v.Expr, declTypes)
	case BinaryMathExpr:
		switch v.Op {
		case "==", "!=", "<", ">", "<=", ">=":
			return "bool"
		}
		lt := inferExprType(v.Left, declTypes)
		rt := inferExprType(v.Right, declTypes)
		if v.Op == "+" && (s_string.IsStringType(lt) || s_string.IsStringType(rt)) {
			return "string"
		}
		if IsAnyType(lt) || IsAnyType(rt) {
			return "Any"
		}
		if lt == "double" || rt == "double" {
			return "double"
		}
		if lt == "float" || rt == "float" {
			return "float"
		}
		if lt == "u64" || rt == "u64" {
			return "u64"
		}
		if lt == "i64" || rt == "i64" {
			return "i64"
		}
		if lt == "u32" || rt == "u32" {
			return "u32"
		}
		return lt
	default:
		return "int"
	}
}

func toStmtNodes(stmts []Stmt) []borrow.StmtNode {
	nodes := make([]borrow.StmtNode, 0, len(stmts))
	for _, s := range stmts {
		switch st := s.(type) {
		case s_oop.DeclOverloadStmt, PassStmt:
		case ForStmt, ForRangeStmt:
			nodes = append(nodes, collectForStmtNodes([]Stmt{s})...)
		case MatchStmt:
			for _, c := range st.Cases {
				nodes = append(nodes, collectMatchStmtNodes(c.Body)...)
			}
			nodes = append(nodes, collectMatchStmtNodes(st.Default)...)
		case output.PutStmt, input.GetStmt, CallStmt, s_mutable.CompoundAssignStmt:
			nodes = append(nodes, st)
		case VarDeclStmt:
			var kind borrow.SlotKind
			switch st.Type.Kind {
			case "owned":
				kind = borrow.SlotOwned
			case "borrowed":
				kind = borrow.SlotBorrowed
			default:
				kind = borrow.SlotInt
			}
			nodes = append(nodes, borrow.DeclInfo{
				Name: st.Name,
				Kind: kind,
				Init: st.Init,
			})
		case ReturnStmt:
			nodes = append(nodes, borrow.ReturnInfo{
				HasExpr: st.HasExpr,
				Expr:    st.Expr,
			})
		case LoopStmt:
			nodes = append(nodes, borrow.LoopInfo{
				Body: toStmtNodes(st.Body),
			})
		case IfStmt:
			nodes = append(nodes, borrow.IfInfo{
				Cond: st.Cond,
				Then: toStmtNodes(st.Then),
				Else: toStmtNodes(st.Else),
			})
		}
	}
	return nodes
}

func registerDeclMutability(stmts []Stmt, bt *s_mutable.BindingTable) {
	for _, s := range stmts {
		switch st := s.(type) {
		case ForStmt, ForRangeStmt:
			registerForMutabilityTyped([]Stmt{s}, func(name string, mut bool) {
				bt.Register(name, mut)
			}, func(inner []Stmt) {
				registerDeclMutability(inner, bt)
			})
		case MatchStmt:
			for _, c := range st.Cases {
				registerDeclMutability(c.Body, bt)
			}
			registerDeclMutability(st.Default, bt)
		case VarDeclStmt:
			isMut := st.Mutable || s_containers.ClassifyContainerType(st.Type.Kind) == s_containers.ContainerTuple || s_containers.ClassifyContainerType(st.Type.Kind) == s_containers.ContainerArray
			bt.Register(st.Name, isMut)
		case LoopStmt:
			registerDeclMutability(st.Body, bt)
		case IfStmt:
			registerDeclMutability(st.Then, bt)
			registerDeclMutability(st.Else, bt)
		}
	}
}

func collectDeclTypes(stmts []Stmt, out map[string]TypeRef) {
	for _, s := range stmts {
		switch st := s.(type) {
		case ForStmt, ForRangeStmt:
			collectForDeclTypes([]Stmt{s}, out, func(inner []Stmt) {
				collectDeclTypes(inner, out)
			})
		case MatchStmt:
			for _, c := range st.Cases {
				collectMatchDeclTypes(c.Body, out)
			}
			collectMatchDeclTypes(st.Default, out)
		case VarDeclStmt:
			typ := st.Type
			if mf, ok := st.Init.(MemFreeExpr); ok {
				if mt, err := MemFreeStorageType(mf); err == nil {
					typ = mt
				}
			}
			out[st.Name] = typ
		case LoopStmt:
			collectDeclTypes(st.Body, out)
		case IfStmt:
			collectDeclTypes(st.Then, out)
			collectDeclTypes(st.Else, out)
		}
	}
}

func emitAnyPutRuntimeHelper() string {
	return `static inline void sugar_put_any(SugarAny v) {
    if (v.tag == SUGAR_ANY_STR) {
        fputs(v.as.s_val ? v.as.s_val : "", stdout);
        fputc('\n', stdout);
    } else if (v.tag == SUGAR_ANY_BOOL) {
        fputs(v.as.i_val ? "true\n" : "false\n", stdout);
    } else if (v.tag == SUGAR_ANY_CHAR) {
        fputc((char)v.as.i_val, stdout);
        fputc('\n', stdout);
    } else if (v.tag == SUGAR_ANY_FLOAT) {
        fprintf(stdout, "%.6g\n", (double)v.as.f_val);
    } else {
        fprintf(stdout, "%lld\n", (long long)sugar_any_to_int(v));
    }
}

`
}

func genericConcreteName(t TypeRef) string {
	parts := []string{sanitizeDeclIdent(t.Kind)}
	for _, a := range t.Args {
		parts = append(parts, sanitizeDeclIdent(a.String()))
	}
	return strings.Join(parts, "_")
}

func collectGenericTypeRefs(stmts []Stmt, out *[]TypeRef) {
	for _, raw := range stmts {
		switch st := raw.(type) {
		case VarDeclStmt:
			*out = append(*out, st.Type)
		case IfStmt:
			collectGenericTypeRefs(st.Then, out)
			collectGenericTypeRefs(st.Else, out)
		case LoopStmt:
			collectGenericTypeRefs(st.Body, out)
		case ForStmt:
			collectGenericTypeRefs(st.Body, out)
		case ForRangeStmt:
			if st.HasExplicitType {
				*out = append(*out, st.VarType)
			}
			collectGenericTypeRefs(st.Body, out)
		}
	}
}

// expandGenericTypes performs compile-time monomorphisation for generic
// structs/classes whose fields use their parameters directly (e.g. T Value).
// It deliberately rejects unsupported nested substitutions rather than
// emitting invalid or incorrectly typed C.
func parseTypeString(typeName string) (TypeRef, error) {
	parser := NewParser(Tokenize(typeName))
	typ, err := parser.parseType()
	if err != nil {
		return TypeRef{}, err
	}
	if parser.cur().Kind != TokEOF && parser.cur().Kind != TokNewline {
		return TypeRef{}, fmt.Errorf("unexpected token %q in type %q", parser.cur().Lex, typeName)
	}
	return typ, nil
}

func validateContainerTypeRefs(t TypeRef) error {
	if t.Kind == "Container" {
		if len(t.Args) != 1 {
			return fmt.Errorf("Container requires exactly one element type, e.g. Container<int>")
		}
		elem := t.Args[0]
		if !elem.IsIntegerType() && elem.Kind != "bool" && elem.Kind != "char" {
			return fmt.Errorf("Container<%s> is not supported yet: the current Container runtime stores integer-like values", elem.String())
		}
	}
	if t.Inner != nil {
		if err := validateContainerTypeRefs(*t.Inner); err != nil {
			return err
		}
	}
	for _, arg := range t.Args {
		if err := validateContainerTypeRefs(arg); err != nil {
			return err
		}
	}
	return nil
}

func substituteTypeRef(t TypeRef, substitutions map[string]TypeRef) TypeRef {
	if replacement, ok := substitutions[t.Kind]; ok && len(t.Args) == 0 && t.Inner == nil {
		return replacement
	}
	if t.Inner != nil {
		inner := substituteTypeRef(*t.Inner, substitutions)
		t.Inner = &inner
	}
	if len(t.Args) > 0 {
		args := make([]TypeRef, len(t.Args))
		for i := range t.Args {
			args[i] = substituteTypeRef(t.Args[i], substitutions)
		}
		t.Args = args
		if len(args) == 1 {
			inner := args[0]
			t.Inner = &inner
		}
	}
	return t
}

func substituteStmtTypes(stmts []Stmt, substitutions map[string]TypeRef) []Stmt {
	out := make([]Stmt, len(stmts))
	for i, raw := range stmts {
		switch st := raw.(type) {
		case VarDeclStmt:
			st.Type = substituteTypeRef(st.Type, substitutions)
			out[i] = st
		case IfStmt:
			st.Then = substituteStmtTypes(st.Then, substitutions)
			st.Else = substituteStmtTypes(st.Else, substitutions)
			out[i] = st
		case LoopStmt:
			st.Body = substituteStmtTypes(st.Body, substitutions)
			out[i] = st
		case ForStmt:
			st.Body = substituteStmtTypes(st.Body, substitutions)
			out[i] = st
		case ForRangeStmt:
			st.VarType = substituteTypeRef(st.VarType, substitutions)
			st.Body = substituteStmtTypes(st.Body, substitutions)
			out[i] = st
		default:
			out[i] = raw
		}
	}
	return out
}

// expandGenericTypes performs compile-time monomorphisation for generic
// structs/classes and their methods. It substitutes generic parameters in
// fields, method signatures, and local variable declarations.
func expandGenericTypes(prog *Program) error {
	structs := map[string]s_oop.StructDecl{}
	classes := map[string]s_oop.ClassDecl{}
	genericOwners := map[string]bool{}
	for _, d := range prog.Structs {
		if len(d.TypeParams) > 0 {
			structs[d.Name] = d
			genericOwners[d.Name] = true
		}
	}
	for _, d := range prog.Classes {
		if len(d.TypeParams) > 0 {
			classes[d.Name] = d
			genericOwners[d.Name] = true
		}
	}

	refs := []TypeRef{}
	for _, fn := range prog.Functions {
		refs = append(refs, fn.RetType)
		for _, p := range fn.Params {
			refs = append(refs, p.Type)
		}
		collectGenericTypeRefs(fn.Body, &refs)
	}
	used := map[string]bool{}
	var generatedStructs []s_oop.StructDecl
	var generatedClasses []s_oop.ClassDecl
	var generatedMethods []Function
	for _, typ := range refs {
		if err := validateContainerTypeRefs(typ); err != nil {
			return err
		}
		tmplS, isS := structs[typ.Kind]
		tmplC, isC := classes[typ.Kind]
		if (!isS && !isC) || len(typ.Args) == 0 {
			continue
		}
		params := tmplS.TypeParams
		fields := tmplS.Fields
		if isC {
			params = tmplC.TypeParams
			fields = tmplC.Fields
		}
		if len(typ.Args) != len(params) {
			return fmt.Errorf("generic type %s expects %d type argument(s), got %d", typ.Kind, len(params), len(typ.Args))
		}
		name := genericConcreteName(typ)
		if used[name] {
			continue
		}
		used[name] = true
		subst := map[string]TypeRef{typ.Kind: {Kind: name}}
		for i, parameter := range params {
			subst[parameter] = typ.Args[i]
		}
		concreteFields := make([]s_oop.FieldDecl, len(fields))
		for i, f := range fields {
			fieldType, parseErr := parseTypeString(f.Type)
			if parseErr == nil {
				fieldType = substituteTypeRef(fieldType, subst)
				if validateErr := validateContainerTypeRefs(fieldType); validateErr != nil {
					return validateErr
				}
				f.Type = fieldType.String()
			} else if replacement, ok := subst[f.Type]; ok {
				f.Type = replacement.String()
			}
			concreteFields[i] = f
		}
		if isS {
			generatedStructs = append(generatedStructs, s_oop.StructDecl{Name: name, Fields: concreteFields})
		}
		if isC {
			generatedClasses = append(generatedClasses, s_oop.ClassDecl{Name: name, Fields: concreteFields})
		}

		for _, method := range prog.Functions {
			prefix := typ.Kind + "_"
			if !strings.HasPrefix(method.Name, prefix) {
				continue
			}
			clone := method
			clone.Name = name + strings.TrimPrefix(method.Name, typ.Kind)
			clone.RetType = substituteTypeRef(method.RetType, subst)
			clone.Params = append([]Param(nil), method.Params...)
			for i := range clone.Params {
				clone.Params[i].Type = substituteTypeRef(clone.Params[i].Type, subst)
			}
			clone.Body = substituteStmtTypes(method.Body, subst)
			generatedMethods = append(generatedMethods, clone)
		}
	}
	ordinaryS := make([]s_oop.StructDecl, 0, len(prog.Structs)+len(generatedStructs))
	for _, d := range prog.Structs {
		if len(d.TypeParams) == 0 {
			ordinaryS = append(ordinaryS, d)
		}
	}
	ordinaryS = append(ordinaryS, generatedStructs...)
	prog.Structs = ordinaryS
	ordinaryC := make([]s_oop.ClassDecl, 0, len(prog.Classes)+len(generatedClasses))
	for _, d := range prog.Classes {
		if len(d.TypeParams) == 0 {
			ordinaryC = append(ordinaryC, d)
		}
	}
	ordinaryC = append(ordinaryC, generatedClasses...)
	prog.Classes = ordinaryC

	functions := make([]Function, 0, len(prog.Functions)+len(generatedMethods))
	for _, fn := range prog.Functions {
		isTemplateMethod := false
		for owner := range genericOwners {
			if strings.HasPrefix(fn.Name, owner+"_") {
				isTemplateMethod = true
				break
			}
		}
		if !isTemplateMethod {
			functions = append(functions, fn)
		}
	}
	functions = append(functions, generatedMethods...)
	prog.Functions = functions
	return nil
}

func methodOwnerForFunction(functionName string, registry *s_oop.Registry) string {
	if registry == nil {
		return ""
	}
	owner := ""
	for name := range registry.Classes {
		if strings.HasPrefix(functionName, name+"_") && len(name) > len(owner) {
			owner = name
		}
	}
	for name := range registry.Structs {
		if strings.HasPrefix(functionName, name+"_") && len(name) > len(owner) {
			owner = name
		}
	}
	return owner
}

func collectMutableObjects(stmts []Stmt, out map[string]bool) {
	for _, raw := range stmts {
		switch st := raw.(type) {
		case VarDeclStmt:
			if st.Mutable {
				out[st.Name] = true
			}
		case IfStmt:
			collectMutableObjects(st.Then, out)
			collectMutableObjects(st.Else, out)
		case LoopStmt:
			collectMutableObjects(st.Body, out)
		case ForStmt:
			collectMutableObjects(st.Body, out)
		case ForRangeStmt:
			collectMutableObjects(st.Body, out)
		}
	}
}

func CheckAndEmitC99(prog Program) (string, error) {
	if err := expandGenericTypes(&prog); err != nil {
		return "", err
	}
	userTypes := make(map[string]bool, len(prog.Structs)+len(prog.Classes)+len(prog.Enums))
	for _, st := range prog.Structs {
		userTypes[st.Name] = true
	}
	for _, cl := range prog.Classes {
		userTypes[cl.Name] = true
	}
	for _, en := range prog.Enums {
		userTypes[en.Name] = true
	}
	var out strings.Builder
	out.Grow(4096)
	out.WriteString("#include <limits.h>\n#include <stdio.h>\n#include <stdlib.h>\n#include <string.h>\n\n")
	out.WriteString(EmitAnyRuntimeHelpers())
	out.WriteString(emitAnyPutRuntimeHelper())
	out.WriteString(EmitTypeRuntimeHelpers())
	out.WriteString(EmitMemFreeRuntimeHelpers())
	out.WriteString(EmitMathRuntimeHelpers())
	out.WriteString(s_string.EmitStringRuntimeHelpers())
	out.WriteString(s_containers.EmitContainerRuntimeHelpers())
	out.WriteString(s_containers.EmitDynamicContainerRuntime())
	out.WriteString("static inline long long sugar_tuple_len(SugarTuple t) {\n    return (long long)t.count;\n}\n\n")
	out.WriteString(s_oop.EmitOOPRuntimeHelpers())

	oopReg := s_oop.NewRegistry()
	importedTypes := make(map[string]bool, len(prog.Imports)*2)
	for _, imp := range prog.Imports {
		if len(imp.Path) > 0 {
			joined := strings.Join(imp.Path, ".")
			out.WriteString(fmt.Sprintf("/* import %s */\n", joined))
			// A symbol import must not be treated as an imported type. Doing so
			// makes function calls parse as C-style compound-literal constructors
			// and creates typedef/function-name collisions after C symbol mangling.
			if !imp.Symbol {
				leaf := imp.Path[len(imp.Path)-1]
				importedTypes[leaf] = true
				importedTypes[strings.Join(imp.Path, "_")] = true
			}
		}
	}
	for _, en := range prog.Enums {
		oopReg.Enums[en.Name] = en
		out.WriteString(s_oop.EmitEnumC99(en))
	}
	mapType := func(tName string) string {
		typ, parseErr := parseTypeString(tName)
		if parseErr != nil {
			return "long long"
		}
		cT, err := sugarTypeToC99(typ, userTypes)
		if err != nil {
			return "long long"
		}
		return cT
	}
	for _, st := range prog.Structs {
		oopReg.Structs[st.Name] = st
		out.WriteString(s_oop.EmitStructOrClassC99(st.Name, st.Fields, mapType))
	}
	for _, cl := range prog.Classes {
		oopReg.Classes[cl.Name] = cl
		out.WriteString(s_oop.EmitStructOrClassC99(cl.Name, cl.Fields, mapType))
	}
	for impName := range importedTypes {
		_, inEnum := oopReg.Enums[impName]
		_, inStruct := oopReg.Structs[impName]
		_, inClass := oopReg.Classes[impName]
		if !inEnum && !inStruct && !inClass {
			oopReg.Structs[impName] = s_oop.StructDecl{Name: impName}
			out.WriteString(fmt.Sprintf("typedef struct %s { long long _dummy; } %s;\n", impName, impName))
		}
	}

	funcSigs := make(map[string]funcSigInfo, len(prog.Functions))
	for _, fn := range prog.Functions {
		funcSigs[fn.Name] = funcSigInfo{RetType: fn.RetType, Params: fn.Params, Mutating: fn.Mutating, Private: fn.Private}
	}
	for _, fn := range prog.Functions {
		retC, err := sugarTypeToC99(fn.RetType, userTypes)
		if err != nil {
			return "", err
		}
		params := make([]string, 0, len(fn.Params))
		for _, prm := range fn.Params {
			pC, err := sugarTypeToC99(prm.Type, userTypes)
			if err != nil {
				return "", err
			}
			params = append(params, fmt.Sprintf("%s %s", pC, prm.Name))
		}
		if len(params) == 0 {
			params = append(params, "void")
		}
		out.WriteString(fmt.Sprintf("%s %s(%s);\n", retC, fn.Name, strings.Join(params, ", ")))
	}
	out.WriteString("\n")

	for _, fn := range prog.Functions {
		retC, err := sugarTypeToC99(fn.RetType, userTypes)
		if err != nil {
			return "", err
		}
		paramList := make([]string, 0, len(fn.Params))
		paramRefs := make(map[string]bool, len(fn.Params))
		for _, prm := range fn.Params {
			pC, err := sugarTypeToC99(prm.Type, userTypes)
			if err != nil {
				return "", err
			}
			paramList = append(paramList, fmt.Sprintf("%s %s", pC, prm.Name))
			if isBorrowedParam(prm.Type) {
				paramRefs[prm.Name] = true
			}
		}
		if len(paramList) == 0 {
			paramList = append(paramList, "void")
		}
		out.WriteString(fmt.Sprintf("%s %s(%s) {\n", retC, fn.Name, strings.Join(paramList, ", ")))
		if fn.Name == "main" {
			out.WriteString("    static char __sugar_stdout_buf[65536];\n")
			out.WriteString("    setvbuf(stdout, __sugar_stdout_buf, _IOFBF, sizeof(__sugar_stdout_buf));\n")
		}

		buf := borrow.NewBuffer(len(fn.Body) + len(fn.Params) + 16)
		bindings := s_mutable.NewBindingTable(len(fn.Body) + len(fn.Params) + 16)
		declTypes := make(map[string]TypeRef, len(fn.Body)+len(fn.Params)+16)
		for _, prm := range fn.Params {
			var kind borrow.SlotKind
			switch prm.Type.Kind {
			case "owned":
				kind = borrow.SlotOwned
			case "borrowed":
				kind = borrow.SlotBorrowed
			default:
				kind = borrow.SlotInt
			}
			_ = buf.Declare(prm.Name, kind)
			bindings.Register(prm.Name, isBorrowedParam(prm.Type))
			declTypes[prm.Name] = prm.Type
		}
		registerDeclMutability(fn.Body, bindings)
		collectDeclTypes(fn.Body, declTypes)
		mutableObjects := make(map[string]bool)
		collectMutableObjects(fn.Body, mutableObjects)
		emitter := &coreExprEmitter{
			buf:             buf,
			declTypes:       declTypes,
			paramRefs:       paramRefs,
			funcSigs:        funcSigs,
			oopReg:          oopReg,
			mutableObjects:  mutableObjects,
			currentMutating: fn.Mutating,
			currentType:     methodOwnerForFunction(fn.Name, oopReg),
		}

		var emitStmtList func(stmts []Stmt, ind string) (string, error)
		emitStmtList = func(stmts []Stmt, ind string) (string, error) {
			var sb strings.Builder
			sb.Grow(len(stmts)*64 + 64)
			for _, st := range stmts {
				switch s := st.(type) {
				case s_oop.DeclOverloadStmt:
					sb.WriteString(fmt.Sprintf("%s/* decl %s [%s] */\n", ind, s.Name, s.Kind))
					for _, bItem := range s.Body {
						if rawLine, ok := bItem.(string); ok && rawLine != "" {
							for _, ln := range strings.Split(rawLine, "\n") {
								trimmedLn := strings.TrimSpace(ln)
								if trimmedLn == "" {
									continue
								}
								if strings.HasPrefix(trimmedLn, "puts(\"") && strings.HasSuffix(trimmedLn, "\")") && len(trimmedLn) >= 8 {
									msg := trimmedLn[6 : len(trimmedLn)-2]
									sb.WriteString(fmt.Sprintf("%sfputs(%q, stdout); fputc('\\n', stdout);\n", ind, msg))
								} else {
									sb.WriteString(fmt.Sprintf("%s/* %s */\n", ind, trimmedLn))
								}
							}
						}
					}
				case ForStmt:
					if decl, ok := s.Init.(VarDeclStmt); ok {
						var kind borrow.SlotKind
						switch decl.Type.Kind {
						case "owned":
							kind = borrow.SlotOwned
						case "borrowed":
							kind = borrow.SlotBorrowed
						default:
							kind = borrow.SlotInt
						}
						_ = buf.Declare(decl.Name, kind)
					}
					fCode, err := EmitForStmt(s, ind, emitter.emitAny, emitStmtList)
					if err != nil {
						return "", err
					}
					sb.WriteString(fCode)
				case ForRangeStmt:
					_ = buf.Declare(s.VarName, borrow.SlotInt)
					frCode, err := EmitForRangeStmt(s, ind, declTypes, funcSigs, emitter.emitAny, emitStmtList)
					if err != nil {
						return "", err
					}
					sb.WriteString(frCode)
				case LoopStmt:
					sb.WriteString(fmt.Sprintf("%swhile (1) {\n", ind))
					lBody, err := emitStmtList(s.Body, ind+"    ")
					if err != nil {
						return "", err
					}
					sb.WriteString(lBody)
					sb.WriteString(fmt.Sprintf("%s}\n", ind))
				case PassStmt:
					sb.WriteString(fmt.Sprintf("%s/* pass */\n", ind))
				case MatchStmt:
					mCode, err := EmitMatchStmt(s, ind, declTypes, emitter.emitAny, emitStmtList)
					if err != nil {
						return "", err
					}
					sb.WriteString(mCode)
				case CallStmt:
					if grant, ok := s.Expr.(MakeMutableExpr); ok {
						if _, err := emitter.emitAny(grant); err != nil {
							return "", err
						}
						if target, ok := grant.Target.(VarExpr); ok {
							emitter.mutableObjects[target.Name] = true
						}
						continue // compile-time-only capability grant; emits no C statement
					}
					var cExpr string
					var err error
					if s.Expr != nil {
						cExpr, err = emitter.emitAny(s.Expr)
					} else {
						cExpr, err = emitter.emit(s.Call)
					}
					if err != nil {
						return "", err
					}
					sb.WriteString(fmt.Sprintf("%s%s;\n", ind, cExpr))
				case output.PutStmt:
					if s.Expr != nil {
						kind := emitter.inferType(s.Expr)
						if IsAnyType(kind) {
							cCode, err := emitter.emit(s.Expr)
							if err != nil {
								return "", err
							}
							sb.WriteString(fmt.Sprintf("%ssugar_put_any(%s);\n", ind, cCode))
							continue
						}
					}
					code, err := output.EmitPut(s, ind, func(target any) (output.FormattedArg, error) {
						cCode, err := emitter.emitAny(target)
						if err != nil {
							return output.FormattedArg{}, err
						}
						kind := emitter.inferType(target)
						return output.FormatForSugarType(kind, cCode), nil
					})
					if err != nil {
						return "", err
					}
					sb.WriteString(code)
				case input.GetStmt:
					if err := buf.CheckRead(s.Target); err != nil {
						return "", err
					}
					if err := bindings.CheckMutate(s.Target); err != nil {
						return "", err
					}
					typ, ok := declTypes[s.Target]
					if !ok {
						typ = TypeRef{Kind: "int"}
					}
					isPtr := paramRefs[s.Target]
					effectiveKind := typ.Kind
					if (typ.Kind == "owned" || typ.Kind == "borrowed") && typ.Inner != nil {
						isPtr = true
						effectiveKind = typ.Inner.Kind
					}
					code, err := input.EmitGet(s, effectiveKind, isPtr, ind)
					if err != nil {
						return "", err
					}
					sb.WriteString(code)
				case s_mutable.CompoundAssignStmt:
					rawTarget := strings.TrimPrefix(s.Target, "*")
					if err := buf.CheckRead(rawTarget); err != nil {
						return "", err
					}
					if err := bindings.CheckMutate(rawTarget); err != nil {
						return "", err
					}
					slot, _ := buf.Lookup(rawTarget)
					isPtr := paramRefs[rawTarget] || (slot != nil && (slot.Kind == borrow.SlotOwned || slot.Kind == borrow.SlotBorrowed))
					code, err := bindings.EmitCompoundAssign(s, isPtr, ind, emitter.emitAny)
					if err != nil {
						return "", err
					}
					if paramRefs[rawTarget] && !strings.Contains(code, "*"+rawTarget) {
						code = strings.Replace(code, rawTarget, "*"+rawTarget, 1)
					}
					sb.WriteString(code)
				case MemberAssignStmt:
					targetName := ""
					if v, ok := s.Target.(VarExpr); ok {
						targetName = v.Name
					}
					targetType := emitter.inferType(s.Target)
					var memberFound, memberMutable bool
					memberPrivate := false
					if st, ok := oopReg.Structs[targetType]; ok {
						for _, f := range st.Fields {
							if f.Name == s.Member {
								memberFound, memberMutable, memberPrivate = true, f.Mutable, f.Private
							}
						}
					}
					if cl, ok := oopReg.Classes[targetType]; ok {
						for _, f := range cl.Fields {
							if f.Name == s.Member {
								memberFound, memberMutable, memberPrivate = true, f.Mutable, f.Private
							}
						}
					}
					if memberPrivate && targetName != "this" {
						return "", fmt.Errorf("member %s.%s is private", targetType, s.Member)
					}
					if memberPrivate && targetName == "this" && emitter.currentType != targetType {
						return "", fmt.Errorf("member %s.%s is private", targetType, s.Member)
					}
					if !memberFound {
						return "", fmt.Errorf("unknown member %q on %s", s.Member, targetType)
					}
					if !memberMutable && !(targetName == "this" && fn.Mutating) && !emitter.mutableObjects[targetName] {
						return "", fmt.Errorf("cannot assign to immutable member %s.%s; use make_mutable<%s>(object) or declare the member mutable", targetType, s.Member, targetType)
					}
					targetCode, err := emitter.emit(s.Target)
					if err != nil {
						return "", err
					}
					valueCode, err := emitter.emit(s.Value)
					if err != nil {
						return "", err
					}
					sep := "."
					if paramRefs[targetName] {
						sep = "->"
						targetCode = targetName
					}
					sb.WriteString(fmt.Sprintf("%s%s%s%s = %s;\n", ind, targetCode, sep, s.Member, valueCode))
				case VarDeclStmt:
					var kind borrow.SlotKind
					switch s.Type.Kind {
					case "owned":
						kind = borrow.SlotOwned
					case "borrowed":
						kind = borrow.SlotBorrowed
					default:
						kind = borrow.SlotInt
					}
					_ = buf.Declare(s.Name, kind)
					typ, ok := declTypes[s.Name]
					if !ok {
						typ = s.Type
					}
					if mf, isMemFree := s.Init.(MemFreeExpr); isMemFree {
						var e error
						typ, e = MemFreeStorageType(mf)
						if e != nil {
							return "", e
						}
					}
					cType, err := sugarTypeToC99(typ, userTypes)
					if err != nil {
						return "", err
					}
					initCode, err := emitter.emit(s.Init)
					if err != nil {
						return "", err
					}
					initKind := emitter.inferType(s.Init)
					if IsAnyType(typ.Kind) {
						if !IsAnyType(initKind) {
							initCode = BoxExprForAny(initKind, initCode)
						}
					} else if IsAnyType(initKind) {
						targetKind := typ.Kind
						if typ.Inner != nil {
							targetKind = typ.Inner.Kind
						}
						initCode = UnboxExprFromAny(targetKind, initCode)
					}

					isMut, _ := bindings.IsMutable(s.Name)
					isTupleOrArr := s_containers.ClassifyContainerType(typ.Kind) == s_containers.ContainerTuple || s_containers.ClassifyContainerType(typ.Kind) == s_containers.ContainerArray
					if !isMut && !isTupleOrArr && !typ.IsPointerLike() && !IsAnyType(typ.Kind) && !s_string.IsStringType(typ.Kind) {
						sb.WriteString(fmt.Sprintf("%sconst %s %s = %s;\n", ind, cType, s.Name, initCode))
					} else {
						sb.WriteString(fmt.Sprintf("%s%s %s = %s;\n", ind, cType, s.Name, initCode))
					}
				case ReturnStmt:
					if fn.RetType.Kind == "void" {
						if fn.Name == "main" {
							sb.WriteString(fmt.Sprintf("%sfflush(stdout);\n", ind))
						}
						sb.WriteString(fmt.Sprintf("%sreturn;\n", ind))
						continue
					}
					if IsAnyType(fn.RetType.Kind) && s.HasExpr {
						valCode, err := emitter.emit(s.Expr)
						if err != nil {
							return "", err
						}
						boxed := BoxExprForAny(emitter.inferType(s.Expr), valCode)
						if fn.Name == "main" {
							sb.WriteString(fmt.Sprintf("%sfflush(stdout);\n", ind))
						}
						sb.WriteString(fmt.Sprintf("%sreturn %s;\n", ind, boxed))
						continue
					}
					rCode, err := EmitReturn(s, fn.Name, retC, false, ind, func(e Expr) (string, error) { return emitter.emit(e) }, func(string) string { return "" })
					if err != nil {
						return "", err
					}
					if fn.Name == "main" {
						sb.WriteString(fmt.Sprintf("%sfflush(stdout);\n", ind))
					}
					sb.WriteString(rCode)
				case IfStmt:
					condCode, err := emitter.emit(s.Cond)
					if err != nil {
						return "", err
					}
					sb.WriteString(fmt.Sprintf("%sif (%s) {\n", ind, condCode))
					thenCode, err := emitStmtList(s.Then, ind+"    ")
					if err != nil {
						return "", err
					}
					sb.WriteString(thenCode)
					sb.WriteString(fmt.Sprintf("%s}", ind))
					if len(s.Else) > 0 {
						if len(s.Else) == 1 {
							if nestedIf, ok := s.Else[0].(IfStmt); ok {
								nestedCode, err := emitStmtList([]Stmt{nestedIf}, ind)
								if err != nil {
									return "", err
								}
								sb.WriteString(" else " + strings.TrimPrefix(nestedCode, ind))
								continue
							}
						}
						sb.WriteString(" else {\n")
						elseCode, err := emitStmtList(s.Else, ind+"    ")
						if err != nil {
							return "", err
						}
						sb.WriteString(elseCode)
						sb.WriteString(fmt.Sprintf("%s}", ind))
					}
					sb.WriteString("\n")
				}
			}
			return sb.String(), nil
		}

		bodyCode, err := emitStmtList(fn.Body, "    ")
		if err != nil {
			return "", err
		}

		out.WriteString(bodyCode)
		out.WriteString(borrow.EmitCleanup(buf, "    "))
		if fn.Name == "main" {
			out.WriteString("    fflush(stdout);\n")
			if fn.RetType.Kind != "void" {
				out.WriteString("    return 0;\n")
			}
		}
		out.WriteString("}\n")
	}

	return out.String(), nil
}
