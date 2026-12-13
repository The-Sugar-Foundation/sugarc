package core

import (
	"fmt"
	"strings"

	"sugar/core/borrow"
	s_string "sugar/core/string"
)

type PassStmt struct{}

type MatchCase struct {
	Expr Expr
	Body []Stmt
}

type MatchStmt struct {
	Target  Expr
	Cases   []MatchCase
	Default []Stmt
}

func (p *Parser) parsePassStmt() PassStmt {
	p.pos++
	return PassStmt{}
}

func (p *Parser) parseMatchStmt() (MatchStmt, error) {
	p.pos++
	if _, err := p.eat(TokLParen); err != nil {
		return MatchStmt{}, err
	}
	target, err := p.parseExpr()
	if err != nil {
		return MatchStmt{}, err
	}
	if _, err := p.eat(TokRParen); err != nil {
		return MatchStmt{}, err
	}
	if _, err := p.eat(TokColon); err != nil {
		return MatchStmt{}, err
	}

	p.skipNewlines()
	if _, err := p.eat(TokIndent); err != nil {
		return MatchStmt{}, err
	}

	var stmt MatchStmt
	stmt.Target = target

	for {
		p.skipNewlines()
		t := p.cur()
		if t.Kind == TokDedent || t.Kind == TokEOF {
			if t.Kind == TokDedent {
				p.pos++
			}
			break
		}

		if t.Kind == TokIdent && t.Lex == "case" {
			p.pos++
			caseExpr, err := p.parseExpr()
			if err != nil {
				return MatchStmt{}, err
			}
			if _, err := p.eat(TokColon); err != nil {
				return MatchStmt{}, err
			}
			var body []Stmt
			if p.cur().Kind == TokNewline {
				body, err = p.parseBlock()
				if err != nil {
					return MatchStmt{}, err
				}
			} else {
				s, err := p.parseStmt()
				if err != nil {
					return MatchStmt{}, err
				}
				body = []Stmt{s}
			}
			stmt.Cases = append(stmt.Cases, MatchCase{Expr: caseExpr, Body: body})
			continue
		}

		if t.Kind == TokIdent && t.Lex == "default" {
			p.pos++
			if _, err := p.eat(TokColon); err != nil {
				return MatchStmt{}, err
			}
			var body []Stmt
			var err error
			if p.cur().Kind == TokNewline {
				body, err = p.parseBlock()
				if err != nil {
					return MatchStmt{}, err
				}
			} else {
				s, err := p.parseStmt()
				if err != nil {
					return MatchStmt{}, err
				}
				body = []Stmt{s}
			}
			stmt.Default = body
			continue
		}

		return MatchStmt{}, fmt.Errorf("line %d: expected 'case' or 'default' in match block, got %q", t.Line, t.Lex)
	}

	return stmt, nil
}

func collectMatchStmtNodes(stmts []Stmt) []borrow.StmtNode {
	var nodes []borrow.StmtNode
	for _, s := range stmts {
		switch st := s.(type) {
		case PassStmt:
		case MatchStmt:
			for _, c := range st.Cases {
				nodes = append(nodes, collectMatchStmtNodes(c.Body)...)
			}
			nodes = append(nodes, collectMatchStmtNodes(st.Default)...)
		case LoopStmt:
			nodes = append(nodes, borrow.LoopInfo{Body: collectMatchStmtNodes(st.Body)})
		case IfStmt:
			nodes = append(nodes, borrow.IfInfo{
				Cond: st.Cond,
				Then: collectMatchStmtNodes(st.Then),
				Else: collectMatchStmtNodes(st.Else),
			})
		default:
			nodes = append(nodes, toStmtNodes([]Stmt{s})...)
		}
	}
	return nodes
}

func registerMatchMutability(stmts []Stmt, bt interface{ Register(string, bool) }) {
	for _, s := range stmts {
		switch st := s.(type) {
		case MatchStmt:
			for _, c := range st.Cases {
				registerMatchMutability(c.Body, bt)
			}
			registerMatchMutability(st.Default, bt)
		case LoopStmt:
			registerMatchMutability(st.Body, bt)
		case IfStmt:
			registerMatchMutability(st.Then, bt)
			registerMatchMutability(st.Else, bt)
		}
	}
}

func collectMatchDeclTypes(stmts []Stmt, out map[string]TypeRef) {
	for _, s := range stmts {
		switch st := s.(type) {
		case MatchStmt:
			for _, c := range st.Cases {
				collectMatchDeclTypes(c.Body, out)
			}
			collectMatchDeclTypes(st.Default, out)
		case LoopStmt:
			collectMatchDeclTypes(st.Body, out)
		case IfStmt:
			collectMatchDeclTypes(st.Then, out)
			collectMatchDeclTypes(st.Else, out)
		}
	}
}

func EmitMatchStmt(
	st MatchStmt,
	ind string,
	declTypes map[string]TypeRef,
	emitExpr func(any) (string, error),
	emitBlock func(stmts []Stmt, innerInd string) (string, error),
) (string, error) {
	targetCode, err := emitExpr(st.Target)
	if err != nil {
		return "", err
	}
	targetKind := inferExprType(st.Target, declTypes)
	innerInd := ind + "    "
	var b strings.Builder
	b.Grow(320)

	if s_string.IsStringType(targetKind) {
		tmpVar := "__sugar_match_str"
		b.WriteString(fmt.Sprintf("%sconst char* %s = (%s ? %s : \"\");\n", ind, tmpVar, targetCode, targetCode))
		for i, c := range st.Cases {
			caseCode, err := emitExpr(c.Expr)
			if err != nil {
				return "", err
			}
			kw := "if"
			if i > 0 {
				kw = "else if"
			}
			b.WriteString(fmt.Sprintf("%s%s (strcmp(%s, %s) == 0) {\n", ind, kw, tmpVar, caseCode))
			bodyStr, err := emitBlock(c.Body, innerInd)
			if err != nil {
				return "", err
			}
			b.WriteString(bodyStr)
			b.WriteString(fmt.Sprintf("%s}\n", ind))
		}
		if len(st.Default) > 0 {
			if len(st.Cases) > 0 {
				b.WriteString(fmt.Sprintf("%selse {\n", ind))
			} else {
				b.WriteString(fmt.Sprintf("%s{\n", ind))
			}
			defStr, err := emitBlock(st.Default, innerInd)
			if err != nil {
				return "", err
			}
			b.WriteString(defStr)
			b.WriteString(fmt.Sprintf("%s}\n", ind))
		}
		return b.String(), nil
	}

	tmpVar := "__sugar_match_val"
	b.WriteString(fmt.Sprintf("%slong long %s = (long long)(%s);\n", ind, tmpVar, targetCode))
	b.WriteString(fmt.Sprintf("%sswitch (%s) {\n", ind, tmpVar))
	for _, c := range st.Cases {
		caseCode, err := emitExpr(c.Expr)
		if err != nil {
			return "", err
		}
		b.WriteString(fmt.Sprintf("%s    case (long long)(%s): {\n", ind, caseCode))
		bodyStr, err := emitBlock(c.Body, ind+"        ")
		if err != nil {
			return "", err
		}
		b.WriteString(bodyStr)
		b.WriteString(fmt.Sprintf("%s        break;\n", ind))
		b.WriteString(fmt.Sprintf("%s    }\n", ind))
	}
	if len(st.Default) > 0 {
		b.WriteString(fmt.Sprintf("%s    default: {\n", ind))
		defStr, err := emitBlock(st.Default, ind+"        ")
		if err != nil {
			return "", err
		}
		b.WriteString(defStr)
		b.WriteString(fmt.Sprintf("%s        break;\n", ind))
		b.WriteString(fmt.Sprintf("%s    }\n", ind))
	}
	b.WriteString(fmt.Sprintf("%s}\n", ind))
	return b.String(), nil
}
