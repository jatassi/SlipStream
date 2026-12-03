package rules

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
)

func init() {
	lint.Register(lint.Rule{
		Name:  "problem-title",
		Doc:   "a problem title of one sentence ends without a period, and a title of more ends each sentence with one",
		Check: checkProblemTitle,
	})
}

// problemConstructors are the internal/api functions whose third argument
// is the problem's title.
var problemConstructors = []string{"NewCode", "NewCarrying", "NewCarryingMembers", "NewWaiting"}

// titleSentenceBreak is a stop, a space and a capital: where one sentence of
// a title ends and the next starts.
var titleSentenceBreak = regexp.MustCompile(`[.!?]\s+\p{Lu}`)

func checkProblemTitle(repo *lint.Repo) ([]lint.Finding, error) {
	module, err := modulePath(repo)
	if err != nil {
		return nil, err
	}
	files, err := productFiles(repo)
	if err != nil {
		return nil, err
	}
	var findings []lint.Finding
	for _, f := range files {
		api := importName(f.Syntax, module+"/internal/api")
		local := f.Syntax.Name.Name == "api" && strings.HasPrefix(f.Path, "internal/api/")
		ast.Inspect(f.Syntax, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 3 || !callsProblemConstructor(call.Fun, api, local) {
				return true
			}
			lit, ok := call.Args[2].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			title, _ := strconv.Unquote(lit.Value)
			if msg := titlePunctuation(title); msg != "" {
				findings = append(findings, lint.Finding{Path: f.Path, Line: repo.Fset.Position(lit.Pos()).Line, Message: msg})
			}
			return true
		})
	}
	return findings, nil
}

// callsProblemConstructor is whether fun names a problem constructor: as
// api.Name from another package, or bare inside internal/api, either with
// type arguments or without.
func callsProblemConstructor(fun ast.Expr, api string, local bool) bool {
	switch f := fun.(type) {
	case *ast.IndexExpr:
		return callsProblemConstructor(f.X, api, local)
	case *ast.IndexListExpr:
		return callsProblemConstructor(f.X, api, local)
	case *ast.Ident:
		return local && slices.Contains(problemConstructors, f.Name)
	case *ast.SelectorExpr:
		x, ok := f.X.(*ast.Ident)
		return ok && api != "" && x.Name == api && slices.Contains(problemConstructors, f.Sel.Name)
	}
	return false
}

func titlePunctuation(title string) string {
	title = strings.TrimSpace(title)
	several := titleSentenceBreak.MatchString(title)
	switch {
	case !several && strings.HasSuffix(title, "."):
		return "a problem title of one sentence ends without a period. Drop it"
	case several && !strings.HasSuffix(title, "."):
		return "a problem title of two or more sentences ends each with a period. Add one"
	}
	return ""
}
