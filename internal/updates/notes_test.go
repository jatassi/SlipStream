package updates_test

import (
	"reflect"
	"testing"

	"github.com/jatassi/slipstream/internal/updates"
)

func TestNotesBlocks(t *testing.T) {
	text := func(s string) updates.Span { return updates.Span{Kind: updates.Text, Text: s} }
	rows := []struct {
		name     string
		markdown string
		want     []updates.Block
	}{
		{name: "nothing", markdown: "\n\n"},
		{name: "headings at three levels", markdown: "# One\n## Two\n### Three", want: []updates.Block{
			{Kind: updates.Heading, Level: 1, Spans: []updates.Span{text("One")}},
			{Kind: updates.Heading, Level: 2, Spans: []updates.Span{text("Two")}},
			{Kind: updates.Heading, Level: 3, Spans: []updates.Span{text("Three")}},
		}},
		{name: "four hashes and a hash with no space are text", markdown: "#### Four\n#tag", want: []updates.Block{
			{Kind: updates.Paragraph, Spans: []updates.Span{text("#### Four #tag")}},
		}},
		{name: "lines join into a paragraph until a blank line", markdown: "First line\nsecond line\r\n\r\nNext", want: []updates.Block{
			{Kind: updates.Paragraph, Spans: []updates.Span{text("First line second line")}},
			{Kind: updates.Paragraph, Spans: []updates.Span{text("Next")}},
		}},
		{name: "items of each bullet, with a continued line", markdown: "- one\n  more\n* two\n3. three", want: []updates.Block{
			{Kind: updates.Item, Spans: []updates.Span{text("one more")}},
			{Kind: updates.Item, Spans: []updates.Span{text("two")}},
			{Kind: updates.Item, Spans: []updates.Span{text("three")}},
		}},
		{name: "code and an https link", markdown: "Run `slipstream update status` or read [the docs](https://example.com/docs).", want: []updates.Block{
			{Kind: updates.Paragraph, Spans: []updates.Span{
				text("Run "), {Kind: updates.Code, Text: "slipstream update status"}, text(" or read "),
				{Kind: updates.Link, Text: "the docs", Href: "https://example.com/docs"}, text("."),
			}},
		}},
		{name: "a link that isn't https is its label", markdown: "[click](javascript:alert(1)) [plain](http://example.com) [rel](/x)", want: []updates.Block{
			{Kind: updates.Paragraph, Spans: []updates.Span{text("click) plain rel")}},
		}},
		{name: "raw HTML and unclosed marks stay text", markdown: "<script>x</script> `open [half](", want: []updates.Block{
			{Kind: updates.Paragraph, Spans: []updates.Span{text("<script>x</script> `open [half](")}},
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if got := updates.Notes(row.markdown); !reflect.DeepEqual(got, row.want) {
				t.Fatalf("Notes(%q) = %+v, want %+v", row.markdown, got, row.want)
			}
		})
	}
}
