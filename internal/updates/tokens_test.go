package updates

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/jatassi/slipstream/internal/install"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

// checkTokens is the IN list of column's CHECK in the migration.
func checkTokens(t *testing.T, column string) []string {
	t.Helper()
	sql, err := schemaFiles.ReadFile("schema/00001_updates.sql")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`CHECK \(` + column + ` IN \(([^)]*)\)\)`).FindSubmatch(sql)
	if m == nil {
		t.Fatalf("the migration has no CHECK on %s", column)
	}
	var out []string
	for tok := range strings.SplitSeq(string(m[1]), ",") {
		out = append(out, strings.Trim(strings.TrimSpace(tok), "'"))
	}
	slices.Sort(out)
	return out
}

func TestTheKindTokensMatchTheCheck(t *testing.T) {
	var want []string
	for _, k := range install.Kinds() {
		want = append(want, k.String())
	}
	slices.Sort(want)
	if got := checkTokens(t, "install_kind"); !slices.Equal(got, want) {
		t.Fatalf("install_kind allows %q, want install's kinds %q", got, want)
	}
}

func TestTheFailureTokensMatchTheProto(t *testing.T) {
	var want []string
	for n, name := range linkv1.UpdateFailure_name {
		if n != int32(linkv1.UpdateFailure_UPDATE_FAILURE_UNSPECIFIED) {
			want = append(want, strings.ToLower(strings.TrimPrefix(name, "UPDATE_FAILURE_")))
		}
	}
	slices.Sort(want)
	if got := checkTokens(t, "failure"); !slices.Equal(got, want) {
		t.Fatalf("failure allows %q, want the proto's failures %q", got, want)
	}
}

// TestTheFaultTokensMatchTheCheck pins one fault token per error the
// manifest's Verify answers, ErrBadVersion as bad_version.
func TestTheFaultTokensMatchTheCheck(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "manifest/manifest.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	ast.Inspect(f, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			for _, name := range spec.Names {
				if rest, ok := strings.CutPrefix(name.Name, "Err"); ok {
					want = append(want, snake(rest))
				}
			}
		}
		return true
	})
	slices.Sort(want)
	if got := checkTokens(t, "fault"); !slices.Equal(got, want) {
		t.Fatalf("fault allows %q, want one per manifest error %q", got, want)
	}
}

func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
