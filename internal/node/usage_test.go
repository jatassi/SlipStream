package node

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// startedByInstalls are the commands an install runs, which docs/install.md's
// Host commands table leaves out.
var startedByInstalls = []string{"run", "app", "launch run"}

var (
	flagName  = regexp.MustCompile(`--[a-z-]+`)
	columnGap = regexp.MustCompile(`\s{2,}`)
)

// hostCommand is one command's words, such as "config set", and the flags
// it takes besides --data-dir.
type hostCommand struct {
	words string
	flags []string
}

func TestInstallDocListsEveryHostCommand(t *testing.T) {
	doc, err := os.ReadFile("../../docs/install.md")
	if err != nil {
		t.Fatal(err)
	}
	documented := documentedCommands(string(doc))
	var listed []string
	for _, c := range usageCommands(usageText) {
		if slices.Contains(startedByInstalls, c.words) {
			continue
		}
		listed = append(listed, c.words)
		i := slices.IndexFunc(documented, func(d hostCommand) bool { return d.words == c.words })
		if i < 0 {
			t.Errorf("docs/install.md's Host commands table has no row for slipstream %s", c.words)
			continue
		}
		if got := documented[i].flags; !slices.Equal(got, c.flags) {
			t.Errorf("docs/install.md's row for slipstream %s names flags %v, usage names %v", c.words, got, c.flags)
		}
	}
	for _, d := range documented {
		if !slices.Contains(listed, d.words) {
			t.Errorf("docs/install.md's Host commands table lists slipstream %s, which usage doesn't", d.words)
		}
	}
}

// usageCommands reads each command of the usage text: a line indented two
// spaces starts one, its words ending at the first flag or column gap, and a
// line indented less than the description column continues its synopsis.
// Of install|uninstall it keeps the first.
func usageCommands(text string) []hostCommand {
	var out []hostCommand
	for line := range strings.Lines(text) {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		switch {
		case indent == 2:
			synopsis := columnGap.Split(strings.TrimSpace(line), 2)[0]
			out = append(out, hostCommand{words: commandWords(strings.Fields(synopsis))})
			fallthrough
		case indent > 2 && indent < 20 && len(out) > 0:
			last := &out[len(out)-1]
			for _, f := range flagName.FindAllString(line, -1) {
				if f != "--data-dir" && !slices.Contains(last.flags, f) {
					last.flags = append(last.flags, f)
				}
			}
		}
	}
	for i := range out {
		slices.Sort(out[i].flags)
	}
	return out
}

// documentedCommands reads the Command cell of each Host commands row.
func documentedCommands(doc string) []hostCommand {
	_, table, _ := strings.Cut(doc, "## Host commands")
	table, _, _ = strings.Cut(table, "\n\n## ")
	var out []hostCommand
	for line := range strings.Lines(table) {
		cell, ok := strings.CutPrefix(line, "| `slipstream ")
		if !ok {
			continue
		}
		cell, _, _ = strings.Cut(cell, "`")
		c := hostCommand{words: commandWords(strings.Fields(cell)), flags: flagName.FindAllString(cell, -1)}
		slices.Sort(c.flags)
		out = append(out, c)
	}
	return out
}

// commandWords joins the leading words of fields, up to the first flag,
// placeholder or option group.
func commandWords(fields []string) string {
	var words []string
	for _, f := range fields {
		if strings.ContainsAny(f[:1], "[<-") {
			break
		}
		first, _, _ := strings.Cut(f, "|")
		words = append(words, first)
	}
	return strings.Join(words, " ")
}
