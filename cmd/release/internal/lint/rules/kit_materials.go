package rules

import (
	"regexp"
	"strings"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
)

func init() {
	lint.Register(lint.Rule{
		Name:  "kit-materials",
		Doc:   "the web app sets no data-role of its own, since the kit gives a surface its material from data-role and its components set it (ADR 0034); name SlipStream's own attribute after what it holds. The kit's guide lets an app set data-role=\"panel\" or data-role=\"float\" on its own surface, and a stylesheet select the phone bars by the roles PhoneShell gives them",
		Check: checkKitMaterials,
	})
}

var (
	materialAttribute = regexp.MustCompile(`data-role(?:[^\w-]|$)|dataset(?:\.role\b|\["role"\])`)
	ownMaterial       = regexp.MustCompile(`^data-role="(?:panel|float)"`)
	phoneBar          = regexp.MustCompile(`^data-role="m-(?:topbar|tabbar)"\]`)
)

func checkKitMaterials(repo *lint.Repo) ([]lint.Finding, error) {
	files, err := repo.Files()
	if err != nil {
		return nil, err
	}
	var findings []lint.Finding
	for _, f := range files {
		if !strings.HasPrefix(f, "web/src/") || !isTypeScript(f) && !strings.HasSuffix(f, ".css") {
			continue
		}
		src, err := repo.Read(f)
		if err != nil {
			return nil, err
		}
		for _, m := range materialAttribute.FindAllIndex(src, -1) {
			if ownMaterial.Match(src[m[0]:]) || strings.HasSuffix(f, ".css") && phoneBar.Match(src[m[0]:]) {
				continue
			}
			findings = append(findings, lint.Finding{
				Path:    f,
				Line:    1 + strings.Count(string(src[:m[0]]), "\n"),
				Message: "data-role is the kit's material attribute; name this attribute after what it holds",
			})
		}
	}
	return findings, nil
}
