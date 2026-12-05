package mail

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"io/fs"
	"net/url"
	"regexp"
	"strings"
	texttemplate "text/template"
)

//go:embed layout.html.tmpl layout.txt.tmpl
var layoutFiles embed.FS

// Template is one kind of email on the shared layout. Its owner's files
// are <name>.html.tmpl and <name>.txt.tmpl. The text file defines
// "subject" and "body", the HTML file "body", and either may define
// "footer". Both call the layout's blocks: {{button "Label" .URL}} and
// {{callout "text"}}. The HTML file may also call {{secondaryButton "Label"
// .URL}} for an action after the main one, {{images .Images}} and
// {{template "inline" "content-id"}}, the picture of a Message's Inline
// part, which the text part leaves out.
type Template[D any] struct {
	html *htmltemplate.Template
	text *texttemplate.Template
}

// MustTemplate parses name's two files from files on the layout, and
// panics on a missing file or define.
func MustTemplate[D any](files fs.FS, name string) Template[D] {
	html := htmltemplate.Must(htmltemplate.New("").Funcs(htmlBlocks).ParseFS(layoutFiles, "layout.html.tmpl"))
	html = htmltemplate.Must(html.ParseFS(files, name+".html.tmpl"))
	text := texttemplate.Must(texttemplate.New("").Funcs(textBlocks).ParseFS(layoutFiles, "layout.txt.tmpl"))
	text = texttemplate.Must(text.ParseFS(files, name+".txt.tmpl"))
	if html.Lookup("body") == nil || text.Lookup("body") == nil || text.Lookup("subject") == nil {
		panic("mail: template " + name + " needs body in both files and subject in its text file")
	}
	return Template[D]{html: html, text: text}
}

func (t Template[D]) Render(to Address, data D) (Message, error) {
	var subject, html, text bytes.Buffer
	if err := t.text.ExecuteTemplate(&subject, "subject", data); err != nil {
		return Message{}, fmt.Errorf("mail subject: %w", err)
	}
	if err := t.html.ExecuteTemplate(&html, "layout", data); err != nil {
		return Message{}, fmt.Errorf("mail html: %w", err)
	}
	if err := t.text.ExecuteTemplate(&text, "layout", data); err != nil {
		return Message{}, fmt.Errorf("mail text: %w", err)
	}
	return Message{
		To:      to,
		Subject: strings.Join(strings.Fields(subject.String()), " "),
		HTML:    html.String(),
		Text:    strings.TrimSpace(blankRuns.ReplaceAllString(text.String(), "\n\n")) + "\n",
	}, nil
}

// blankRuns are the blank lines a template's conditionals leave, which the
// text part folds into one.
var blankRuns = regexp.MustCompile(`\n(?:[ \t]*\n)+`)

var htmlBlocks = htmltemplate.FuncMap{
	"button":          func(label, link string) (htmltemplate.HTML, error) { return htmlButton(label, link, filled) },
	"secondaryButton": func(label, link string) (htmltemplate.HTML, error) { return htmlButton(label, link, outlined) },
	"callout":         htmlCallout,
	"images":          htmlImages,
	"cid":             cid,
}

var textBlocks = texttemplate.FuncMap{
	"button":  func(label, link string) string { return label + ": " + link },
	"callout": func(text string) string { return text },
}

// capsule is a button's colors: filled for the main action, outlined for
// any after it.
type capsule struct {
	fill, ink string
	border    bool
}

var (
	filled   = capsule{fill: "#1d1d1f", ink: "#ffffff"}
	outlined = capsule{fill: "#ffffff", ink: "#1d1d1f", border: true}
)

// htmlButton is a bulletproof capsule: VML for Outlook and a styled link
// everywhere else. It writes the markup itself, since html/template drops
// the conditional comments Outlook reads.
func htmlButton(label, link string, c capsule) (htmltemplate.HTML, error) {
	u, err := webURL(link)
	if err != nil {
		return "", fmt.Errorf("button link %w", err)
	}
	l, h := htmltemplate.HTMLEscapeString(label), htmltemplate.HTMLEscapeString(u)
	stroke, border, height := `stroke="f"`, "", "44px"
	if c.border {
		stroke, border, height = `strokecolor="`+c.ink+`" strokeweight="2px"`, "border:2px solid "+c.ink+";", "40px"
	}
	return htmltemplate.HTML(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:8px 0 24px;"><tr><td>` + //nolint:gosec // label and link are escaped above
		`<!--[if mso]><v:roundrect xmlns:v="urn:schemas-microsoft-com:vml" xmlns:w="urn:schemas-microsoft-com:office:word" href="` + h + `" style="height:44px;v-text-anchor:middle;width:240px;" arcsize="50%" ` + stroke + ` fillcolor="` + c.fill + `"><w:anchorlock/><center style="color:` + c.ink + `;font-family:Helvetica,Arial,sans-serif;font-size:16px;font-weight:bold;">` + l + `</center></v:roundrect><![endif]-->` +
		`<!--[if !mso]><!--><a href="` + h + `" target="_blank" style="display:inline-block;background-color:` + c.fill + `;` + border + `border-radius:22px;color:` + c.ink + `;font-family:Helvetica,Arial,sans-serif;font-size:16px;font-weight:bold;line-height:` + height + `;padding:0 28px;text-decoration:none;">` + l + `</a><!--<![endif]-->` +
		`</td></tr></table>`), nil
}

type Button struct {
	Label string
	URL   string
}

// cid is the URL of the Inline part with Content-ID id, which html/template
// would otherwise refuse as an unsafe scheme.
func cid(id string) htmltemplate.URL {
	return htmltemplate.URL("cid:" + url.PathEscape(id)) //nolint:gosec // the id is escaped
}

func htmlCallout(text string) htmltemplate.HTML {
	return htmltemplate.HTML(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 16px;"><tr>` + //nolint:gosec // text is escaped
		`<td bgcolor="#fff4dc" style="background-color:#fff4dc;border-left:3px solid #e0a020;padding:12px 16px;color:#5c3d00;font-family:Helvetica,Arial,sans-serif;font-size:15px;line-height:22px;">` +
		htmltemplate.HTMLEscapeString(text) + `</td></tr></table>`)
}

// webURL is link escaped as a URL, refusing any scheme but http and https.
func webURL(link string) (string, error) {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", fmt.Errorf("%q isn't an http or https URL", link)
	}
	return u.String(), nil
}

// Image is one picture in a message's images block, linked to nothing.
type Image struct {
	// URL is http or https.
	URL string
	Alt string
}

// maxImages is the most pictures one images block holds: a row of
// posters on a phone.
const maxImages = 3

// htmlImages is a row of up to maxImages pictures, or nothing for none.
func htmlImages(images []Image) (htmltemplate.HTML, error) {
	if len(images) > maxImages {
		return "", fmt.Errorf("an images block holds at most %d images, not %d", maxImages, len(images))
	}
	if len(images) == 0 {
		return "", nil
	}
	var b strings.Builder
	b.WriteString(`<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:0 0 16px;"><tr>`)
	for i, img := range images {
		u, err := webURL(img.URL)
		if err != nil {
			return "", fmt.Errorf("image %w", err)
		}
		pad := "0 12px 0 0"
		if i == len(images)-1 {
			pad = "0"
		}
		b.WriteString(`<td style="padding:` + pad + `;"><img src="` + htmltemplate.HTMLEscapeString(u) + `" alt="` + htmltemplate.HTMLEscapeString(img.Alt) +
			`" width="152" style="display:block;width:152px;height:auto;border:0;border-radius:8px;"></td>`)
	}
	b.WriteString(`</tr></table>`)
	return htmltemplate.HTML(b.String()), nil //nolint:gosec // every URL and alt is escaped above
}
