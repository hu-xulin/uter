package main

// Real branch-coverage analyser for Go, based on the compiler's own
// coverprofile basic blocks plus source AST branch points.
// A branch exit is "covered" iff the coverprofile block that starts its body
// has count > 0. This is reproducible by anyone with the real coverprofile.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Block struct {
	RelPath   string
	StartLine int
	StartCol  int
	EndLine   int
	EndCol    int
	NumStmt   int
	Count     int
	AbsPath   string
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: qe-branchcov <coverprofile> <repo-root> [module-prefix]")
		os.Exit(2)
	}
	profile := os.Args[1]
	repoRoot := os.Args[2]
	modulePrefix := "github.com/uter-ai/uter/"
	if len(os.Args) > 3 {
		modulePrefix = os.Args[3]
	}
	blocks, files := parseProfile(profile)
	for i := range files {
		p := files[i]
		if strings.HasPrefix(p, modulePrefix) {
			files[i] = filepath.Join(repoRoot, strings.TrimPrefix(p, modulePrefix))
		} else {
			files[i] = filepath.Join(repoRoot, p)
		}
		// record absolute path into blocks for relKey
	}
	branchMap := map[string][]Block{}
	for _, b := range blocks {
		branchMap[b.RelPath] = append(branchMap[b.RelPath], b)
	}

	var exits []map[string]interface{}
	for _, abs := range files {
		rel := relKey(abs, blocks)
		bs := branchMap[rel]
		if len(bs) == 0 {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, abs, nil, 0)
		if err != nil {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.IfStmt:
				addExit(&exits, rel, bs, fset, x.Body, "if-then")
				if x.Else != nil {
					addExit(&exits, rel, bs, fset, x.Else, "if-else")
				}
			case *ast.CaseClause:
				if len(x.List) == 0 {
					addBodyExits(&exits, rel, bs, fset, x.Body, "switch-default")
				} else {
					addBodyExits(&exits, rel, bs, fset, x.Body, "switch-case")
				}
			case *ast.CommClause:
				addBodyExits(&exits, rel, bs, fset, x.Body, "select-case")
			case *ast.ForStmt:
				addExit(&exits, rel, bs, fset, x.Body, "for-body")
			case *ast.RangeStmt:
				addExit(&exits, rel, bs, fset, x.Body, "range-body")
			}
			return true
		})
	}

	total := len(exits)
	covered := 0
	withBlock := 0
	for _, e := range exits {
		if e["has_block"] == true {
			withBlock++
			if e["covered"] == true {
				covered++
			}
		}
	}
	var rate float64
	if withBlock > 0 {
		rate = float64(covered) / float64(withBlock) * 100
	}
	out := map[string]interface{}{
		"method":          "go/ast branch exits mapped to compiler coverprofile basic blocks (count>0 = covered)",
		"total_exits":     total,
		"mapped_exits":    withBlock,
		"covered_exits":   covered,
		"unmapped_exits":  total - withBlock,
		"branch_coverage": rate,
		"exits":           exits,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
}

func addExit(exits *[]map[string]interface{}, rel string, bs []Block, fset *token.FileSet, node ast.Node, kind string) {
	if node == nil {
		return
	}
	pos := fset.Position(node.Pos())
	b, ok := findBlock(bs, pos.Line, pos.Column)
	if !ok {
		*exits = append(*exits, map[string]interface{}{
			"file": rel, "line": pos.Line, "kind": kind,
			"has_block": false, "covered": false,
		})
		return
	}
	*exits = append(*exits, map[string]interface{}{
		"file": rel, "line": pos.Line, "kind": kind,
		"has_block": true, "covered": b.Count > 0, "count": b.Count,
		"block": fmt.Sprintf("%d.%d,%d.%d", b.StartLine, b.StartCol, b.EndLine, b.EndCol),
	})
}

func addBodyExits(exits *[]map[string]interface{}, rel string, bs []Block, fset *token.FileSet, body []ast.Stmt, kind string) {
	if len(body) == 0 {
		return
	}
	addExit(exits, rel, bs, fset, body[0], kind)
}

func findBlock(bs []Block, line, col int) (Block, bool) {
	var best Block
	found := false
	for _, b := range bs {
		inRange := (line > b.StartLine || (line == b.StartLine && col >= b.StartCol)) &&
			(line < b.EndLine || (line == b.EndLine && col <= b.EndCol))
		if inRange {
			if !found || (b.StartLine > best.StartLine || (b.StartLine == best.StartLine && b.StartCol > best.StartCol)) {
				best = b
				found = true
			}
		}
	}
	return best, found
}

func parseProfile(path string) ([]Block, []string) {
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open profile:", err)
		os.Exit(3)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	var blocks []Block
	fileSet := map[string]bool{}
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		// path:startLine.startCol,endLine.endCol numStmt count
		colon := strings.LastIndex(line, ":")
		if colon < 0 {
			continue
		}
		p := line[:colon]
		rest := strings.Fields(line[colon+1:])
		if len(rest) < 3 {
			continue
		}
		rangePart := rest[0]
		numStmt, _ := strconv.Atoi(rest[1])
		count, _ := strconv.Atoi(rest[2])
		parts := strings.Split(rangePart, ",")
		if len(parts) != 2 {
			continue
		}
		s := strings.Split(parts[0], ".")
		e := strings.Split(parts[1], ".")
		if len(s) != 2 || len(e) != 2 {
			continue
		}
		sl, _ := strconv.Atoi(s[0])
		sc0, _ := strconv.Atoi(s[1])
		el, _ := strconv.Atoi(e[0])
		ec, _ := strconv.Atoi(e[1])
		blocks = append(blocks, Block{
			RelPath: p, StartLine: sl, StartCol: sc0, EndLine: el, EndCol: ec,
			NumStmt: numStmt, Count: count,
		})
		fileSet[p] = true
	}
	var files []string
	for p := range fileSet {
		files = append(files, p)
	}
	sort.Strings(files)
	return blocks, files
}

func relKey(abs string, blocks []Block) string {
	base := filepath.Base(abs)
	for _, b := range blocks {
		if filepath.Base(b.RelPath) == base {
			return b.RelPath
		}
	}
	return abs
}
