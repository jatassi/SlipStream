package requests

import (
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/works"
)

// The level words port web/src/portal/words.ts, over the Content Type's
// nouns.

// numberOf is the number a level's label names, as 3 in "Season 3", and
// false for a level named otherwise, as "Specials".
func numberOf(label string, n entry.Nouns) (int, bool) {
	if len(n.Levels) == 0 {
		return 0, false
	}
	rest, ok := strings.CutPrefix(label, n.Levels[0].One+" ")
	if !ok {
		return 0, false
	}
	number, err := strconv.Atoi(rest)
	return number, err == nil
}

// runsWords is numbers as runs: "1 to 3 and 5". A run of three or more
// reads as a range.
func runsWords(numbers []int) string {
	sorted := slices.Compact(slices.Sorted(slices.Values(numbers)))
	var parts []string
	for start := 0; start < len(sorted); {
		end := start
		for end+1 < len(sorted) && sorted[end+1] == sorted[end]+1 {
			end++
		}
		if end-start >= 2 {
			parts = append(parts, strconv.Itoa(sorted[start])+" to "+strconv.Itoa(sorted[end]))
		} else {
			for _, number := range sorted[start : end+1] {
				parts = append(parts, strconv.Itoa(number))
			}
		}
		start = end + 1
	}
	return listWords(parts)
}

// levelsParts is the numbered levels as one part, "Seasons 1 to 3", then
// each level named otherwise. inSentence lowers the numbered part.
func levelsParts(n entry.Nouns, labels []string, inSentence bool) []string {
	var numbers []int
	var named []string
	for _, label := range labels {
		if number, ok := numberOf(label, n); ok {
			numbers = append(numbers, number)
			continue
		}
		named = append(named, label)
	}
	if len(numbers) == 0 {
		return named
	}
	noun := n.Levels[0].Many
	if len(numbers) == 1 {
		noun = n.Levels[0].One
	}
	if inSentence {
		noun = strings.ToLower(noun[:1]) + noun[1:]
	}
	return append([]string{noun + " " + runsWords(numbers)}, named...)
}

// levelsWords names levels at the start of a sentence: "Season 2",
// "Seasons 1 and 2", "Seasons 1 to 3".
func levelsWords(n entry.Nouns, levels []Pick) string {
	return listWords(levelsParts(n, labelsOf(levels), false))
}

// inSentence names levels inside a sentence: "season 2", "seasons 1 and
// 2", and "Specials" as it is.
func inSentence(n entry.Nouns, levels []Pick) string {
	return listWords(levelsParts(n, labelsOf(levels), true))
}

// memberPicksWords is what picks name inside a sentence: "seasons 1 to 3
// and 2 episodes", "3 episodes of season 4", or the Work's noun for the
// whole Work.
func memberPicksWords(n entry.Nouns, picks []Pick) string {
	var levels, in []string
	counts := map[string]int{}
	for _, p := range picks {
		if p.In == nil && len(n.Levels) > 0 {
			levels = append(levels, p.Label)
			continue
		}
		level := ""
		if p.In != nil {
			level = p.In.Label
		}
		if counts[level] == 0 {
			in = append(in, level)
		}
		counts[level]++
	}
	parts := levelsParts(n, levels, true)
	item := works.Noun{One: strings.ToLower(n.Item.One), Many: strings.ToLower(n.Item.Many)}
	for _, level := range in {
		words := entry.Count(counts[level], item)
		if level != "" {
			words += " of " + listWords(levelsParts(n, []string{level}, true))
		}
		parts = append(parts, words)
	}
	if len(parts) == 0 {
		return strings.ToLower(n.Work.One)
	}
	return listWords(parts)
}

func labelsOf(ps []Pick) []string {
	labels := make([]string, len(ps))
	for i, p := range ps {
		labels[i] = p.Label
	}
	return labels
}

// listWords joins words as a sentence lists them: "a, b and c".
func listWords(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// adminWords is who decided: "Kim", or "An Admin" for the API key.
func adminWords(a entry.Actor) string {
	if a.APIKey {
		return "An Admin"
	}
	return a.Name
}
