package core

import (
	"fmt"
	"strings"

	"sugar/core/borrow"
	s_containers "sugar/core/containers"
	s_string "sugar/core/string"
)

type RangeExpr struct {
	Start Expr
	End   Expr
}

type ForStmt struct {
	Init Stmt
	Cond Expr
	Step Stmt
	Body []Stmt
}

type ForRangeStmt struct {
	HasExplicitType bool
	VarType         TypeRef
	VarName         string
	Iterable        Expr
	Body            []Stmt
}

type ExprAssignOrStepStmt struct {
	Target string
	Op     string
	Expr   Expr
}

type ExprStepStmt struct {
	Expr Expr
}

func (p *Parser) parseForHeaderClause() (Stmt, error) {
	t := p.cur()
	if t.Kind == TokIdent && (t.Lex == "mutable" || (p.peek(1).Kind == TokIdent && p.peek(2).Kind == TokAssign) || (IsWrapperType(t.Lex) && p.peek(1).Kind == TokLAngle)) {
		isMut := false
		if t.Lex == "mutable" {
			isMut = true
			p.pos++
		}
		typ, err := p.parseType()
		if err == nil && p.cur().Kind == TokIdent && p.peek(1).Kind == TokAssign {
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
			return VarDeclStmt{Mutable: isMut, Type: typ, Name: nameTok.Lex, Init: initExpr}, nil
		}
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
		return ExprAssignOrStepStmt{Target: target, Op: opTok.Lex, Expr: rhs}, nil
	}

	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if callExpr, ok := expr.(CallExpr); ok {
		return CallStmt{Call: callExpr}, nil
	}
	return ExprStepStmt{Expr: expr}, nil
}

func (p *Parser) parseForIterableExpr() (Expr, error) {
	left, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.cur().Kind == TokDotDot {
		p.pos++
		right, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return RangeExpr{Start: left, End: right}, nil
	}
	return left, nil
}

func (p *Parser) parseForStmt() (Stmt, error) {
	p.pos++

	if p.cur().Kind == TokIdent && p.peek(1).Kind == TokIdent && p.peek(1).Lex == "in" {
		varTok, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		p.pos++
		iterExpr, err := p.parseForIterableExpr()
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
		return ForRangeStmt{
			HasExplicitType: false,
			VarName:         varTok.Lex,
			Iterable:        iterExpr,
			Body:            body,
		}, nil
	}

	if p.cur().Kind == TokIdent && p.peek(1).Kind == TokIdent && p.peek(2).Kind == TokIdent && p.peek(2).Lex == "in" {
		typ, err := p.parseType()
		if err != nil {
			return nil, err
		}
		varTok, err := p.eat(TokIdent)
		if err != nil {
			return nil, err
		}
		p.pos++
		iterExpr, err := p.parseForIterableExpr()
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
		return ForRangeStmt{
			HasExplicitType: true,
			VarType:         typ,
			VarName:         varTok.Lex,
			Iterable:        iterExpr,
			Body:            body,
		}, nil
	}

	initStmt, err := p.parseForHeaderClause()
	if err != nil {
		return nil, err
	}
	if _, err := p.eat(TokSemi); err != nil {
		return nil, err
	}
	condExpr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.eat(TokSemi); err != nil {
		return nil, err
	}
	stepStmt, err := p.parseForHeaderClause()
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
	return ForStmt{
		Init: initStmt,
		Cond: condExpr,
		Step: stepStmt,
		Body: body,
	}, nil
}

func forHeaderStmtToC99(st Stmt, emitExpr func(any) (string, error)) (string, error) {
	switch s := st.(type) {
	case nil:
		return "", nil
	case VarDeclStmt:
		cType, err := sugarTypeToC99(s.Type)
		if err != nil {
			return "", err
		}
		initCode, err := emitExpr(s.Init)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s %s = %s", cType, s.Name, initCode), nil
	case ExprAssignOrStepStmt:
		rhsCode, err := emitExpr(s.Expr)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s %s %s", s.Target, s.Op, rhsCode), nil
	case CallStmt:
		cExpr, err := emitExpr(s.Call)
		if err != nil {
			return "", err
		}
		return cExpr, nil
	case ExprStepStmt:
		cExpr, err := emitExpr(s.Expr)
		if err != nil {
			return "", err
		}
		return cExpr, nil
	default:
		return "", fmt.Errorf("unsupported statement %T in for loop header", st)
	}
}

func collectForStmtNodes(stmts []Stmt) []borrow.StmtNode {
	var nodes []borrow.StmtNode
	for _, s := range stmts {
		switch st := s.(type) {
		case ForStmt:
			nodes = append(nodes, borrow.LoopInfo{Body: toStmtNodes(st.Body)})
		case ForRangeStmt:
			nodes = append(nodes, borrow.LoopInfo{Body: toStmtNodes(st.Body)})
		}
	}
	return nodes
}

func registerForMutabilityTyped(stmts []Stmt, reg func(string, bool), rec func([]Stmt)) {
	for _, s := range stmts {
		switch st := s.(type) {
		case ForStmt:
			if decl, ok := st.Init.(VarDeclStmt); ok {
				reg(decl.Name, true)
			}
			rec(st.Body)
		case ForRangeStmt:
			reg(st.VarName, false)
			rec(st.Body)
		}
	}
}

func collectForDeclTypes(stmts []Stmt, out map[string]TypeRef, rec func([]Stmt)) {
	for _, s := range stmts {
		switch st := s.(type) {
		case ForStmt:
			if decl, ok := st.Init.(VarDeclStmt); ok {
				out[decl.Name] = decl.Type
			}
			rec(st.Body)
		case ForRangeStmt:
			if st.HasExplicitType {
				out[st.VarName] = st.VarType
			} else if rng, ok := st.Iterable.(RangeExpr); ok {
				startKind := inferExprType(rng.Start, out)
				out[st.VarName] = TypeRef{Kind: startKind}
			} else if cExpr, ok := st.Iterable.(s_containers.ContainerExpr); ok && cExpr.ElemType != "" {
				out[st.VarName] = TypeRef{Kind: cExpr.ElemType}
			} else if iterVar, ok := st.Iterable.(VarExpr); ok && out[iterVar.Name].Kind != "" && len(out[iterVar.Name].Args) > 0 {
				out[st.VarName] = out[iterVar.Name].Args[0]
			} else if s_string.IsStringType(inferExprType(st.Iterable, out)) {
				out[st.VarName] = TypeRef{Kind: "char"}
			} else {
				out[st.VarName] = TypeRef{Kind: "int"}
			}
			rec(st.Body)
		}
	}
}

func EmitForStmt(
	st ForStmt,
	ind string,
	emitExpr func(any) (string, error),
	emitBlock func(stmts []Stmt, innerInd string) (string, error),
) (string, error) {
	initCode, err := forHeaderStmtToC99(st.Init, emitExpr)
	if err != nil {
		return "", err
	}
	condCode, err := emitExpr(st.Cond)
	if err != nil {
		return "", err
	}
	stepCode, err := forHeaderStmtToC99(st.Step, emitExpr)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.Grow(256)
	b.WriteString(fmt.Sprintf("%sfor (%s; %s; %s) {\n", ind, initCode, condCode, stepCode))
	bodyCode, err := emitBlock(st.Body, ind+"    ")
	if err != nil {
		return "", err
	}
	b.WriteString(bodyCode)
	b.WriteString(fmt.Sprintf("%s}\n", ind))
	return b.String(), nil
}

func EmitForRangeStmt(
	st ForRangeStmt,
	ind string,
	declTypes map[string]TypeRef,
	funcSigs map[string]funcSigInfo,
	emitExpr func(any) (string, error),
	emitBlock func(stmts []Stmt, innerInd string) (string, error),
) (string, error) {
	innerInd := ind + "    "
	var b strings.Builder
	b.Grow(320)

	if rng, ok := st.Iterable.(RangeExpr); ok {
		startCode, err := emitExpr(rng.Start)
		if err != nil {
			return "", err
		}
		endCode, err := emitExpr(rng.End)
		if err != nil {
			return "", err
		}
		varType := TypeRef{Kind: "int"}
		if st.HasExplicitType {
			varType = st.VarType
		} else if t, exists := declTypes[st.VarName]; exists {
			varType = t
		}
		cVarType, err := sugarTypeToC99(varType)
		if err != nil {
			return "", err
		}
		endVar := "__sugar_rng_end_" + st.VarName
		b.WriteString(fmt.Sprintf("%s%s %s = (%s)(%s);\n", ind, cVarType, endVar, cVarType, endCode))
		b.WriteString(fmt.Sprintf("%sfor (%s %s = (%s)(%s); %s < %s; %s++) {\n", ind, cVarType, st.VarName, cVarType, startCode, st.VarName, endVar, st.VarName))
		bodyCode, err := emitBlock(st.Body, innerInd)
		if err != nil {
			return "", err
		}
		b.WriteString(bodyCode)
		b.WriteString(fmt.Sprintf("%s}\n", ind))
		return b.String(), nil
	}

	iterKind := inferExprType(st.Iterable, declTypes)
	if cKind := s_containers.ClassifyContainerType(iterKind); cKind != s_containers.ContainerNone {
		elemType := "int"
		if tRef, exists := declTypes[st.VarName]; exists {
			elemType = tRef.Kind
		} else if cExpr, ok := st.Iterable.(s_containers.ContainerExpr); ok && cExpr.ElemType != "" {
			elemType = cExpr.ElemType
		}
		explicitType := ""
		if st.HasExplicitType {
			explicitType = st.VarType.Kind
		}
		return s_containers.EmitContainerFor(
			s_containers.ContainerForStmt{
				HasExplicitType: st.HasExplicitType,
				VarType:         explicitType,
				VarName:         st.VarName,
				Iterable:        st.Iterable,
			},
			cKind,
			elemType,
			ind,
			emitExpr,
			func(bInd string) (string, error) {
				return emitBlock(st.Body, bInd)
			},
		)
	}

	if iterVar, ok := st.Iterable.(VarExpr); ok {
		if iterType, exists := declTypes[iterVar.Name]; exists {
			if iterType.Kind == "borrowed" && iterType.Inner != nil {
				iterType = *iterType.Inner
			}
			concrete := genericConcreteName(iterType)
			_, hasCount := funcSigs[concrete+"___IterCount"]
			valueSig, hasValue := funcSigs[concrete+"___IterValue"]
			if hasCount && hasValue {
				iterCode, err := emitExpr(st.Iterable)
				if err != nil {
					return "", err
				}
				varType := valueSig.RetType
				if st.HasExplicitType {
					varType = st.VarType
				}
				cVarType, err := sugarTypeToC99(varType)
				if err != nil {
					return "", err
				}
				receiver := "&(" + iterCode + ")"
				countExpr := fmt.Sprintf("%s___IterCount(%s)", concrete, receiver)
				idxVar := "__sugar_iter_index_" + st.VarName
				valueExpr := fmt.Sprintf("%s___IterValue(%s, %s)", concrete, receiver, idxVar)
				limitVar := "__sugar_iter_count_" + st.VarName
				var b strings.Builder
				b.WriteString(fmt.Sprintf("%slong long %s = (long long)(%s);\n", ind, limitVar, countExpr))
				b.WriteString(fmt.Sprintf("%sfor (long long %s = 0; %s < %s; %s++) {\n", ind, idxVar, idxVar, limitVar, idxVar))
				b.WriteString(fmt.Sprintf("%s%s %s = (%s)(%s);\n", innerInd, cVarType, st.VarName, cVarType, valueExpr))
				bodyCode, err := emitBlock(st.Body, innerInd)
				if err != nil {
					return "", err
				}
				b.WriteString(bodyCode)
				b.WriteString(fmt.Sprintf("%s}\n", ind))
				return b.String(), nil
			}
			if len(iterType.Args) > 0 {
				return "", fmt.Errorf("type %s does not implement the iterable protocol (__IterCount and __IterValue)", iterType.String())
			}
		}
	}

	iterCode, err := emitExpr(st.Iterable)
	if err != nil {
		return "", err
	}

	if s_string.IsStringType(iterKind) {
		strVar := "__sugar_str_iter_" + st.VarName
		lenVar := "__sugar_str_len_" + st.VarName
		idxVar := "__sugar_str_idx_" + st.VarName
		varType := TypeRef{Kind: "char"}
		if st.HasExplicitType {
			varType = st.VarType
		}
		cVarType, err := sugarTypeToC99(varType)
		if err != nil {
			return "", err
		}
		b.WriteString(fmt.Sprintf("%sconst char* %s = (%s ? %s : \"\");\n", ind, strVar, iterCode, iterCode))
		b.WriteString(fmt.Sprintf("%slong long %s = (long long)sugar_str_len(%s);\n", ind, lenVar, strVar))
		b.WriteString(fmt.Sprintf("%sfor (long long %s = 0; %s < %s; %s++) {\n", ind, idxVar, idxVar, lenVar, idxVar))
		b.WriteString(fmt.Sprintf("%s%s %s = (%s)sugar_str_at(%s, %s);\n", innerInd, cVarType, st.VarName, cVarType, strVar, idxVar))
		bodyCode, err := emitBlock(st.Body, innerInd)
		if err != nil {
			return "", err
		}
		b.WriteString(bodyCode)
		b.WriteString(fmt.Sprintf("%s}\n", ind))
		return b.String(), nil
	}

	varType := TypeRef{Kind: "int"}
	if st.HasExplicitType {
		varType = st.VarType
	} else if t, exists := declTypes[st.VarName]; exists {
		varType = t
	}
	cVarType, err := sugarTypeToC99(varType)
	if err != nil {
		return "", err
	}
	limitVar := "__sugar_iter_n_" + st.VarName
	b.WriteString(fmt.Sprintf("%slong long %s = (long long)(%s);\n", ind, limitVar, iterCode))
	b.WriteString(fmt.Sprintf("%sfor (%s %s = 0; (long long)%s < %s; %s++) {\n", ind, cVarType, st.VarName, st.VarName, limitVar, st.VarName))
	bodyCode, err := emitBlock(st.Body, innerInd)
	if err != nil {
		return "", err
	}
	b.WriteString(bodyCode)
	b.WriteString(fmt.Sprintf("%s}\n", ind))
	return b.String(), nil
}
