package main

import (
	"bytes"

	"golang.org/x/net/html"
)

// Markdown may hold raw HTML, and the text inside it is prose like any
// other: a paragraph written as <p>...</p> is still a paragraph. An
// htmlText takes the pieces of raw HTML in a document, in order, and picks
// the text out of them. Tags, attributes (and so an image's alternative
// text) and comments are dropped, and so is everything inside an element
// that holds something other than prose.
//
// The pieces need not be whole: an element may open in one and close in
// another, with Markdown in between. While skipping reports true, that
// Markdown is inside an element whose contents are dropped.
type htmlText struct {
	skip  string // The element being dropped, if any
	depth int    // How many of that element are open, one inside another
}

// Elements whose contents are not prose: code and scripts, captions (which
// are left out wherever they come from), and embedded media, whose contents
// are only shown when the media cannot be.
var droppedElements = map[string]bool{
	"script": true, "style": true, "template": true, "head": true, "title": true,
	"pre": true, "textarea": true, "select": true,
	"figcaption": true, "caption": true,
	"svg": true, "math": true, "canvas": true,
	"audio": true, "video": true, "object": true, "iframe": true,
}

// Elements that can sit inside a word without dividing it, as in
// 19<sup>th</sup>. Any other tag separates the words on either side of it.
var inlineElements = map[string]bool{
	"a": true, "abbr": true, "b": true, "bdi": true, "bdo": true, "cite": true,
	"code": true, "data": true, "del": true, "dfn": true, "em": true,
	"font": true, "i": true, "ins": true, "kbd": true, "mark": true, "q": true,
	"s": true, "samp": true, "small": true, "span": true, "strike": true,
	"strong": true, "sub": true, "sup": true, "time": true, "tt": true,
	"u": true, "var": true, "wbr": true,
}

func (h *htmlText) skipping() bool { return h.skip != "" }

// feed reads a piece of raw HTML and writes the prose in it to buf.
func (h *htmlText) feed(raw []byte, buf *bytes.Buffer) {
	z := html.NewTokenizer(bytes.NewReader(raw))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return // The end of the piece
		case html.TextToken:
			if !h.skipping() {
				buf.Write(z.Text()) // With character references resolved
			}
		case html.StartTagToken:
			name := tagName(z)
			switch {
			case h.skip == name:
				h.depth++
			case !h.skipping() && droppedElements[name]:
				h.skip, h.depth = name, 1
			}
			separate(name, buf)
		case html.EndTagToken:
			name := tagName(z)
			switch {
			case h.skip == name:
				if h.depth--; h.depth == 0 {
					h.skip = ""
				}
			case (h.skip == "figcaption" && name == "figure") || (h.skip == "caption" && name == "table"):
				// A caption left open ends with the figure or table it
				// belongs to, as it would in a browser.
				h.skip, h.depth = "", 0
			}
			separate(name, buf)
		case html.SelfClosingTagToken:
			separate(tagName(z), buf)
		}
	}
}

func tagName(z *html.Tokenizer) string {
	name, _ := z.TagName()
	return string(name) // Already in lower case
}

func separate(name string, buf *bytes.Buffer) {
	if !inlineElements[name] {
		buf.WriteByte(' ')
	}
}
