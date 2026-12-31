package main

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// A bucket is one of the kinds of text that are counted apart. They are in
// order: text that could be put in two of them goes in the later one, so a
// heading inside a block quote is part of the block quote, and anything at
// all inside a footnote is part of the footnote.
type bucket int

const (
	body bucket = iota
	headings
	blockquotes
	captions
	footnotes
	numBuckets
)

// counts holds the number of words in each kind of text in a document.
type counts [numBuckets]int

// total is the number of words counted, of every kind.
func (c counts) total() int {
	n := 0
	for _, words := range c {
		n += words
	}
	return n
}

// countMarkdown counts the words in a Markdown document from which any
// metadata block has already been removed.
func countMarkdown(src []byte) counts {
	cleaned, shortcodeCaptions := clean(src)
	c := countParsed(cleaned, 0)
	// A caption given to a Hugo shortcode is itself Markdown.
	for _, caption := range shortcodeCaptions {
		c[captions] += countParsed(caption, 0).total()
	}
	return c
}

// markdown parses CommonMark with the extensions that Obsidian, Hugo and
// Pandoc have in common (tables, strikethrough, task lists, bare URLs as
// links, footnotes, heading attributes), plus Pandoc's inline footnotes and
// citations and Obsidian's wikilinks and embeds.
var markdown = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Footnote),
	goldmark.WithParserOptions(
		parser.WithAttribute(),
		parser.WithInlineParsers(
			// These must run before goldmark's own link parser (200) and
			// footnote parser (101), which are triggered by the same
			// characters.
			util.Prioritized(embedParser{}, 50),
			util.Prioritized(wikiLinkParser{}, 51),
			util.Prioritized(inlineNoteParser{}, 52),
			util.Prioritized(citationParser{}, 53),
		),
	),
).Parser()

// maxNoteDepth is how deeply inline footnotes may sit one inside another
// and still be parsed as Markdown. No real document comes near it; the
// limit keeps a malformed one from being parsed over and over.
const maxNoteDepth = 16

// countParsed parses cleaned Markdown and counts the words in it. The depth
// is the number of inline footnotes that the Markdown is inside.
func countParsed(src []byte, depth int) counts {
	c := counter{src: src, depth: depth}
	c.block(markdown.Parse(text.NewReader(src)), body)
	return c.counts
}

// A counter walks a parsed document and adds up its words.
type counter struct {
	src   []byte
	depth int      // How many inline footnotes this text is inside
	html  htmlText // What the raw HTML seen so far leaves open
	counts
}

// A collector gathers the text of one block, kept apart by bucket. The text
// is counted when the block is complete, so that a word with markup inside
// it (*un*believable) is one word.
type collector struct {
	text  [numBuckets]bytes.Buffer
	words [numBuckets]int // Words counted some other way than from the text
}

// target says which bucket text met now belongs in, given the bucket of the
// Markdown around it and the HTML elements that are open. It reports false
// if the text is not to be counted.
func (c *counter) target(b bucket) (bucket, bool) {
	return max(b, c.html.bucket), !c.html.dropped
}

func (c *counter) write(col *collector, b bucket, text []byte) {
	if t, ok := c.target(b); ok {
		col.text[t].Write(text)
	}
}

// flush counts the words that a collector has gathered.
func (c *counter) flush(col *collector) {
	for b := range col.text {
		c.counts[b] += col.words[b] + countWords(col.text[b].String())
	}
}

// block counts the words in a block-level node and the blocks inside it.
// Code blocks and tables are not prose and are skipped.
func (c *counter) block(n ast.Node, b bucket) {
	isCaption := false
	switch n.Kind() {
	case ast.KindFencedCodeBlock, ast.KindCodeBlock, ast.KindThematicBreak, east.KindTable:
		return
	case ast.KindHTMLBlock:
		c.htmlBlock(n.(*ast.HTMLBlock), b)
		return
	case ast.KindHeading:
		b = max(b, headings)
	case ast.KindBlockquote:
		b = max(b, blockquotes)
	case east.KindFootnote:
		b = footnotes
	case ast.KindParagraph:
		if isCaption = c.isTableCaption(n); isCaption {
			b = max(b, captions)
		}
	}
	first := n.FirstChild()
	if first == nil {
		return
	}
	if first.Type() == ast.TypeInline {
		var col collector
		c.inline(n, &col, b)
		if isCaption {
			trimCaptionLabel(&col.text[b])
		}
		c.flush(&col)
		return
	}
	for child := first; child != nil; child = child.NextSibling() {
		c.block(child, b)
	}
}

// htmlBlock counts the words of the prose in a block of raw HTML.
func (c *counter) htmlBlock(n *ast.HTMLBlock, b bucket) {
	var raw bytes.Buffer
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		raw.Write(line.Value(c.src))
	}
	if n.HasClosure() {
		raw.Write(n.ClosureLine.Value(c.src))
	}
	var col collector
	c.feedHTML(raw.Bytes(), &col, b)
	c.flush(&col)
}

// feedHTML reads a piece of raw HTML, gathering the text in it.
func (c *counter) feedHTML(raw []byte, col *collector, b bucket) {
	c.html.feed(raw,
		func(text []byte) { c.write(col, b, text) },
		func() { c.write(col, b, []byte(" ")) })
}

// inline gathers the text of the inline nodes inside n. Whatever belongs in
// the footnotes is counted directly.
func (c *counter) inline(n ast.Node, col *collector, b bucket) {
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		switch v := child.(type) {
		case *ast.Text:
			c.write(col, b, plainText(v.Segment.Value(c.src)))
			if v.SoftLineBreak() || v.HardLineBreak() {
				c.write(col, b, []byte("\n"))
			}
		case *ast.String:
			c.write(col, b, v.Value)
		case *ast.CodeSpan:
			for t := v.FirstChild(); t != nil; t = t.NextSibling() {
				if t, ok := t.(*ast.Text); ok {
					c.write(col, b, t.Segment.Value(c.src))
				}
			}
		case *ast.AutoLink:
			// A URL or an email address is one word, however much
			// punctuation it holds.
			if t, ok := c.target(b); ok {
				col.words[t]++
				col.text[t].WriteByte(' ')
			}
		case *ast.RawHTML:
			// A tag or a comment. It has no text of its own, but may open
			// or close an element that changes how text is counted.
			for i := 0; i < v.Segments.Len(); i++ {
				segment := v.Segments.At(i)
				c.feedHTML(segment.Value(c.src), col, b)
			}
		case *ast.Image:
			// An image that is a paragraph by itself is a figure, and its
			// text is the caption, as Pandoc has it. The text of any other
			// image only stands in for the image, and is not prose.
			if c.isFigure(v) {
				c.inline(v, col, max(b, captions))
			}
		case *inlineNote:
			if _, ok := c.target(b); !ok {
				break
			}
			if c.depth >= maxNoteDepth {
				c.counts[footnotes] += countWords(string(v.content))
				break
			}
			c.counts[footnotes] += countParsed(v.content, c.depth+1).total()
		case *wikiLink:
			c.write(col, b, v.display)
		case *embed, *citation, *east.FootnoteLink, *east.FootnoteBacklink, *east.TaskCheckBox:
			// Markers, not text.
		default:
			// Emphasis, links and the like: count the text inside.
			c.inline(child, col, b)
		}
	}
}

// plainText resolves the backslash escapes and character references
// (&amp;, &#8212;) in a run of Markdown text, so that neither a reference's
// name nor its number is counted as a word.
func plainText(b []byte) []byte {
	if bytes.IndexByte(b, '\\') >= 0 {
		b = util.UnescapePunctuations(b)
	}
	if bytes.IndexByte(b, '&') >= 0 {
		b = util.ResolveNumericReferences(b)
		b = util.ResolveEntityNames(b)
	}
	return b
}

// isFigure reports whether an image is the only thing in its paragraph.
func (c *counter) isFigure(img *ast.Image) bool {
	p := img.Parent()
	if p == nil || p.Kind() != ast.KindParagraph {
		return false
	}
	for sibling := p.FirstChild(); sibling != nil; sibling = sibling.NextSibling() {
		if sibling == ast.Node(img) {
			continue
		}
		// Anything else in the paragraph can only be blank space.
		t, ok := sibling.(*ast.Text)
		if !ok || !util.IsBlank(t.Segment.Value(c.src)) {
			return false
		}
	}
	return true
}

// isTableCaption reports whether a paragraph is a Pandoc table caption: one
// that begins "Table:", or one that begins with a colon and comes directly
// before or after a table.
func (c *counter) isTableCaption(n ast.Node) bool {
	lines := n.Lines()
	if lines == nil || lines.Len() == 0 {
		return false
	}
	firstLine := lines.At(0)
	first := bytes.TrimLeft(firstLine.Value(c.src), " ")
	if bytes.HasPrefix(first, []byte("Table:")) || bytes.HasPrefix(first, []byte("table:")) {
		return true
	}
	if !bytes.HasPrefix(first, []byte(":")) {
		return false
	}
	isTable := func(s ast.Node) bool { return s != nil && s.Kind() == east.KindTable }
	return isTable(n.PreviousSibling()) || isTable(n.NextSibling())
}

// trimCaptionLabel removes from a table caption the "Table:" that marks it
// as one, which is not part of the caption.
func trimCaptionLabel(buf *bytes.Buffer) {
	text := bytes.TrimLeft(buf.Bytes(), " ")
	for _, label := range []string{"Table:", "table:"} {
		if rest, ok := bytes.CutPrefix(text, []byte(label)); ok {
			rest = bytes.Clone(rest)
			buf.Reset()
			buf.Write(rest)
			return
		}
	}
}

// An inlineNote is a Pandoc inline footnote: ^[The text of the note.]
type inlineNote struct {
	ast.BaseInline
	content []byte // The Markdown source of the note
}

var kindInlineNote = ast.NewNodeKind("InlineNote")

func (n *inlineNote) Kind() ast.NodeKind { return kindInlineNote }

func (n *inlineNote) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Content": string(n.content)}, nil)
}

type inlineNoteParser struct{}

func (inlineNoteParser) Trigger() []byte { return []byte{'^'} }

func (inlineNoteParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	if len(line) < 2 || line[1] != '[' {
		return nil
	}
	savedLine, savedPos := block.Position()
	block.Advance(2)
	// The note runs to the matching bracket, which may be on a later line.
	content, ok := bracketed(block)
	if !ok {
		block.SetPosition(savedLine, savedPos)
		return nil
	}
	return &inlineNote{content: content}
}

// bracketed reads up to the bracket that closes one already opened and
// passed, which may be on a later line, and returns what was inside. It
// reports false, having read nothing, if the bracket never closes.
func bracketed(block text.Reader) ([]byte, bool) {
	segments, ok := block.FindClosure('[', ']', text.FindClosureOptions{
		CodeSpan: true,
		Nesting:  true,
		Newline:  true,
		Advance:  true,
	})
	if !ok {
		return nil, false
	}
	var content []byte
	for i := 0; i < segments.Len(); i++ {
		content = append(content, block.Value(segments.At(i))...)
	}
	return content, true
}

// A wikiLink is an Obsidian link to another note: [[Note]] or
// [[Note|the text shown]].
type wikiLink struct {
	ast.BaseInline
	display []byte // The text a reader sees
}

var kindWikiLink = ast.NewNodeKind("WikiLink")

func (n *wikiLink) Kind() ast.NodeKind { return kindWikiLink }

func (n *wikiLink) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Display": string(n.display)}, nil)
}

type wikiLinkParser struct{}

func (wikiLinkParser) Trigger() []byte { return []byte{'['} }

func (wikiLinkParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	inner, n := wikiLinkInner(line)
	if n == 0 {
		return nil
	}
	block.Advance(n)
	// With an alias, the reader sees the alias. Inside a table the pipe
	// before it is written with a backslash.
	target, alias, hasAlias := bytes.Cut(inner, []byte("|"))
	if hasAlias {
		return &wikiLink{display: bytes.Clone(alias)}
	}
	// Without one, the reader sees the note's name and any heading in it,
	// but not a block identifier.
	target = bytes.TrimSuffix(target, []byte(`\`))
	if i := bytes.Index(target, []byte("#^")); i >= 0 {
		target = target[:i]
	}
	return &wikiLink{display: bytes.ReplaceAll(target, []byte("#"), []byte(" "))}
}

// wikiLinkInner returns what is between the double brackets of a wikilink
// at the start of line, and the length of the whole link. The length is
// zero if the line does not start with a wikilink.
func wikiLinkInner(line []byte) (inner []byte, n int) {
	if !bytes.HasPrefix(line, []byte("[[")) {
		return nil, 0
	}
	end := bytes.Index(line, []byte("]]"))
	if end < 0 {
		return nil, 0
	}
	inner = line[2:end]
	if len(bytes.TrimSpace(inner)) == 0 || bytes.ContainsAny(inner, "[]") {
		return nil, 0
	}
	return inner, end + 2
}

// An embed is an Obsidian embed of an image or another note: ![[file]]. It
// puts something else on the page, and has no words of its own.
type embed struct {
	ast.BaseInline
}

var kindEmbed = ast.NewNodeKind("Embed")

func (n *embed) Kind() ast.NodeKind { return kindEmbed }

func (n *embed) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type embedParser struct{}

func (embedParser) Trigger() []byte { return []byte{'!'} }

func (embedParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	if len(line) == 0 || line[0] != '!' {
		return nil
	}
	_, n := wikiLinkInner(line[1:])
	if n == 0 {
		return nil
	}
	block.Advance(1 + n)
	return &embed{}
}
