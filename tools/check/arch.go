package main

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type archModel struct {
	module     string
	principals map[string]bool
	commands   []commandRule
	imports    map[string]map[string]bool
}

type commandRule struct {
	prefix    string
	principal string
}

// CheckArch fails closed when an entry point, import edge, or cycle is undeclared.
func CheckArch(root string) []Finding {
	model, findings := loadArch(root)
	if model == nil {
		return findings
	}
	var mains []string
	imports := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			findings = append(findings, Finding{Path: rel(root, path), Message: "could not read this path for the architecture check. " + err.Error()})
			return nil
		}
		if entry.IsDir() {
			if skipDir(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			findings = append(findings, Finding{Path: rel(root, path), Message: "could not read this Go file. " + err.Error()})
			return nil
		}
		relPath := rel(root, path)
		pkg := packagePath(model.module, relPath)
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, body, parser.SkipObjectResolution)
		if err != nil {
			findings = append(findings, Finding{Path: relPath, Message: "this file does not parse, so its imports were not checked. Fix the syntax and rerun. " + err.Error()})
			return nil
		}
		if declaresMain(file) {
			mains = append(mains, relPath)
			findings = append(findings, entryFinding(relPath, string(body), model)...)
		}
		for _, spec := range file.Imports {
			target := strings.Trim(spec.Path.Value, `"`)
			findings = append(findings, importFinding(relPath, pkg, target, model)...)
			if strings.HasPrefix(target, model.module+"/") {
				imports[pkg] = append(imports[pkg], target)
			}
		}
		return nil
	})
	if err != nil {
		findings = append(findings, Finding{Message: "architecture walk stopped early. " + err.Error()})
	}
	findings = append(findings, decideFinding(root, model)...)
	findings = append(findings, cycleFindings(imports)...)
	if len(mains) == 0 {
		findings = append(findings, Finding{Message: "no func main found. Add a cmd entry point with an access comment, or restore cmd/staywindows/main.go."})
	}
	return findings
}

func loadArch(root string) (*archModel, []Finding) {
	path := filepath.Join(root, "docs", "architecture.md")
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, []Finding{{Path: "docs/architecture.md", Message: "missing architecture contract. Restore docs/architecture.md with principals, command-principals, and imports fences."}}
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, []Finding{{Path: "go.mod", Message: "missing go.mod. Restore the module file before checking imports."}}
	}
	module := ""
	for _, line := range strings.Split(string(mod), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "module" {
			module = fields[1]
		}
	}
	if module == "" {
		return nil, []Finding{{Path: "go.mod", Message: "go.mod has no module line. Add one so import edges can be named."}}
	}
	model := &archModel{
		module:     module,
		principals: map[string]bool{},
		imports:    map[string]map[string]bool{},
	}
	findings := fillArch(model, fenced(string(body)))
	if len(findings) > 0 {
		return nil, findings
	}
	return model, nil
}

func fillArch(model *archModel, blocks map[string]string) []Finding {
	var findings []Finding
	for _, name := range strings.Fields(blocks["principals"]) {
		model.principals[name] = true
	}
	if len(model.principals) == 0 {
		findings = append(findings, Finding{Path: "docs/architecture.md", Message: "the principals fence is empty. List at least session-user."})
	}
	findings = append(findings, fillCommands(model, blocks["command-principals"])...)
	findings = append(findings, fillImports(model, blocks["imports"])...)
	return findings
}

func fillCommands(model *archModel, block string) []Finding {
	var findings []Finding
	for _, line := range nonEmpty(block) {
		fields := strings.Fields(line)
		if len(fields) != 2 || !model.principals[fields[1]] {
			findings = append(findings, Finding{Path: "docs/architecture.md", Message: "command principal line " + line + " must be a path prefix and a declared principal."})
			continue
		}
		model.commands = append(model.commands, commandRule{prefix: fields[0], principal: fields[1]})
	}
	return findings
}

func fillImports(model *archModel, block string) []Finding {
	var findings []Finding
	for _, line := range nonEmpty(block) {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			findings = append(findings, Finding{Path: "docs/architecture.md", Message: "import line " + line + " must be two package paths."})
			continue
		}
		if model.imports[fields[0]] == nil {
			model.imports[fields[0]] = map[string]bool{}
		}
		model.imports[fields[0]][fields[1]] = true
	}
	return findings
}

func fenced(body string) map[string]string {
	blocks := map[string]string{}
	var name string
	var b strings.Builder
	in := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "```") {
			if in {
				blocks[name] = b.String()
				b.Reset()
				in = false
				continue
			}
			name = strings.TrimSpace(strings.TrimPrefix(line, "```"))
			in = true
			continue
		}
		if in {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return blocks
}

func nonEmpty(block string) []string {
	var lines []string
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines
}

func declaresMain(file *ast.File) bool {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Name.Name == "main" {
			return true
		}
	}
	return false
}

func packagePath(module, relPath string) string {
	dir := filepath.ToSlash(filepath.Dir(relPath))
	if dir == "." {
		return module
	}
	return module + "/" + dir
}

func entryFinding(relPath, body string, model *archModel) []Finding {
	principal, ok := accessComment(body)
	rule, covered := commandPrincipal(packagePath(model.module, relPath), model)
	if !ok {
		return []Finding{{
			Path:    relPath,
			Line:    1,
			Message: "entry point has no access comment in its first 15 lines. Add // access: " + wantPrincipal(rule, covered) + " there. See docs/architecture.md.",
		}}
	}
	if !model.principals[principal] {
		return []Finding{{
			Path:    relPath,
			Message: "access principal " + principal + " is not in the principals fence. Declare it in docs/architecture.md or use the principal for this command.",
		}}
	}
	if !covered {
		return []Finding{{
			Path:    relPath,
			Message: "no command-principals prefix covers " + packagePath(model.module, relPath) + ". Add a prefix and principal to docs/architecture.md.",
		}}
	}
	if principal != rule.principal {
		return []Finding{{
			Path:    relPath,
			Message: "access comment says " + principal + " but this tree requires " + rule.principal + ". Change the comment or the command-principals fence in docs/architecture.md.",
		}}
	}
	return nil
}

func wantPrincipal(rule commandRule, covered bool) string {
	if covered {
		return rule.principal
	}
	return "session-user"
}

func accessComment(body string) (string, bool) {
	scanner := bufio.NewScanner(strings.NewReader(body))
	for i := 0; scanner.Scan() && i < 15; i++ {
		line := scanner.Text()
		_, after, ok := strings.Cut(line, "access:")
		if !ok {
			continue
		}
		name := strings.TrimSpace(after)
		if name != "" {
			return name, true
		}
	}
	return "", false
}

func commandPrincipal(pkg string, model *archModel) (commandRule, bool) {
	var found commandRule
	ok := false
	for _, rule := range model.commands {
		if pkg == rule.prefix || strings.HasPrefix(pkg, rule.prefix+"/") {
			if !ok || len(rule.prefix) > len(found.prefix) {
				found = rule
				ok = true
			}
		}
	}
	return found, ok
}

func importFinding(relPath, pkg, target string, model *archModel) []Finding {
	if !strings.HasPrefix(target, model.module+"/") && target != model.module {
		first := target
		if i := strings.IndexByte(target, '/'); i >= 0 {
			first = target[:i]
		}
		if strings.Contains(first, ".") {
			if model.imports[pkg][target] {
				return nil
			}
			return []Finding{{
				Path:    relPath,
				Message: "third-party import " + target + " is not part of this skeleton. Add it only after the dependency review in docs/security.md, then list the edge in docs/architecture.md.",
			}}
		}
		return nil
	}
	if model.imports[pkg][target] {
		return nil
	}
	return []Finding{{
		Path:    relPath,
		Message: "import " + pkg + " -> " + target + " is not in the imports fence. Move the shared type down, or add the edge in docs/architecture.md if that direction is really allowed. Undeclared cycles are rejected.",
	}}
}

func decideFinding(root string, model *archModel) []Finding {
	var findings []Finding
	for _, rule := range model.commands {
		if rule.principal != "session-user" {
			continue
		}
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(rule.prefix, model.module+"/")))
		found := false
		_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				return nil
			}
			body, err := os.ReadFile(path)
			if err == nil && strings.Contains(string(body), "access.Decide") {
				found = true
			}
			return nil
		})
		if !found {
			findings = append(findings, Finding{
				Path:    filepath.ToSlash(strings.TrimPrefix(rule.prefix, model.module+"/")),
				Message: "this command does not call access.Decide. Route every request through it so a refusal happens before any state change. See docs/architecture.md.",
			})
		}
	}
	return findings
}

func cycleFindings(graph map[string][]string) []Finding {
	color := map[string]int{}
	var findings []Finding
	var visit func(string, []string)
	visit = func(node string, stack []string) {
		color[node] = 1
		stack = append(stack, node)
		for _, next := range graph[node] {
			switch color[next] {
			case 1:
				findings = append(findings, Finding{Message: "import cycle " + strings.Join(append(stack, next), " -> ") + ". Break it by moving the shared type to the lower package. See docs/architecture.md."})
			case 0:
				visit(next, stack)
			}
		}
		color[node] = 2
	}
	for node := range graph {
		if color[node] == 0 {
			visit(node, nil)
		}
	}
	return findings
}
