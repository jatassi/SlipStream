package rules

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

const releaseKeysFile = "internal/updates/keys.go"

func init() {
	lint.Register(lint.Rule{
		Name:  "release-keys",
		Doc:   "every key in a release tag's " + releaseKeysFile + " is still there at HEAD, because a Node checks a release's signature only with the keys built into it (spec #182)",
		Check: checkReleaseKeys,
	})
}

func checkReleaseKeys(repo *lint.Repo) ([]lint.Finding, error) {
	out, err := repo.Git("tag", "--merged", "HEAD", "--list", "v*")
	if err != nil {
		return nil, err
	}
	var tags []semver.Version
	for tag := range strings.FieldsSeq(string(out)) {
		if v, ok := semver.Release(tag); ok {
			tags = append(tags, v)
		}
	}
	slices.SortFunc(tags, semver.Version.Compare)
	src, err := repo.Read(releaseKeysFile)
	if err != nil {
		return nil, err
	}
	head, err := releaseKeyIDs(src)
	if err != nil {
		return nil, err
	}
	shipped := map[manifest.KeyID]string{}
	var order []manifest.KeyID
	for _, v := range tags {
		tag := v.Tag()
		src, err := repo.Git("show", tag+":"+releaseKeysFile)
		if err != nil {
			return nil, err
		}
		ids, err := releaseKeyIDs(src)
		if err != nil {
			return nil, fmt.Errorf("%s at %s: %w", releaseKeysFile, tag, err)
		}
		for _, id := range ids {
			if _, seen := shipped[id]; !seen {
				shipped[id], order = tag, append(order, id)
			}
		}
	}
	var findings []lint.Finding
	for _, id := range order {
		if !slices.Contains(head, id) {
			findings = append(findings, lint.Finding{
				Path:    releaseKeysFile,
				Line:    1,
				Message: fmt.Sprintf("release %s trusts key %X and HEAD doesn't. Put the key back in releaseKeys, which only grows.", shipped[id], id[:]),
			})
		}
	}
	return findings, nil
}

func releaseKeyIDs(src []byte) ([]manifest.KeyID, error) {
	f, err := parser.ParseFile(token.NewFileSet(), releaseKeysFile, src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	var ids []manifest.KeyID
	var keyErr error
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok || len(spec.Names) != 1 || spec.Names[0].Name != "releaseKeys" || len(spec.Values) != 1 {
			return true
		}
		list, ok := spec.Values[0].(*ast.CompositeLit)
		if !ok {
			return false
		}
		for _, e := range list.Elts {
			lit, ok := e.(*ast.BasicLit)
			if !ok {
				keyErr = fmt.Errorf("releaseKeys holds %T, and each key is a string literal", e)
				return false
			}
			line, err := strconv.Unquote(lit.Value)
			if err != nil {
				keyErr = err
				return false
			}
			k, err := manifest.ParseKey(line)
			if err != nil {
				keyErr = err
				return false
			}
			ids = append(ids, k.ID)
		}
		return false
	})
	return ids, keyErr
}
