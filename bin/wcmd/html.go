package main

import (
	"bytes"

	"golang.org/x/net/html"
)

// Markdown may hold raw HTML, and the text inside it is prose like any
// other: a paragraph written as <p>...</p> is still a paragraph. An
// htmlText takes the pieces of raw HTML in a document, in order, and picks
// the text out of them. Tags, attributes (and so an image's alternative
// text) and comments are never text.
//
// The pieces need not be whole: an element may open in one and close in
// another, with Markdown in between. So an htmlText remembers which
// elements are open, and its state says what that means for any text met
// now, whether in HTML or in Markdown: that it is counted as a heading, a
// block quote or a caption, or that it is not counted at all.
type htmlText struct {
	open    []openElement // The elements open now that matter, outermost first
	bucket  bucket        // What text is counted as now
	dropped bool          // Whether text is left out now
}

type openElement struct {
	name string
	kind elementKind
}

type elementKind int

const (
	neutralElement    elementKind = iota // Only a boundary for what is inside it
	headingElement                       // Its text is a heading
	blockquoteElement                    // Its text is a block quote
	captionElement                       // Its text is a caption
	droppedElement                       // Its text is not prose
)

// The elements that change how the text inside them is counted. Those that
// are dropped hold code, scripts, tables, or media whose contents are only
// shown when the media cannot be.
var elementKinds = map[string]elementKind{
	"figure": neutralElement,
	"h1":     headingElement, "h2": headingElement, "h3": headingElement,
	"h4": headingElement, "h5": headingElement, "h6": headingElement,
	"blockquote": blockquoteElement,
	"figcaption": captionElement, "caption": captionElement,
	"table": droppedElement, "pre": droppedElement,
	"script": droppedElement, "style": droppedElement, "template": droppedElement,
	"head": droppedElement, "title": droppedElement,
	"textarea": droppedElement, "select": droppedElement,
	"svg": droppedElement, "math": droppedElement, "canvas": droppedElement,
	"audio": droppedElement, "video": droppedElement,
	"object": droppedElement, "iframe": droppedElement,
	// The tokenizer reads the contents of these as plain text, tags and all.
	"noscript": droppedElement, "noembed": droppedElement,
	"noframes": droppedElement, "xmp": droppedElement,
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

// feed reads a piece of raw HTML. It calls text with each run of text in
// it, and separate wherever a tag divides one word from the next. The state
// is up to date when either is called.
func (h *htmlText) feed(raw []byte, text func([]byte), separate func()) {
	z := html.NewTokenizer(bytes.NewReader(raw))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return // The end of the piece
		case html.TextToken:
			text(z.Text()) // With character references resolved
		case html.StartTagToken:
			name := tagName(z)
			// The space goes outside an element that opens or closes.
			if !inlineElements[name] {
				separate()
			}
			if kind, ok := elementKinds[name]; ok {
				h.open = append(h.open, openElement{name, kind})
				h.update()
			}
		case html.EndTagToken:
			name := tagName(z)
			h.close(name)
			if !inlineElements[name] {
				separate()
			}
		case html.SelfClosingTagToken:
			if !inlineElements[tagName(z)] {
				separate()
			}
		}
	}
}

func tagName(z *html.Tokenizer) string {
	name, _ := z.TagName()
	return string(name) // Already in lower case
}

// close closes the innermost open element of the given name, and with it
// whatever was left open inside it, as a browser would. So a caption that
// is never closed ends with its figure or table.
func (h *htmlText) close(name string) {
	for i := len(h.open) - 1; i >= 0; i-- {
		if h.open[i].name == name {
			h.open = h.open[:i]
			h.update()
			return
		}
	}
}

// update works out the state from the elements that are open. Text is a
// caption if it is in a caption, even one in a table; otherwise it is left
// out if it is in any element that is dropped.
func (h *htmlText) update() {
	h.bucket, h.dropped = body, false
	inCaption := false
	for i := len(h.open) - 1; i >= 0; i-- {
		switch h.open[i].kind {
		case droppedElement:
			if !inCaption {
				h.dropped = true
			}
		case captionElement:
			inCaption = true
			h.bucket = max(h.bucket, captions)
		case blockquoteElement:
			h.bucket = max(h.bucket, blockquotes)
		case headingElement:
			h.bucket = max(h.bucket, headings)
		}
	}
}
