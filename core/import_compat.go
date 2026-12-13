package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ImportKind classifies package, module, and individual-symbol imports.
type ImportKind int

const (
	ImportPackage ImportKind = iota + 1
	ImportModule
	ImportSymbol
)

type ParsedImport struct {
	Path  []string
	Kind  ImportKind
	Alias string
}

func ParseImportDeclaration(line string, lineNo int) (ParsedImport, error) {
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 2 || fields[0] != "import" {
		return ParsedImport{}, fmt.Errorf("line %d: expected import declaration", lineNo)
	}
	pathText := fields[1]
	alias := ""
	if len(fields) == 4 && fields[2] == "as" {
		alias = fields[3]
	} else if len(fields) != 2 {
		return ParsedImport{}, fmt.Errorf("line %d: malformed import declaration", lineNo)
	}
	parts := strings.Split(pathText, ".")
	for _, part := range parts {
		if part == "" {
			return ParsedImport{}, fmt.Errorf("line %d: invalid import path %q", lineNo, pathText)
		}
	}
	kind := ImportPackage
	if len(parts) == 2 {
		kind = ImportModule
	}
	if len(parts) >= 3 {
		kind = ImportSymbol
	}
	if alias == "" {
		alias = parts[len(parts)-1]
	}
	if kind == ImportPackage {
		alias = strings.ToUpper(parts[0][:1]) + parts[0][1:]
	}
	return ParsedImport{Path: parts, Kind: kind, Alias: alias}, nil
}

func ParseImportDeclarations(source string) ([]ParsedImport, string, error) {
	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	var imports []ParsedImport
	bodyStart := 0
	seenBody := false
	for i, line := range lines {
		trim := strings.TrimSpace(line)
		if trim == "" && !seenBody {
			bodyStart = i + 1
			continue
		}
		if strings.HasPrefix(trim, "import ") && !seenBody {
			imp, err := ParseImportDeclaration(trim, i+1)
			if err != nil {
				return nil, "", err
			}
			imports = append(imports, imp)
			bodyStart = i + 1
			continue
		}
		if trim != "" {
			seenBody = true
		}
		if seenBody {
			break
		}
	}
	return imports, strings.Join(lines[bodyStart:], "\n"), nil
}

type ModuleNode struct {
	Name string
	Path string
}

type ModuleGraph struct {
	Ordered []ModuleNode
}

type ModuleResolver struct {
	Root string
}

func NewModuleResolver(root string) *ModuleResolver { return &ModuleResolver{Root: root} }

func (r *ModuleResolver) locate(parts []string) (string, error) {
	rel := filepath.Join(parts...)
	for _, ext := range []string{".sugar", ".su"} {
		p := filepath.Join(r.Root, rel+ext)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	p := filepath.Join(r.Root, rel, "mod.sugar")
	if _, err := os.Stat(p); err == nil {
		return p, nil
	}
	p = filepath.Join(r.Root, rel, "mod.su")
	if _, err := os.Stat(p); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("module %q not found", strings.Join(parts, "."))
}

func (r *ModuleResolver) Load(rootFile string) (ModuleGraph, error) {
	graph := ModuleGraph{}
	state := map[string]int{}
	var visit func(string) error
	visit = func(file string) error {
		abs, err := filepath.Abs(file)
		if err != nil {
			return err
		}
		if state[abs] == 1 {
			return fmt.Errorf("import cycle detected at %s", abs)
		}
		if state[abs] == 2 {
			return nil
		}
		state[abs] = 1
		data, err := os.ReadFile(abs)
		if err != nil {
			return err
		}
		imports, _, err := ParseImportDeclarations(string(data))
		if err != nil {
			return err
		}
		for _, imp := range imports {
			moduleParts := imp.Path
			if imp.Kind == ImportSymbol && len(moduleParts) > 1 {
				moduleParts = moduleParts[:len(moduleParts)-1]
			}
			dep, err := r.locate(moduleParts)
			if err != nil {
				return err
			}
			if err := visit(dep); err != nil {
				return err
			}
		}
		state[abs] = 2
		name := strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs))
		graph.Ordered = append(graph.Ordered, ModuleNode{Name: name, Path: abs})
		return nil
	}
	if !filepath.IsAbs(rootFile) {
		rootFile = filepath.Join(r.Root, rootFile)
	}
	if err := visit(rootFile); err != nil {
		return ModuleGraph{}, err
	}
	return graph, nil
}
