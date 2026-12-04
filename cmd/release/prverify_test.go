package main

import (
	"fmt"
	"testing"
)

func TestVerifySection(t *testing.T) {
	const template = "## Summary\n\nA sketch.\n\n## Verify\n\n<!-- Paste the verify run's summary.md here.\nOr write \"No observable change: <why>\". -->\n%s\n## Feature map\n\nNone\n"
	for _, c := range []struct {
		name   string
		verify string
		body   string
		ok     bool
	}{
		{name: "a pasted summary", verify: "# Run k3v9x2qa\n\n- Build: v0.1.0\n\n## Steps\n\n| n |\n", ok: true},
		{name: "a summary in a fence", verify: "```markdown\n# Run k3v9x2qa\n```\n", ok: true},
		{name: "no change with why", verify: "No observable change: the CI plan only.\n", ok: true},
		{name: "no change with why after a period", verify: "No observable change. Only the workflow moved.\n", ok: true},
		{name: "no change without why", verify: "No observable change.\n", ok: false},
		{name: "only the template's comment", verify: "", ok: false},
		{name: "free text", verify: "Doc only.\n", ok: false},
		{name: "a summary in another section", body: "## Summary\n\n# Run k3v9x2qa\n\n## Verify\n\n## Feature map\n", ok: false},
		{name: "no Verify section", body: "## Summary\n\nNo observable change: docs.\n", ok: false},
		{name: "CRLF line ends", body: "## Verify\r\n\r\nNo observable change: docs.\r\n", ok: true},
	} {
		body := c.body
		if body == "" {
			body = fmt.Sprintf(template, c.verify)
		}
		if err := verifySection(body); (err == nil) != c.ok {
			t.Errorf("%s: verifySection = %v, want ok %t", c.name, err, c.ok)
		}
	}
}
