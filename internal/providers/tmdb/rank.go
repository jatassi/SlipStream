package tmdb

import (
	"cmp"
	"slices"
	"strings"
)

// LanguageRank orders TMDB's two-letter languages: the metadata
// language's, then English, then any other or none.
func LanguageRank(language string) func(string) int {
	iso, _, _ := strings.Cut(language, "-")
	order := []string{iso, "en"}
	return func(l string) int {
		if i := slices.Index(order, l); i >= 0 && l != "" {
			return i
		}
		return len(order)
	}
}

// Textless orders an image with no text first, then by rank.
func Textless(rank func(string) int) func(string) int {
	return func(l string) int {
		if l == "" {
			return 0
		}
		return 1 + rank(l)
	}
}

// Trailer is the official trailer first, in the best ranked language,
// the earliest published first; nil when TMDB links none.
func Trailer(vs []Video, rank func(string) int) *Video {
	unofficial := func(v Video) int {
		if v.Official {
			return 0
		}
		return 1
	}
	var first *Video
	for i, v := range vs {
		if v.Type != "Trailer" || v.Site == "" || v.Key == "" {
			continue
		}
		if first == nil || cmp.Or(cmp.Compare(unofficial(v), unofficial(*first)), cmp.Compare(rank(v.Language), rank(first.Language)),
			strings.Compare(v.PublishedAt, first.PublishedAt)) < 0 {
			first = &vs[i]
		}
	}
	return first
}

// Best is the file of the best ranked image, the highest voted next.
func Best(ims []Image, rank func(string) int) string {
	if len(ims) == 0 {
		return ""
	}
	return slices.MinFunc(ims, func(a, b Image) int {
		return cmp.Or(cmp.Compare(rank(a.Language), rank(b.Language)), cmp.Compare(b.VoteAverage, a.VoteAverage), cmp.Compare(b.VoteCount, a.VoteCount))
	}).FilePath
}
