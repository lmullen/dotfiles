package main

import (
	"bytes"
	"regexp"
)

// clean removes from a Markdown document the syntax that is not Markdown
// proper and that the Markdown parser would otherwise read as prose: Hugo
// shortcodes, Obsidian comments, math, and the markers and attributes that
// Obsidian and Pandoc add. Fenced code blocks are passed through untouched.
// It also returns the captions that were given to Hugo shortcodes, which
// are prose but are no longer in the document.
func clean(src []byte) (cleaned []byte, captions [][]byte) {
	stripped, captions := stripSpans(src)
	return cleanLines(stripped), captions
}

// stripSpans removes Obsidian comments (%%like this%%), Hugo shortcodes
// ({{< like this >}}) and math ($like this$), any of which may run over
// several lines. Each is replaced by a space, so the words on either side
// of it stay apart. The text between an opening and a closing shortcode is
// kept, since it is usually prose, unless the shortcode holds code.
func stripSpans(src []byte) (out []byte, captions [][]byte) {
	out = make([]byte, 0, len(src))
	var fence fenceState
	// Once a search for the end of a shortcode fails, every later one will
	// too, and need not be made.
	var unclosed [2]bool
	lineStart := true
	for i := 0; i < len(src); {
		if lineStart {
			end := i + lineLen(src[i:])
			if fence.update(src[i:end]) {
				if end < len(src) {
					end++ // the newline
				}
				out = append(out, src[i:end]...)
				i = end
				continue
			}
			lineStart = false
		}
		switch c := src[i]; {
		case c == '\n':
			out = append(out, c)
			i++
			lineStart = true
		case c == '\\':
			// A LaTeX math environment is math. Otherwise the backslash
			// escapes the character after it, which then opens nothing.
			if end := mathEnvironmentEnd(src, i); end >= 0 {
				out = append(out, ' ')
				i = end
			} else if i+1 < len(src) && src[i+1] != '\n' {
				out = append(out, src[i:i+2]...)
				i += 2
			} else {
				out = append(out, c)
				i++
			}
		case c == '$':
			if end := mathEnd(src, i); end >= 0 {
				out = append(out, ' ')
				i = end
			} else {
				n := runLen(src[i:], '$')
				out = append(out, src[i:i+n]...)
				i += n
			}
		case c == '`':
			// Leave a code span as it is.
			n := runLen(src[i:], '`')
			end := codeSpanEnd(src, i+n, n)
			if end < 0 {
				end = i + n
			}
			out = append(out, src[i:end]...)
			i = end
		case c == '%' && bytes.HasPrefix(src[i:], []byte("%%")):
			// A comment with no end is not a comment: better to count a
			// stray %% than to drop the rest of the document.
			if k := bytes.Index(src[i+2:], []byte("%%")); k >= 0 {
				out = append(out, ' ')
				i += 2 + k + 2
			} else {
				out = append(out, src[i:i+2]...)
				i += 2
			}
		case c == '{' && (bytes.HasPrefix(src[i:], []byte("{{<")) || bytes.HasPrefix(src[i:], []byte("{{%"))):
			kind := 0
			if src[i+2] == '%' {
				kind = 1
			}
			end := -1
			if !unclosed[kind] {
				var caption []byte
				end, caption = shortcodeEnd(src, i)
				unclosed[kind] = end < 0
				if caption != nil {
					captions = append(captions, caption)
				}
			}
			if end >= 0 {
				out = append(out, ' ')
				i = end
			} else {
				out = append(out, c)
				i++
			}
		default:
			out = append(out, c)
			i++
		}
	}
	return out, captions
}

// lineLen returns the length of the first line of b, without its newline.
func lineLen(b []byte) int {
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		return i
	}
	return len(b)
}

// runLen returns how many times c is repeated at the start of b.
func runLen(b []byte, c byte) int {
	n := 0
	for n < len(b) && b[n] == c {
		n++
	}
	return n
}

// codeSpanEnd finds the end of a code span opened by n backticks, searching
// from the given position: the index just past the next run of exactly n
// backticks. A code span cannot run past a blank line. It returns -1 if the
// span never closes.
func codeSpanEnd(src []byte, from, n int) int {
	for i := from; i < len(src); i++ {
		switch src[i] {
		case '`':
			run := runLen(src[i:], '`')
			if run == n {
				return i + run
			}
			i += run - 1
		case '\n':
			if i+1 < len(src) && src[i+1] == '\n' {
				return -1
			}
		}
	}
	return -1
}

var (
	shortcodeNameRe = regexp.MustCompile(`^\s*([^\s/>%]+)`)
	// A shortcode's caption parameter, in double quotes or in backticks.
	shortcodeCaptionRe = regexp.MustCompile("\\bcaption\\s*=\\s*(?:\"((?:[^\"\\\\]|\\\\.)*)\"|`([^`]*)`)")
	escapedCharRe      = regexp.MustCompile(`\\(.)`)
)

// shortcodeEnd finds the end of the Hugo shortcode that opens at src[i]. For
// a shortcode whose content is code and not prose (highlight, and inline
// shortcodes, which hold template code) the end is the end of its closing
// tag. It returns -1 if the shortcode never closes. It also returns the
// shortcode's caption parameter, if it has one, as figure does.
func shortcodeEnd(src []byte, i int) (end int, caption []byte) {
	closer := []byte(">}}")
	if src[i+2] == '%' {
		closer = []byte("%}}")
	}
	k := bytes.Index(src[i+3:], closer)
	if k < 0 {
		return -1, nil
	}
	end = i + 3 + k + len(closer)
	inner := src[i+3 : i+3+k]
	m := shortcodeNameRe.FindSubmatch(inner)
	if m == nil {
		return end, nil // A closing tag or a comment
	}
	if c := shortcodeCaptionRe.FindSubmatch(inner); c != nil {
		if c[1] != nil {
			caption = escapedCharRe.ReplaceAll(c[1], []byte("$1"))
		} else {
			caption = c[2]
		}
	}
	name := string(m[1])
	if name == "highlight" || bytes.HasSuffix(m[1], []byte(".inline")) {
		closing := regexp.MustCompile(`\{\{[<%]\s*/\s*` + regexp.QuoteMeta(name) + `\s*[>%]\}\}`)
		if loc := closing.FindIndex(src[end:]); loc != nil {
			end += loc[1]
		}
	}
	return end, caption
}

// mathEnd finds the end of the math that opens with the dollar sign at
// src[i], or returns -1 if the dollar sign does not open math.
//
// Display math is between pairs of dollar signs, and may run over several
// lines but not past a blank one. Inline math is between single dollar
// signs on one line, by Pandoc's rules, which keep prices from being taken
// for math: the opening sign has no space after it, and the closing sign
// has no space before it and no digit after it.
func mathEnd(src []byte, i int) int {
	if bytes.HasPrefix(src[i:], []byte("$$")) {
		rest := src[i+2:]
		k := bytes.Index(rest, []byte("$$"))
		if blank := bytes.Index(rest, []byte("\n\n")); k <= 0 || (blank >= 0 && blank < k) {
			return -1
		}
		return i + 2 + k + 2
	}
	if i+1 >= len(src) || isSpace(src[i+1]) {
		return -1
	}
	for j := i + 1; j < len(src) && src[j] != '\n'; j++ {
		switch src[j] {
		case '\\':
			j++ // An escaped character, even a dollar sign
		case '$':
			if !isSpace(src[j-1]) && (j+1 >= len(src) || !isDigit(src[j+1])) {
				return j + 1
			}
		}
	}
	return -1
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

var mathEnvironmentRe = regexp.MustCompile(`^\\begin\{((?:equation|align|alignat|aligned|flalign|gather|gathered|multline|eqnarray|displaymath|math)\*?)\}`)

// mathEnvironmentEnd finds the end of the LaTeX math environment that
// opens at src[i], or returns -1 if none does.
func mathEnvironmentEnd(src []byte, i int) int {
	m := mathEnvironmentRe.FindSubmatch(src[i:])
	if m == nil {
		return -1
	}
	closer := append(append([]byte(`\end{`), m[1]...), '}')
	k := bytes.Index(src[i:], closer)
	if k < 0 {
		return -1
	}
	return i + k + len(closer)
}

// A fenceState tracks whether a line is inside a fenced code block. The
// zero value is outside one.
type fenceState struct {
	char byte // ` or ~
	n    int  // length of the opening fence; zero outside a code block
}

// update takes the next line of a document and reports whether it belongs
// to a fenced code block, counting the lines that open and close the block.
func (f *fenceState) update(line []byte) bool {
	// A fence may be indented, and may be inside a block quote.
	rest := bytes.TrimLeft(line, " \t>")
	if f.n == 0 {
		// A fence may also open on the line of a list marker. It cannot
		// close on one: there, the marker is part of the code.
		rest = rest[len(containerRe.Find(rest)):]
	}
	var c byte
	var n int
	if len(rest) > 0 && (rest[0] == '`' || rest[0] == '~') {
		c = rest[0]
		n = runLen(rest, c)
		rest = rest[n:]
	}
	if f.n == 0 {
		// The info string of a backtick fence cannot contain a backtick;
		// if it does, this is a code span and not a fence.
		if n >= 3 && (c == '~' || !bytes.ContainsRune(rest, '`')) {
			f.char, f.n = c, n
			return true
		}
		return false
	}
	if c == f.char && n >= f.n && len(bytes.TrimSpace(rest)) == 0 {
		f.n = 0
	}
	return true
}

// The markers of the lists and block quotes that open at the start of a line.
var containerRe = regexp.MustCompile(`^(?:(?:[-+*]|[0-9]{1,9}[.)])[ \t]+[ \t>]*)+`)

var (
	// The marker that makes a block quote an Obsidian callout: > [!note]
	calloutRe = regexp.MustCompile(`^(\s*(?:>\s*)+)\[![^\]]+\][+-]?`)
	// A line that opens or closes a Pandoc fenced div: ::: {.class}
	divRe = regexp.MustCompile(`^\s*:::+.*$`)
	// A line that is only an attribute list for the block before it: {.class}
	attrLineRe = regexp.MustCompile(`^\s*\{:?\s*[#.][^{}]*\}\s*$`)
	// A line that is only a raw LaTeX command: \newpage or \vspace{1em}
	latexRe = regexp.MustCompile(`^\s*\\[A-Za-z]+\*?(?:\[[^\]]*\]|\{[^{}]*\})*\s*$`)
	// Attributes attached to a span, link, image or code span: [text]{.class}
	attrRe = regexp.MustCompile("([\\])`])\\{\\s*(?:[#.]|[\\w-]+=)[^{}]*\\}")
	// An Obsidian block identifier at the end of a line: ^a1b2c3
	blockIDRe = regexp.MustCompile(`(^|\s)\^[A-Za-z0-9-]+\s*$`)
)

// cleanLines removes the markers that sit on one line, outside fenced code
// blocks.
func cleanLines(src []byte) []byte {
	out := make([]byte, 0, len(src))
	var fence fenceState
	for len(src) > 0 {
		line, rest, hasNewline := cutLine(src)
		src = rest
		if !fence.update(line) {
			switch {
			case divRe.Match(line), attrLineRe.Match(line), latexRe.Match(line):
				line = nil
			default:
				line = calloutRe.ReplaceAll(line, []byte("$1"))
				line = attrRe.ReplaceAll(line, []byte("$1"))
				line = blockIDRe.ReplaceAll(line, nil)
			}
		}
		out = append(out, line...)
		if hasNewline {
			out = append(out, '\n')
		}
	}
	return out
}
