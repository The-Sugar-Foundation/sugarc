package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	s_oop "sugar/core/oop"
)

// ImportDecl represents an `import a.b.c` statement in a `.su` file.
// Supports:
//
//	import package
//	import package.submodule
//	import package.submodule.method
type ImportDecl struct {
	Path   []string
	Symbol bool // true when the final path segment names a function/type symbol, not a module
}

func (d ImportDecl) FullName() string {
	return strings.Join(d.Path, ".")
}

// NamespaceAlias maps a namespace call (e.g. "Add.add" or "pkg.sub.add")
// and/or short name ("add") to a unique emitted C99 symbol (e.g. "Add_add").
type NamespaceAlias struct {
	Namespace []string
	FuncName  string
	CSymbol   string
}

// ImportResolver resolves `.su` imports, loads/parses referenced files without cycles,
// renames imported functions to module-prefixed C symbols, and merges them into compilation.
type ImportResolver struct {
	SearchDirs []string
	Visited    map[string]bool
	AllFuncs   []Function
	AllStructs []s_oop.StructDecl
	AllClasses []s_oop.ClassDecl
	AllEnums   []s_oop.EnumDecl
	Aliases    map[string]string // maps "Ns.fn" or "fn" -> C99 symbol name
}

func NewImportResolver(baseDir string) *ImportResolver {
	dirs := []string{"."}
	if baseDir != "" {
		dirs = append([]string{baseDir}, dirs...)
	}
	return &ImportResolver{
		SearchDirs: dirs,
		Visited:    make(map[string]bool),
		Aliases:    make(map[string]string),
	}
}

func prependUniqueDir(dirs []string, dir string) []string {
	for _, d := range dirs {
		if d == dir {
			return dirs
		}
	}
	return append([]string{dir}, dirs...)
}

func isImportDot(t Token) bool {
	return t.Kind == TokDot || t.Lex == "."
}

func mangleModuleSymbol(nsParts []string, fnName string) string {
	parts := make([]string, 0, len(nsParts)+1)
	for _, p := range nsParts {
		if p != "" {
			parts = append(parts, p)
		}
	}
	parts = append(parts, fnName)
	return strings.Join(parts, "_")
}

func extractLeadingImports(toks []Token) ([]ImportDecl, []Token, error) {
	var imports []ImportDecl
	i := 0
	for i < len(toks) {
		for i < len(toks) && (toks[i].Kind == TokNewline || toks[i].Kind == TokIndent || toks[i].Kind == TokDedent) {
			i++
		}
		if i < len(toks) && toks[i].Kind == TokIdent && toks[i].Lex == "import" {
			importLine := toks[i].Line
			i++
			if i >= len(toks) || toks[i].Kind != TokIdent {
				return nil, nil, fmt.Errorf("line %d: expected module name after import", importLine)
			}
			parts := []string{toks[i].Lex}
			i++
			for i < len(toks) && isImportDot(toks[i]) {
				dotLine := toks[i].Line
				i++
				if i >= len(toks) || toks[i].Kind != TokIdent {
					return nil, nil, fmt.Errorf("line %d: expected identifier after '.' in import", dotLine)
				}
				parts = append(parts, toks[i].Lex)
				i++
			}
			if i < len(toks) && toks[i].Kind == TokColon {
				i++ // consume ':'
				for i < len(toks) && toks[i].Kind == TokNewline {
					i++
				}
				if i < len(toks) && toks[i].Kind == TokIndent {
					i++
				}
				for i < len(toks) {
					for i < len(toks) && toks[i].Kind == TokNewline {
						i++
					}
					if i >= len(toks) {
						break
					}
					if toks[i].Kind == TokDedent {
						i++
						break
					}
					if toks[i].Kind == TokIdent {
						itemPath := append(append([]string{}, parts...), toks[i].Lex)
						i++
						if i+1 < len(toks) && toks[i].Kind == TokIdent && toks[i].Lex == "as" && toks[i+1].Kind == TokIdent {
							i += 2
						}
						imports = append(imports, ImportDecl{Path: itemPath})
					} else {
						break
					}
				}
				continue
			}
			if i+1 < len(toks) && toks[i].Kind == TokIdent && toks[i].Lex == "as" && toks[i+1].Kind == TokIdent {
				i += 2
			}
			imports = append(imports, ImportDecl{Path: parts})
			continue
		}
		break
	}
	return imports, toks[i:], nil
}

// ResolveFile parses a `.su` file, recursively resolves its leading `import`
// statements, rewrites namespace calls inside functions, and returns a merged `Program`.
func (r *ImportResolver) ResolveFile(filePath string) (Program, error) {
	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return Program{}, err
	}
	r.Visited[absFile] = true
	r.SearchDirs = prependUniqueDir(r.SearchDirs, filepath.Dir(absFile))

	srcBytes, err := os.ReadFile(absFile)
	if err != nil {
		return Program{}, fmt.Errorf("error reading %s: %w", filePath, err)
	}

	toks := Tokenize(string(srcBytes))
	imports, restToks, err := extractLeadingImports(toks)
	if err != nil {
		return Program{}, err
	}

	p := NewParser(restToks)
	localProg, err := p.ParseProgram()
	if err != nil {
		return Program{}, err
	}

	for i := range imports {
		if err := r.resolveImport(imports[i]); err != nil {
			return Program{}, err
		}
		_, targetSymbol, _, found := r.findModuleFile(imports[i].Path)
		imports[i].Symbol = found && targetSymbol != ""
	}

	// Rewrite calls inside imported functions and local functions using resolved aliases.
	rewrittenImported := make([]Function, 0, len(r.AllFuncs))
	for _, fn := range r.AllFuncs {
		rewrittenImported = append(rewrittenImported, r.rewriteFunctionCalls(fn))
	}
	rewrittenLocal := make([]Function, 0, len(localProg.Functions))
	for _, fn := range localProg.Functions {
		rewrittenLocal = append(rewrittenLocal, r.rewriteFunctionCalls(fn))
	}

	merged := Program{
		Imports:   imports,
		Structs:   append(append([]s_oop.StructDecl{}, r.AllStructs...), localProg.Structs...),
		Classes:   append(append([]s_oop.ClassDecl{}, r.AllClasses...), localProg.Classes...),
		Enums:     append(append([]s_oop.EnumDecl{}, r.AllEnums...), localProg.Enums...),
		Functions: make([]Function, 0, len(rewrittenImported)+len(rewrittenLocal)),
	}
	merged.Functions = append(merged.Functions, rewrittenImported...)
	merged.Functions = append(merged.Functions, rewrittenLocal...)
	return merged, nil
}

func (r *ImportResolver) registerModuleSymbols(nsParts []string, targetSymbol string, subProg Program) bool {
	matched := false
	methodOwners := make([]string, 0, len(subProg.Structs)+len(subProg.Classes))
	for _, st := range subProg.Structs {
		if targetSymbol == "" || st.Name == targetSymbol {
			methodOwners = append(methodOwners, st.Name)
		}
	}
	for _, cl := range subProg.Classes {
		if targetSymbol == "" || cl.Name == targetSymbol {
			methodOwners = append(methodOwners, cl.Name)
		}
	}
	for _, st := range subProg.Structs {
		if targetSymbol != "" && st.Name != targetSymbol {
			continue
		}
		r.AllStructs = append(r.AllStructs, st)
		matched = true
	}
	for _, cl := range subProg.Classes {
		if targetSymbol != "" && cl.Name != targetSymbol {
			continue
		}
		r.AllClasses = append(r.AllClasses, cl)
		matched = true
	}
	for _, en := range subProg.Enums {
		if targetSymbol != "" && en.Name != targetSymbol {
			continue
		}
		r.AllEnums = append(r.AllEnums, en)
		matched = true
	}
	for _, fn := range subProg.Functions {
		if fn.Name == "main" {
			continue
		}
		if targetSymbol != "" && fn.Name != targetSymbol {
			continue
		}
		isMethod := false
		for _, owner := range methodOwners {
			if strings.HasPrefix(fn.Name, owner+"_") {
				isMethod = true
				break
			}
		}
		renamed := fn
		if !isMethod {
			cSym := mangleModuleSymbol(nsParts, fn.Name)
			renamed.Name = cSym
			qualified := strings.Join(append(append([]string{}, nsParts...), fn.Name), ".")
			r.Aliases[qualified] = cSym
			if len(nsParts) > 1 {
				leafPrefixed := nsParts[len(nsParts)-1] + "." + fn.Name
				if _, exists := r.Aliases[leafPrefixed]; !exists {
					r.Aliases[leafPrefixed] = cSym
				}
			}
			if _, exists := r.Aliases[fn.Name]; !exists {
				r.Aliases[fn.Name] = cSym
			}
		}
		r.AllFuncs = append(r.AllFuncs, renamed)
		matched = true
	}
	return matched
}

func (r *ImportResolver) resolveImport(imp ImportDecl) error {
	if len(imp.Path) == 0 {
		return fmt.Errorf("empty import path")
	}

	modulePath, targetFunc, filePath, found := r.findModuleFile(imp.Path)
	if !found {
		return fmt.Errorf("cannot resolve import %q in search paths %v", imp.FullName(), r.SearchDirs)
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	visitKey := absPath + "::" + targetFunc
	if r.Visited[visitKey] {
		return nil
	}
	r.Visited[visitKey] = true

	srcBytes, err := os.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("failed reading imported module %q: %w", absPath, err)
	}

	toks := Tokenize(string(srcBytes))
	nestedImports, restToks, err := extractLeadingImports(toks)
	if err != nil {
		return fmt.Errorf("import parse error in %q: %w", absPath, err)
	}

	p := NewParser(restToks)
	subProg, err := p.ParseProgram()
	if err != nil {
		return fmt.Errorf("parse error in imported module %q: %w", absPath, err)
	}

	if !r.Visited[absPath] {
		r.Visited[absPath] = true
		subResolver := NewImportResolver(filepath.Dir(absPath))
		for k, v := range r.Visited {
			subResolver.Visited[k] = v
		}
		for _, d := range r.SearchDirs {
			subResolver.SearchDirs = prependUniqueDir(subResolver.SearchDirs, d)
		}
		for _, nImp := range nestedImports {
			if err := subResolver.resolveImport(nImp); err != nil {
				return err
			}
		}
		for k, v := range subResolver.Visited {
			r.Visited[k] = v
		}
		for k, v := range subResolver.Aliases {
			if _, exists := r.Aliases[k]; !exists {
				r.Aliases[k] = v
			}
		}
		r.AllFuncs = append(r.AllFuncs, subResolver.AllFuncs...)
		r.AllStructs = append(r.AllStructs, subResolver.AllStructs...)
		r.AllClasses = append(r.AllClasses, subResolver.AllClasses...)
		r.AllEnums = append(r.AllEnums, subResolver.AllEnums...)
	}

	matched := r.registerModuleSymbols(modulePath, targetFunc, subProg)
	if targetFunc != "" && !matched {
		return fmt.Errorf("symbol %q not found in module %q", targetFunc, strings.Join(modulePath, "."))
	}
	return nil
}

func (r *ImportResolver) findModuleFile(parts []string) ([]string, string, string, bool) {
	if p, ok := r.locateCandidate(parts); ok {
		return parts, "", p, true
	}
	if len(parts) >= 2 {
		modParts := parts[:len(parts)-1]
		methodName := parts[len(parts)-1]
		if p, ok := r.locateCandidate(modParts); ok {
			return modParts, methodName, p, true
		}
	}
	return nil, "", "", false
}

func (r *ImportResolver) locateCandidate(parts []string) (string, bool) {
	relFile := filepath.Join(parts...) + ".su"
	relMod := filepath.Join(append(append([]string{}, parts...), "mod.su")...)
	for _, dir := range r.SearchDirs {
		p1 := filepath.Join(dir, relFile)
		if info, err := os.Stat(p1); err == nil && !info.IsDir() {
			return p1, true
		}
		p2 := filepath.Join(dir, relMod)
		if info, err := os.Stat(p2); err == nil && !info.IsDir() {
			return p2, true
		}
	}
	return "", false
}

func (r *ImportResolver) rewriteFunctionCalls(fn Function) Function {
	fn.Body = r.rewriteStmts(fn.Body)
	return fn
}

func (r *ImportResolver) rewriteStmts(stmts []Stmt) []Stmt {
	out := make([]Stmt, 0, len(stmts))
	for _, s := range stmts {
		switch st := s.(type) {
		case VarDeclStmt:
			st.Init = r.rewriteExpr(st.Init)
			out = append(out, st)
		case ReturnStmt:
			if st.HasExpr {
				st.Expr = r.rewriteExpr(st.Expr)
			}
			out = append(out, st)
		case IfStmt:
			st.Cond = r.rewriteExpr(st.Cond)
			st.Then = r.rewriteStmts(st.Then)
			st.Else = r.rewriteStmts(st.Else)
			out = append(out, st)
		case LoopStmt:
			st.Body = r.rewriteStmts(st.Body)
			out = append(out, st)
		default:
			out = append(out, s)
		}
	}
	return out
}

func (r *ImportResolver) rewriteExpr(expr Expr) Expr {
	switch e := expr.(type) {
	case CallExpr:
		if mapped, ok := r.Aliases[e.Callee]; ok {
			e.Callee = mapped
		} else if strings.Contains(e.Callee, ".") {
			// Fallback mangling for `Ns.fn` -> `Ns_fn` if not explicitly aliased
			e.Callee = strings.ReplaceAll(e.Callee, ".", "_")
		}
		for i := range e.Args {
			e.Args[i] = r.rewriteExpr(e.Args[i])
		}
		return e
	case DerefExpr:
		e.Inner = r.rewriteExpr(e.Inner)
		return e
	case AllocExpr:
		e.Arg = r.rewriteExpr(e.Arg)
		return e
	case MemFreeExpr:
		e.Bytes = r.rewriteExpr(e.Bytes)
		return e
	case UnaryMathExpr:
		e.Expr = r.rewriteExpr(e.Expr)
		return e
	case BinaryMathExpr:
		e.Left = r.rewriteExpr(e.Left)
		e.Right = r.rewriteExpr(e.Right)
		return e
	case MathBuiltinExpr:
		for i := range e.Args {
			e.Args[i] = r.rewriteExpr(e.Args[i])
		}
		return e
	case BinaryExpr:
		e.Left = r.rewriteExpr(e.Left)
		e.Right = r.rewriteExpr(e.Right)
		return e
	default:
		return expr
	}
}
