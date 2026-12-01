package rules

import (
	"regexp"
	"strings"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
)

func init() {
	lint.Register(lint.Rule{
		Name:  "density-retired",
		Doc:   "the web app names no density, since the kit's device replaced the Console and Touch densities (ADR 0034); a layout that differs on a phone takes the phone: variant or useShell()",
		Check: checkDensityRetired,
	})
}

var densityName = regexp.MustCompile(`data-\[density=|data-density\b|\bDensityContext\b|\bportal-density\b`)

func checkDensityRetired(repo *lint.Repo) ([]lint.Finding, error) {
	files, err := repo.Files()
	if err != nil {
		return nil, err
	}
	var findings []lint.Finding
	for _, f := range files {
		if !strings.HasPrefix(f, "web/") || !isTypeScript(f) && !strings.HasSuffix(f, ".css") {
			continue
		}
		src, err := repo.Read(f)
		if err != nil {
			return nil, err
		}
		for _, m := range densityName.FindAllIndex(src, -1) {
			findings = append(findings, lint.Finding{
				Path:    f,
				Line:    1 + strings.Count(string(src[:m[0]]), "\n"),
				Message: "density retired with the kit; use the phone: variant or useShell()",
			})
		}
	}
	return findings, nil
}
