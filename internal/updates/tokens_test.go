package updates

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/install"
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
