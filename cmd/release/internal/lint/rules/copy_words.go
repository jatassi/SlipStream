package rules

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
)

func init() {
	lint.Register(lint.Rule{
		Name:  "copy-words",
		Doc:   "string literals and doc tags in product code use none of the words, phrases and marks web/lint/copy-words.json bans",
		Check: checkCopyWords,
	})
}

const copyWordsList = "web/lint/copy-words.json"

// quotesThirdParty lists, per file, the strings that are another program's
// own text, which SlipStream matches or replays word for word.
var quotesThirdParty = map[string][]string{
	"conformance/subsource/subsource.go": {"The provided API key is invalid or inactive"},
	"internal/certificates/acme.go":      {"could not determine solvers"},
	"internal/converting/classify.go": {
		"There is not enough space on the disk", "Invalid data found when processing input",
		"Cannot load libcuda", "Cannot load nvcuda.dll", "Could not dynamically load CUDA", "Could not open encoder",
	},
	"internal/converting/pipeline/check.go": {
		"There is not enough space on the disk", "Invalid data found when processing input",
		"Cannot load libcuda", "Cannot load nvcuda.dll", "Could not dynamically load CUDA", "Could not open encoder",
	},
	"internal/ports/beyondhd/beyondhd.go": {"invalid api key"},
	"internal/ports/internal/gazelle/base.go": {
		"You do not have any freeleech tokens left.", "You do not have enough freeleech tokens", "You cannot use tokens here",
	},
	"internal/ports/passthepopcorn/parser.go":     {"We are not a TV indexer"},
	"internal/ports/speedcd/speedcd.go":           {"Wrong Captcha!"},
	"internal/ports/torrentbytes/torrentbytes.go": {"Log in!"},
	"internal/providers/omdb/omdb.go": {
		"Request limit reached!", "Invalid API key!", "Movie not found!", "Series or season not found!",
	},
	"internal/providers/tmdb/tmdb.go":               {"This product uses the TMDB API but is not endorsed or certified by TMDB."},
	"internal/searching/challenge.go":               {"<title>Just a moment...</title>", "<title>Attention Required! | Cloudflare</title>"},
	"internal/torrent/clients/rtorrent/rtorrent.go": {"Could not find info-hash.", "invalid parameters: info-hash not found"},
	"internal/torrent/unit3d/unit3d.go":             {"You last announced %d s ago. Please respect the min interval."},
}

type bannedCopy struct {
	Name          string `json:"name"`
	Pattern       string `json:"pattern"`
	Alone         bool   `json:"alone"`
	CaseSensitive bool   `json:"caseSensitive"`
	// Except are names, such as Let's Encrypt, that hold the banned words.
	Except []string `json:"except"`
	re     *regexp.Regexp
	whole  *regexp.Regexp
}

func (b bannedCopy) in(s string) bool {
	for _, name := range b.Except {
		s = strings.ReplaceAll(s, name, "")
	}
	return b.re.MatchString(s) && (!b.Alone || !b.whole.MatchString(strings.TrimSpace(s)))
}

func loadBannedCopy(repo *lint.Repo, list string) ([]bannedCopy, error) {
	src, err := repo.Read(list)
	if err != nil {
		return nil, err
	}
	var words []bannedCopy
	if err := json.Unmarshal(src, &words); err != nil {
		return nil, fmt.Errorf("%s: %w", list, err)
	}
	for i := range words {
		flags := "(?i)"
		if words[i].CaseSensitive {
			flags = ""
		}
		if words[i].re, err = regexp.Compile(flags + words[i].Pattern); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", list, words[i].Name, err)
		}
		words[i].whole = regexp.MustCompile(flags + "^(?:" + words[i].Pattern + ")$")
	}
	return words, nil
}

func checkCopyWords(repo *lint.Repo) ([]lint.Finding, error) {
	words, err := loadBannedCopy(repo, copyWordsList)
	if err != nil {
		return nil, err
	}
	files, err := productFiles(repo)
	if err != nil {
		return nil, err
	}
	var findings []lint.Finding
	for _, f := range files {
		if ast.IsGenerated(f.Syntax) {
			continue
		}
		for _, lit := range copyLiterals(f.Syntax, quotesThirdParty[f.Path]) {
			if isKey(lit.text) {
				continue
			}
			for _, w := range words {
				if w.in(lit.text) {
					findings = append(findings, lint.Finding{
						Path:    f.Path,
						Line:    repo.Fset.Position(lit.pos).Line,
						Message: fmt.Sprintf("%q is banned in user-facing strings. Rewrite it in plain words", w.Name),
					})
				}
			}
		}
	}
	return findings, nil
}

type copyLiteral struct {
	text string
	pos  token.Pos
}

func copyLiterals(file *ast.File, quoted []string) []copyLiteral {
	tags := map[*ast.BasicLit]bool{}
	var lits []copyLiteral
	ast.Inspect(file, func(n ast.Node) bool {
		lits = appendCopyLiteral(lits, tags, n)
		return true
	})
	return slices.DeleteFunc(lits, func(lit copyLiteral) bool { return slices.Contains(quoted, lit.text) })
}

func appendCopyLiteral(lits []copyLiteral, tags map[*ast.BasicLit]bool, n ast.Node) []copyLiteral {
	switch n := n.(type) {
	case *ast.Field:
		if n.Tag == nil {
			return lits
		}
		tags[n.Tag] = true
		tag, _ := strconv.Unquote(n.Tag.Value)
		if doc := reflect.StructTag(tag).Get("doc"); doc != "" {
			return append(lits, copyLiteral{doc, n.Tag.Pos()})
		}
	case *ast.BasicLit:
		if n.Kind == token.STRING && !tags[n] {
			s, _ := strconv.Unquote(n.Value)
			return append(lits, copyLiteral{s, n.Pos()})
		}
	}
	return lits
}
