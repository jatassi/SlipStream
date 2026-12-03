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
		if boundaryRow.MatchString(row) {
			findings = append(findings, checkBoundaryRow(i+1, row, listed, tracked, named)...)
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

// checkBoundaryRow checks one row's Fake and Package cells, and marks in
// named each Spec name its Fake cell gives.
func checkBoundaryRow(line int, row string, listed []listedSpec, tracked []string, named map[string]bool) []lint.Finding {
	var findings []lint.Finding
	report := func(format string, args ...any) {
		findings = append(findings, lint.Finding{Path: offlineBoundaries, Line: line, Message: fmt.Sprintf(format, args...)})
	}
	cells := strings.Split(strings.Trim(row, "| "), " | ")
	if len(cells) != 6 {
		report("row %s has %d cells, expected 6", cells[0], len(cells))
		return findings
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
	return findings
}

// specIndex holds what the fakes tree declares: each string constant and
// each fake.Spec literal by its qualified name, and fakes/world's list.
type specIndex struct {
	module, specPkg string
	consts          map[string]string
	specs           map[string]declaredSpec
	world           []ast.Expr
	worldImports    map[string]string
	worldFile       string
}

type declaredSpec struct {
	pkg     string
	imports map[string]string
	lit     *ast.CompositeLit
}

// listedSpecNames reads each fake.Spec that fakes/world's fakes var lists
// and resolves its Name, with a finding for each Name it can't resolve.
func listedSpecNames(repo *lint.Repo) ([]listedSpec, []lint.Finding, error) {
	module, err := modulePath(repo)
	if err != nil {
		return nil, nil, err
	}
	files, err := repo.GoSyntax()
	if err != nil {
		return nil, nil, err
	}
	idx := specIndex{module: module, specPkg: path.Join(module, fakesTree, "fake"), consts: map[string]string{}, specs: map[string]declaredSpec{}}
	for _, f := range files {
		if inTree(path.Dir(f.Path), fakesTree) && !strings.HasSuffix(f.Path, "_test.go") {
			idx.add(f)
		}
	}
	var listed []listedSpec
	var findings []lint.Finding
	for _, elt := range idx.world {
		at := lint.Finding{Path: idx.worldFile, Line: repo.Fset.Position(elt.Pos()).Line}
		pkg, name, _ := qualifiedName(idx.worldImports, elt)
		specName, ok := idx.name(idx.specs[pkg+"."+name])
		if !ok {
			at.Message = "the Name of " + strings.TrimPrefix(pkg, module+"/") + "." + name + " is not a string literal or constant"
			findings = append(findings, at)
			continue
		}
		listed = append(listed, listedSpec{name: specName, at: at})
	}
	return listed, findings, nil
}

func (idx *specIndex) add(f lint.GoFile) {
	pkg := path.Join(idx.module, path.Dir(f.Path))
	imports := importNames(f)
	for _, decl := range f.Syntax.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST && gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			vs, _ := spec.(*ast.ValueSpec)
			for i, name := range vs.Names[:min(len(vs.Names), len(vs.Values))] {
				idx.addValue(f.Path, pkg, imports, gen.Tok, name.Name, vs.Values[i])
			}
		}
	}
}

func (idx *specIndex) addValue(file, pkg string, imports map[string]string, tok token.Token, name string, value ast.Expr) {
	switch lit := value.(type) {
	case *ast.BasicLit:
		if s, err := strconv.Unquote(lit.Value); tok == token.CONST && lit.Kind == token.STRING && err == nil {
			idx.consts[pkg+"."+name] = s
		}
	case *ast.CompositeLit:
		if p, n, ok := qualifiedName(imports, lit.Type); ok && p == idx.specPkg && n == "Spec" {
			idx.specs[pkg+"."+name] = declaredSpec{pkg: pkg, imports: imports, lit: lit}
		}
		if path.Dir(file) == worldTree && name == "fakes" {
			idx.world, idx.worldImports, idx.worldFile = lit.Elts, imports, file
		}
	}
}

// name resolves s's Name field: a string literal, a constant of its package
// or of an import, or string() of one.
func (idx *specIndex) name(s declaredSpec) (string, bool) {
	if s.lit == nil {
		return "", false
	}
	for _, elt := range s.lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Name" {
				return idx.resolve(s, kv.Value)
			}
		}
	}
	return "", false
}

func (idx *specIndex) resolve(s declaredSpec, e ast.Expr) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		v, err := strconv.Unquote(e.Value)
		return v, e.Kind == token.STRING && err == nil
	case *ast.Ident:
		v, ok := idx.consts[s.pkg+"."+e.Name]
		return v, ok
	case *ast.SelectorExpr:
		p, n, ok := qualifiedName(s.imports, e)
		v, found := idx.consts[p+"."+n]
		return v, ok && found
	case *ast.CallExpr:
		if fun, ok := e.Fun.(*ast.Ident); ok && fun.Name == "string" && len(e.Args) == 1 {
			return idx.resolve(s, e.Args[0])
		}
	}
	return "", false
}
