package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
)

const offlineBoundaries = "docs/offline-boundaries.md"

var (
	boundaryRow = regexp.MustCompile(`^[|] \d+ [|]`)
	backticked  = regexp.MustCompile("`([^`]+)`")
)

func init() {
	lint.Register(lint.Rule{
		Name:  "offline-fakes",
		Doc:   "each Fake cell of docs/offline-boundaries.md names only fake.Spec names that fakes/world lists, each listed Spec is named in a row, and each Package cell names paths that exist (ADR 0014)",
		Check: checkOfflineFakes,
	})
}

type listedSpec struct {
	name string
	at   lint.Finding
}

func checkOfflineFakes(repo *lint.Repo) ([]lint.Finding, error) {
	listed, findings, err := listedSpecNames(repo)
	if err != nil {
		return nil, err
	}
	src, err := repo.Read(offlineBoundaries)
	if err != nil {
		return nil, err
	}
	tracked, err := repo.Files()
	if err != nil {
		return nil, err
	}
	named := map[string]bool{}
	for i, row := range strings.Split(string(src), "\n") {
		if !boundaryRow.MatchString(row) {
			continue
		}
		report := func(format string, args ...any) {
			findings = append(findings, lint.Finding{Path: offlineBoundaries, Line: i + 1, Message: fmt.Sprintf(format, args...)})
		}
		cells := strings.Split(strings.Trim(row, "| "), " | ")
		if len(cells) != 6 {
			report("row %s has %d cells, expected 6", cells[0], len(cells))
			continue
		}
		for _, m := range backticked.FindAllStringSubmatch(cells[3], -1) {
			named[m[1]] = true
			if !slices.ContainsFunc(listed, func(s listedSpec) bool { return s.name == m[1] }) {
				report("row %s names %s, which no fake.Spec in %s has", cells[0], m[1], worldTree)
			}
		}
		for _, m := range backticked.FindAllStringSubmatch(cells[4], -1) {
			if !slices.ContainsFunc(tracked, func(f string) bool { return strings.HasPrefix(f, m[1]+"/") }) {
				report("row %s names package %s, which holds no tracked file", cells[0], m[1])
			}
		}
	}
	for _, s := range listed {
		if !named[s.name] {
			s.at.Message = "fake.Spec " + s.name + " is listed in " + worldTree + " but no row of " + offlineBoundaries + " names it"
			findings = append(findings, s.at)
		}
	}
	return findings, nil
}

// listedSpecNames reads each fake.Spec that fakes/world's fakes var lists
// and resolves its Name, a string literal or a string constant, with a
// finding for each Name it can't resolve.
func listedSpecNames(repo *lint.Repo) ([]listedSpec, []lint.Finding, error) {
	module, err := modulePath(repo)
	if err != nil {
		return nil, nil, err
	}
	files, err := repo.GoSyntax()
	if err != nil {
		return nil, nil, err
	}
	specPkg := path.Join(module, fakesTree, "fake")
	consts := map[string]string{}
	specs := map[string]func() (string, bool){}
	var world []ast.Expr
	var worldImports map[string]string
	var worldFile string
	for _, f := range files {
		if !inTree(path.Dir(f.Path), fakesTree) || strings.HasSuffix(f.Path, "_test.go") {
			continue
		}
		pkg := path.Join(module, path.Dir(f.Path))
		imports := importNames(f)
		for _, decl := range f.Syntax.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST && gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, name := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					value := vs.Values[i]
					switch lit := value.(type) {
					case *ast.BasicLit:
						if s, err := strconv.Unquote(lit.Value); gen.Tok == token.CONST && lit.Kind == token.STRING && err == nil {
							consts[pkg+"."+name.Name] = s
						}
					case *ast.CompositeLit:
						if p, n, ok := qualifiedName(imports, lit.Type); ok && p == specPkg && n == "Spec" {
							specs[pkg+"."+name.Name] = specName(pkg, imports, lit, consts)
						}
						if path.Dir(f.Path) == worldTree && name.Name == "fakes" {
							world, worldImports, worldFile = lit.Elts, imports, f.Path
						}
					}
				}
			}
		}
	}
	var listed []listedSpec
	var findings []lint.Finding
	for _, elt := range world {
		at := lint.Finding{Path: worldFile, Line: repo.Fset.Position(elt.Pos()).Line}
		pkg, name, _ := qualifiedName(worldImports, elt)
		specName, ok := "", false
		if resolve := specs[pkg+"."+name]; resolve != nil {
			specName, ok = resolve()
		}
		if !ok {
			at.Message = "the Name of " + strings.TrimPrefix(pkg, module+"/") + "." + name + " is not a string literal or constant"
			findings = append(findings, at)
			continue
		}
		listed = append(listed, listedSpec{name: specName, at: at})
	}
	return listed, findings, nil
}

// specName resolves lit's Name field once every constant is read: a
// string literal, a constant of pkg or of an import, or string() of one.
func specName(pkg string, imports map[string]string, lit *ast.CompositeLit, consts map[string]string) func() (string, bool) {
	var value ast.Expr
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Name" {
				value = kv.Value
			}
		}
	}
	var resolve func(ast.Expr) (string, bool)
	resolve = func(e ast.Expr) (string, bool) {
		switch e := e.(type) {
		case *ast.BasicLit:
			s, err := strconv.Unquote(e.Value)
			return s, e.Kind == token.STRING && err == nil
		case *ast.Ident:
			s, ok := consts[pkg+"."+e.Name]
			return s, ok
		case *ast.SelectorExpr:
			p, n, ok := qualifiedName(imports, e)
			s, found := consts[p+"."+n]
			return s, ok && found
		case *ast.CallExpr:
			if fun, ok := e.Fun.(*ast.Ident); ok && fun.Name == "string" && len(e.Args) == 1 {
				return resolve(e.Args[0])
			}
		}
		return "", false
	}
	return func() (string, bool) { return resolve(value) }
}
