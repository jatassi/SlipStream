package updates

type BlockKind uint8

const (
	Heading BlockKind = iota
	Paragraph
	Item
)

type Block struct {
	Kind BlockKind
	// Level is a heading's, 1 to 3.
	Level int
	Spans []Span
}

type SpanKind uint8

const (
	Text SpanKind = iota
	Code
	Link
)

type Span struct {
	Kind SpanKind
	Text string
	// Href is https only. Anything else becomes Text.
	Href string
}

// Notes parses release notes, pure. Raw HTML becomes Text.
func Notes(string) []Block { return nil }
