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

// counts holds the number of words in a document's prose.
type counts struct {
	Body      int // words in the running text
	Footnotes int // words in footnotes
}

// countMarkdown counts the words in a Markdown document from which any
// metadata block has already been removed.
func countMarkdown(src []byte) counts {
	return countParsed(clean(src), 0)
}

// markdown parses CommonMark with the extensions that Obsidian, Hugo and
// Pandoc have in common (tables, strikethrough, task lists, bare URLs as
// links, footnotes, heading attributes), plus Pandoc's inline footnotes and
// Obsidian's wikilinks and embeds.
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
	c.block(markdown.Parse(text.NewReader(src)), false)
	return c.counts
}

// A counter walks a parsed document and adds up its words.
type counter struct {
	src   []byte
	depth int      // How many inline footnotes this text is inside
	html  htmlText // What the raw HTML seen so far leaves open
	counts
}

func (c *counter) add(n int, inNote bool) {
	if inNote {
		c.Footnotes += n
	} else {
		c.Body += n
	}
}

// block counts the words in a block-level node and the blocks inside it.
// Code blocks are not prose and are skipped.
func (c *counter) block(n ast.Node, inNote bool) {
	switch n.Kind() {
	case ast.KindFencedCodeBlock, ast.KindCodeBlock, ast.KindThematicBreak:
		return
	case ast.KindHTMLBlock:
		c.htmlBlock(n.(*ast.HTMLBlock), inNote)
		return
	case ast.KindParagraph:
		if c.isTableCaption(n) {
			return
		}
	case east.KindFootnote:
		inNote = true
	}
	first := n.FirstChild()
	if first == nil {
		return
	}
	if first.Type() == ast.TypeInline {
		// The text of a block is gathered and then counted as a whole, so
		// that a word with markup inside it (*un*believable) is one word.
		var buf bytes.Buffer
		c.inline(n, &buf, inNote)
		c.add(countWords(buf.String()), inNote)
		return
	}
	for child := first; child != nil; child = child.NextSibling() {
		c.block(child, inNote)
	}
}

// htmlBlock counts the words of the prose in a block of raw HTML.
func (c *counter) htmlBlock(n *ast.HTMLBlock, inNote bool) {
	var raw, buf bytes.Buffer
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		raw.Write(line.Value(c.src))
	}
	if n.HasClosure() {
		raw.Write(n.ClosureLine.Value(c.src))
	}
	c.html.feed(raw.Bytes(), &buf)
	c.add(countWords(buf.String()), inNote)
}

// inline gathers into buf the text of the inline nodes inside n. Whatever is
// counted some other way, or belongs in the footnotes, is added directly.
func (c *counter) inline(n ast.Node, buf *bytes.Buffer, inNote bool) {
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		if raw, ok := child.(*ast.RawHTML); ok {
			// A tag or a comment. It has no text of its own, but may open
			// or close an element whose contents are left out.
			for i := 0; i < raw.Segments.Len(); i++ {
				segment := raw.Segments.At(i)
				c.html.feed(segment.Value(c.src), buf)
			}
			continue
		}
		if c.html.skipping() {
			continue // Inside an HTML element whose contents are left out
		}
		switch v := child.(type) {
		case *ast.Text:
			buf.Write(plainText(v.Segment.Value(c.src)))
			if v.SoftLineBreak() || v.HardLineBreak() {
				buf.WriteByte('\n')
			}
		case *ast.String:
			buf.Write(v.Value)
		case *ast.CodeSpan:
			for t := v.FirstChild(); t != nil; t = t.NextSibling() {
				if t, ok := t.(*ast.Text); ok {
					buf.Write(t.Segment.Value(c.src))
				}
			}
		case *ast.AutoLink:
			// A URL or an email address is one word, however much
			// punctuation it holds.
			c.add(1, inNote)
			buf.WriteByte(' ')
		case *ast.Image, *embed:
			// Alternative text is a caption or a description, not prose.
		case *east.FootnoteLink, *east.FootnoteBacklink, *east.TaskCheckBox:
			// Markers, not text.
		case *inlineNote:
			if c.depth >= maxNoteDepth {
				c.Footnotes += countWords(string(v.content))
				break
			}
			note := countParsed(v.content, c.depth+1)
			c.Footnotes += note.Body + note.Footnotes
		case *wikiLink:
			buf.Write(v.display)
		default:
			// Emphasis, links and the like: count the text inside.
			c.inline(child, buf, inNote)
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
	segments, ok := block.FindClosure('[', ']', text.FindClosureOptions{
		CodeSpan: true,
		Nesting:  true,
		Newline:  true,
		Advance:  true,
	})
	if !ok {
		block.SetPosition(savedLine, savedPos)
		return nil
	}
	note := &inlineNote{}
	for i := 0; i < segments.Len(); i++ {
		note.content = append(note.content, block.Value(segments.At(i))...)
	}
	return note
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
