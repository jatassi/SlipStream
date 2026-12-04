package surface_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/node/surface"
)

var update = flag.Bool("update", false, "rewrite the committed openapi.json")

// committed is where the web build's Orval config reads the document.
var committed = filepath.Join("..", "..", "..", "web", "openapi.json")

func TestDocument(t *testing.T) {
	got := surface.Document()
	if !bytes.Equal(got, surface.Document()) {
		t.Fatal("Document() rendered different bytes on a second call")
	}
	if *update {
		if err := os.WriteFile(committed, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(committed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("openapi.json is stale; run go test ./internal/node/surface -run TestDocument -update\n%s", lineDiff(string(want), string(got)))
	}
}

type property struct {
	Description string     `json:"description"`
	Nullable    bool       `json:"nullable"`
	Type        any        `json:"type"`
	AnyOf       []property `json:"anyOf"`
}

func (p property) acceptsNull() bool {
	if p.Nullable || p.Type == "null" {
		return true
	}
	if types, ok := p.Type.([]any); ok && slices.Contains(types, any("null")) {
		return true
	}
	return slices.ContainsFunc(p.AnyOf, property.acceptsNull)
}

// mayBeNull matches how a response member documents a null value; a
// request's "null resets" doesn't match.
var mayBeNull = regexp.MustCompile(`(^|; )null (unless|before|while|for|when)\b`)

// A pointer to a struct reads as never null in the document unless it is an
// api.Nullable, so the web types would promise a value the body omits.
func TestAMemberDocumentedAsNullAcceptsNull(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Properties map[string]property `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(surface.Document(), &doc); err != nil {
		t.Fatal(err)
	}
	for name, schema := range doc.Components.Schemas {
		for member, p := range schema.Properties {
			if mayBeNull.MatchString(p.Description) && !p.acceptsNull() {
				t.Errorf("%s.%s says %q but its schema refuses null; make it an api.Nullable", name, member, p.Description)
			}
		}
	}
}

// lineDiff lists the lines only in want with - and only in got with +, in
// order, from the longest common subsequence of the lines between their
// common prefix and suffix. Past maxCells it lists the first lines of each
// side's differing span instead.
func lineDiff(want, got string) string {
	a, b := strings.Split(want, "\n"), strings.Split(got, "\n")
	start := 0
	for start < len(a) && start < len(b) && a[start] == b[start] {
		start++
	}
	ea, eb := len(a), len(b)
	for ea > start && eb > start && a[ea-1] == b[eb-1] {
		ea, eb = ea-1, eb-1
	}
	a, b = a[start:ea], b[start:eb]
	const maxCells = 4 << 20
	if (len(a)+1)*(len(b)+1) > maxCells {
		return firstLines(a, b, start)
	}
	return lcsDiff(a, b, start)
}

// firstLines lists the first lines of a and of b, numbered from start.
func firstLines(a, b []string, start int) string {
	const shown = 20
	var out strings.Builder
	for i := range min(len(a), shown) {
		fmt.Fprintf(&out, "-%d: %s\n", start+i+1, a[i])
	}
	for j := range min(len(b), shown) {
		fmt.Fprintf(&out, "+%d: %s\n", start+j+1, b[j])
	}
	fmt.Fprintf(&out, "(%d lines removed and %d added; the first %d of each are shown)\n", len(a), len(b), shown)
	return out.String()
}

// lcsDiff lists a's and b's lines outside their longest common
// subsequence, numbered from start.
func lcsDiff(a, b []string, start int) string {
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out strings.Builder
	i, j := 0, 0
	for i < len(a) || j < len(b) {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			i, j = i+1, j+1
		case j < len(b) && (i == len(a) || lcs[i][j+1] >= lcs[i+1][j]):
			fmt.Fprintf(&out, "+%d: %s\n", start+j+1, b[j])
			j++
		default:
			fmt.Fprintf(&out, "-%d: %s\n", start+i+1, a[i])
			i++
		}
	}
	return out.String()
}
