package scenario

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// SearchFinds is whether a metadata fake's search for query finds name:
// query, ignoring case, at the start of one of name's words, as the
// Member portal's suggestions need.
func SearchFinds(name, query string) bool {
	name, query = strings.ToLower(name), strings.ToLower(query)
	for from := 0; from <= len(name); {
		i := strings.Index(name[from:], query)
		if i < 0 {
			return false
		}
		at := from + i
		if before, _ := utf8.DecodeLastRuneInString(name[:at]); at == 0 || !unicode.IsLetter(before) && !unicode.IsDigit(before) {
			return true
		}
		_, size := utf8.DecodeRuneInString(name[at:])
		from = at + size
	}
	return false
}
