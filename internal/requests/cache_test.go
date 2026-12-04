package requests

import (
	"strings"
	"testing"
	"unicode"
)

// normalized is idempotent, and blind to ASCII case and to where and how
// much space separates the words.
func FuzzNormalized(f *testing.F) {
	for _, q := range []string{"sal", "  Salt  Road ", "SALT\troad", "the tin signal", ""} {
		f.Add(q)
	}
	f.Fuzz(func(t *testing.T, q string) {
		n := normalized(q)
		swapped := strings.Map(func(r rune) rune {
			switch {
			case r > unicode.MaxASCII:
				return r
			case unicode.IsUpper(r):
				return unicode.ToLower(r)
			}
			return unicode.ToUpper(r)
		}, q)
		spaced := " \t" + strings.Join(strings.Fields(q), "  \n ") + "   "
		if normalized(n) != n || normalized(swapped) != n || normalized(spaced) != n || n != strings.TrimSpace(n) || strings.Contains(n, "  ") {
			t.Errorf("normalized(%q) = %q, normalized of itself %q, of its ASCII case swapped %q, of it spaced out %q; want all the same, trimmed, single-spaced", q, n, normalized(n), normalized(swapped), normalized(spaced))
		}
	})
}
