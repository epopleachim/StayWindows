package main

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxComplexity = 12
	maxFileLines  = 400
	dupWindow     = 8
)

// LimitStats is the clean-tree measurement the maintainability record quotes.
type LimitStats struct {
	Files         int
	MaxComplexity int
	MaxLines      int
	Duplicates    int
}

// CheckLimits enforces complexity, file size, and duplicated lines.
func CheckLimits(root string) []Finding {
	findings, stats := limits(root)
	fmt.Fprintf(os.Stderr, "limits: files=%d max_complexity=%d max_lines=%d duplicates=%d\n", stats.Files, stats.MaxComplexity, stats.MaxLines, stats.Duplicates)
	return findings
}

func limits(root string) ([]Finding, LimitStats) {
	var findings []Finding
	var stats LimitStats
	seen := map[[32]byte]dupSpot{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			findings = append(findings, Finding{Path: rel(root, path), Message: "could not walk this path. " + err.Error()})
			return nil
		}
		if entry.IsDir() {
			if skipDir(entry.Name()) || entry.Name() == "testdata" {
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
		stats.Files++
		relPath := rel(root, path)
		lines := lineCount(body)
		if lines > stats.MaxLines {
			stats.MaxLines = lines
		}
		if lines > maxFileLines {
			findings = append(findings, Finding{
				Path:    relPath,
				Line:    1,
				Message: fmt.Sprintf("file has %d lines and the limit is %d. Split it so one file fits in an agent context, or record an exception in docs/maintainability.md.", lines, maxFileLines),
			})
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, body, 0)
		if err != nil {
			findings = append(findings, Finding{Path: relPath, Message: "this file does not parse, so complexity was not measured. Fix the syntax and rerun. " + err.Error()})
			return nil
		}
		ast.Inspect(file, func(n ast.Node) bool {
			var body *ast.BlockStmt
			var name string
			var pos token.Pos
			switch fn := n.(type) {
			case *ast.FuncDecl:
				if fn.Body == nil {
					return true
				}
				body, name, pos = fn.Body, fn.Name.Name, fn.Pos()
			case *ast.FuncLit:
				body, name, pos = fn.Body, "func literal", fn.Pos()
			default:
				return true
			}
			score := complexity(body)
			if score > stats.MaxComplexity {
				stats.MaxComplexity = score
			}
			if score > maxComplexity {
				findings = append(findings, Finding{
					Path:    relPath,
					Line:    fset.Position(pos).Line,
					Message: fmt.Sprintf("function %s has complexity %d and the limit is %d. Split the function, or record an exception in docs/maintainability.md.", name, score, maxComplexity),
				})
			}
			return true
		})
		findings = append(findings, duplicates(relPath, body, seen, &stats)...)
		return nil
	})
	if err != nil {
		findings = append(findings, Finding{Message: "limit scan stopped early. " + err.Error()})
	}
	return findings, stats
}

func complexity(body *ast.BlockStmt) int {
	score := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.CaseClause, *ast.CommClause:
			score++
		case *ast.BinaryExpr:
			if node.Op == token.LAND || node.Op == token.LOR {
				score++
			}
		}
		return true
	})
	return score
}

type dupSpot struct {
	path string
	line int
}

func duplicates(path string, body []byte, seen map[[32]byte]dupSpot, stats *LimitStats) []Finding {
	lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
	var window []string
	var windowLine []int
	var findings []Finding
	reported := map[[32]byte]bool{}
	for i, line := range lines {
		norm := strings.Join(strings.Fields(line), " ")
		if len(norm) < 8 || strings.HasPrefix(norm, "//") {
			window = nil
			windowLine = nil
			continue
		}
		window = append(window, norm)
		windowLine = append(windowLine, i+1)
		if len(window) < dupWindow {
			continue
		}
		if len(window) > dupWindow {
			window = window[1:]
			windowLine = windowLine[1:]
		}
		sum := sha256.Sum256([]byte(strings.Join(window, "\n")))
		start := windowLine[0]
		if prev, ok := seen[sum]; ok {
			if prev.path == path && abs(prev.line-start) < dupWindow {
				continue
			}
			if !reported[sum] {
				reported[sum] = true
				stats.Duplicates++
				findings = append(findings, Finding{
					Path:    path,
					Line:    start,
					Message: fmt.Sprintf("%d duplicated lines also appear at %s:%d. Share one function, or record an exception in docs/maintainability.md.", dupWindow, prev.path, prev.line),
				})
			}
			continue
		}
		seen[sum] = dupSpot{path: path, line: start}
	}
	return findings
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func lineCount(body []byte) int {
	if len(body) == 0 {
		return 0
	}
	n := bytesCountNewlines(body)
	if body[len(body)-1] != '\n' {
		n++
	}
	return n
}

func bytesCountNewlines(body []byte) int {
	n := 0
	for _, b := range body {
		if b == '\n' {
			n++
		}
	}
	return n
}
