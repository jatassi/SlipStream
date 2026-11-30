// Package semver parses and orders SemVer 2.0 versions. It imports the
// standard library only, so the updater's leaves can use it.
package semver

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Version is a SemVer 2.0 version without the v. The zero Version is never
// returned by Parse.
type Version struct {
	major, minor, patch uint64
	pre                 []ident
}

// ident is one dot-separated pre-release identifier: numeric when s is
// empty, alphanumeric otherwise.
type ident struct {
	n uint64
	s string
}

func (a ident) compare(b ident) int {
	switch {
	case a.s == "" && b.s == "":
		return cmp.Compare(a.n, b.n)
	case a.s == "":
		return -1
	case b.s == "":
		return 1
	}
	return strings.Compare(a.s, b.s)
}

func (a ident) String() string {
	if a.s == "" {
		return strconv.FormatUint(a.n, 10)
	}
	return a.s
}

// Parse reads a SemVer 2.0 version, with or without one leading v. Build
// metadata after a + is checked and dropped, since it doesn't change
// precedence.
func Parse(s string) (Version, error) {
	v, err := parse(strings.TrimPrefix(s, "v"))
	if err != nil {
		return Version{}, fmt.Errorf("version %q: %w", s, err)
	}
	return v, nil
}

func parse(s string) (Version, error) {
	s, build, hasBuild := strings.Cut(s, "+")
	if hasBuild {
		if _, err := idents(build, false); err != nil {
			return Version{}, fmt.Errorf("build metadata: %w", err)
		}
	}
	core, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, errors.New("want major.minor.patch")
	}
	var nums [3]uint64
	for i, p := range parts {
		n, err := number(p)
		if err != nil {
			return Version{}, err
		}
		nums[i] = n
	}
	v := Version{major: nums[0], minor: nums[1], patch: nums[2]}
	if hasPre {
		ids, err := idents(pre, true)
		if err != nil {
			return Version{}, fmt.Errorf("pre-release: %w", err)
		}
		v.pre = ids
	}
	if v.major == 0 && v.minor == 0 && v.patch == 0 && v.pre == nil {
		return Version{}, errors.New("0.0.0 isn't a version")
	}
	return v, nil
}

// number is a numeric identifier: digits with no leading zero.
func number(p string) (uint64, error) {
	if p == "" || strings.Trim(p, "0123456789") != "" {
		return 0, fmt.Errorf("%q isn't a number", p)
	}
	if len(p) > 1 && p[0] == '0' {
		return 0, fmt.Errorf("%q has a leading zero", p)
	}
	n, err := strconv.ParseUint(p, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is too large", p)
	}
	return n, nil
}

// idents splits s at dots into identifiers of ASCII letters, digits and
// hyphens. A pre-release identifier of digits alone is numeric and takes
// no leading zero.
func idents(s string, pre bool) ([]ident, error) {
	var ids []ident
	for p := range strings.SplitSeq(s, ".") {
		if p == "" {
			return nil, errors.New("an empty identifier")
		}
		if strings.Trim(p, "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-") != "" {
			return nil, fmt.Errorf("%q has a character other than a letter, digit or hyphen", p)
		}
		if !pre || strings.Trim(p, "0123456789") != "" {
			ids = append(ids, ident{s: p})
			continue
		}
		n, err := number(p)
		if err != nil {
			return nil, err
		}
		ids = append(ids, ident{n: n})
	}
	return ids, nil
}

// MustParse is Parse for a version the program itself names.
func MustParse(s string) Version {
	v, err := Parse(s)
	if err != nil {
		panic("semver: " + err.Error())
	}
	return v
}

// Compare is SemVer 2.0 precedence: -1, 0 or +1 as v is below, equal to or
// above w.
func (v Version) Compare(w Version) int {
	if c := cmp.Or(cmp.Compare(v.major, w.major), cmp.Compare(v.minor, w.minor), cmp.Compare(v.patch, w.patch)); c != 0 {
		return c
	}
	switch {
	case v.pre == nil && w.pre == nil:
		return 0
	case v.pre == nil:
		return 1
	case w.pre == nil:
		return -1
	}
	for i := range min(len(v.pre), len(w.pre)) {
		if c := v.pre[i].compare(w.pre[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(v.pre), len(w.pre))
}

func (v Version) Less(w Version) bool { return v.Compare(w) < 0 }

// Pre is whether v has a pre-release part, such as -beta.2.
func (v Version) Pre() bool { return v.pre != nil }

// String is v without the v, such as 2.5.1-beta.2.
func (v Version) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d.%d.%d", v.major, v.minor, v.patch)
	sep := "-"
	for _, id := range v.pre {
		b.WriteString(sep + id.String())
		sep = "."
	}
	return b.String()
}

// Tag is the release tag that names v, such as v2.5.1-beta.2.
func (v Version) Tag() string { return "v" + v.String() }

func (v Version) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

func (v *Version) UnmarshalText(b []byte) error {
	w, err := Parse(string(b))
	if err != nil {
		return err
	}
	*v = w
	return nil
}

// Release is the version a build stamp names when the stamp is a clean
// tag: vX.Y.Z or vX.Y.Z-<dot-separated identifiers>, the grammar
// pack.ParseTag uses. A bare commit, a git describe distance
// (v2.5.0-3-g<sha>) or "dev" is ok false: a development build.
func Release(stamp string) (Version, bool) {
	rest, tagged := strings.CutPrefix(stamp, "v")
	if !tagged || strings.Contains(rest, "+") {
		return Version{}, false
	}
	if _, pre, _ := strings.Cut(rest, "-"); strings.Contains(pre, "-") {
		return Version{}, false
	}
	v, err := parse(rest)
	return v, err == nil
}
