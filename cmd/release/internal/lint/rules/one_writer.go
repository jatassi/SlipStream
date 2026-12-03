package rules

import (
	"go/ast"
	"path"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
)

func init() {
	lint.Register(lint.Rule{
		Name:  "one-writer",
		Doc:   "each name in the one-writer table is used only in the files or functions that own it, so the rows, rules and states it reaches have one writer (ADR 0025, ADR 0028, ADR 0035)",
		Check: checkOneWriter,
	})
}

// owned is a name in dir's package, or in a query package below it, that
// only sites use: "file.go" for any use in that file, "file.go:fn" for a
// use inside fn. A literal name counts only where a composite literal
// with fields builds it, so its type still names returns and receivers.
type owned struct {
	dir     string
	name    string
	literal bool
	sites   []string
	instead string
}

var oneWriter = []owned{
	{dir: "internal/grabs", name: "afterFailure", sites: []string{"failures.go:ruleOf"}, instead: "read a Code's rule with ruleOf"},
	{dir: "internal/grabs", name: "decisionIn", literal: true, sites: []string{"decidein.go:runInput", "decidein.go:rssInput", "waits.go:waitInput"}, instead: "build it with runInput, rssInput, waitInput or rerunInput"},
	{dir: "internal/grabs", name: "PutDue", sites: []string{"queue.go"}, instead: "queue the row through land"},
	{dir: "internal/grabs", name: "InsertDueItem", sites: []string{"queue.go"}, instead: "queue the row through land"},
	{dir: "internal/grabs", name: "DeleteDueItems", sites: []string{"queue.go", "lines.go"}, instead: "queue the row through land"},
	{dir: "internal/grabs", name: "UnqueueDue", sites: []string{"lines.go"}, instead: "start the run through startRun"},
	{dir: "internal/grabs", name: "PaceDue", sites: []string{"finish.go"}, instead: "pace the row through finishRun"},
	{dir: "internal/grabs", name: "CancelLane", sites: []string{"cancelqueue.go"}, instead: "cancel through CancelQueued"},
	{dir: "internal/grabs", name: "DeleteLaneItems", sites: []string{"cancelqueue.go"}, instead: "cancel through CancelQueued"},
	{dir: "internal/grabs", name: "InsertBacklogDue", sites: []string{"backlog.go"}, instead: "leave Backlog search's rows to Backlog search"},
	{dir: "internal/grabs", name: "RefreshDueOrder", sites: []string{"backlog.go"}, instead: "leave Backlog search's rows to Backlog search"},
	{dir: "internal/grabs", name: "QueueBacklogDue", sites: []string{"backlog.go"}, instead: "leave Backlog search's rows to Backlog search"},
	{dir: "internal/grabs", name: "DeleteIdleDue", sites: []string{"backlog.go"}, instead: "leave Backlog search's rows to Backlog search"},
	{dir: "internal/subtitles", name: "stateOf", sites: []string{"state.go:Outcome", "manual.go:fileView"}, instead: "read a want's State through Outcome"},
	{dir: "internal/certificates", name: "PutState", sites: []string{"store.go"}, instead: "leave certificates_state to the Certificate renewal task"},
	{dir: "internal/certificates", name: "DeleteState", sites: []string{"forget.go"}, instead: "leave certificates_state to the Certificate renewal task"},
	{dir: "internal/relaying", name: "SetServed", sites: []string{"mover.go"}, instead: "leave relaying_served to the mover"},
}

// checkOneWriter reads non-test, non-generated files only: tests set up
// rows directly, and sqlc declares every query.
func checkOneWriter(repo *lint.Repo) ([]lint.Finding, error) {
	files, err := repo.GoSyntax()
	if err != nil {
		return nil, err
	}
	var findings []lint.Finding
	seen := make([]bool, len(oneWriter))
	for _, f := range files {
		if strings.HasSuffix(f.Path, "_test.go") || ast.IsGenerated(f.Syntax) {
			continue
		}
		for i, o := range oneWriter {
			if !inTree(path.Dir(f.Path), o.dir) {
				continue
			}
			for _, u := range usesOf(f.Syntax, o) {
				seen[i] = true
				if !o.owns(f.Path, u.fn) {
					findings = append(findings, lint.Finding{Path: f.Path, Line: repo.Fset.Position(u.pos.Pos()).Line, Message: o.name + " used outside " + strings.Join(o.sites, ", ") + "; " + o.instead})
				}
			}
		}
	}
	for i, o := range oneWriter {
		if !seen[i] {
			findings = append(findings, lint.Finding{Path: o.dir, Line: 1, Message: o.name + " is used nowhere; update the one-writer table"})
		}
	}
	return findings, nil
}

type use struct {
	pos ast.Node
	fn  string
}

// usesOf is every use of o.name in f with the function it's in, "" at
// the top level. Declaring the name isn't a use.
func usesOf(f *ast.File, o owned) []use {
	var out []use
	for _, d := range f.Decls {
		fn, declared := "", declaredIn(d)
		if fd, ok := d.(*ast.FuncDecl); ok {
			fn = fd.Name.Name
		}
		ast.Inspect(d, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				if id, ok := n.Type.(*ast.Ident); ok && o.literal && id.Name == o.name && len(n.Elts) > 0 {
					out = append(out, use{n, fn})
				}
			case *ast.Ident:
				if !o.literal && n.Name == o.name && !declared[n] {
					out = append(out, use{n, fn})
				}
			}
			return true
		})
	}
	return out
}

// declaredIn is every name d declares: its function, types, values and
// fields.
func declaredIn(d ast.Decl) map[*ast.Ident]bool {
	declared := map[*ast.Ident]bool{}
	ast.Inspect(d, func(n ast.Node) bool {
		var names []*ast.Ident
		switch n := n.(type) {
		case *ast.FuncDecl:
			names = []*ast.Ident{n.Name}
		case *ast.TypeSpec:
			names = []*ast.Ident{n.Name}
		case *ast.ValueSpec:
			names = n.Names
		case *ast.Field:
			names = n.Names
		}
		for _, id := range names {
			declared[id] = true
		}
		return true
	})
	return declared
}

func (o owned) owns(file, fn string) bool {
	if path.Dir(file) != o.dir {
		return false
	}
	base := path.Base(file)
	return slices.Contains(o.sites, base) || slices.Contains(o.sites, base+":"+fn)
}
