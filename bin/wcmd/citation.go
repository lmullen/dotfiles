package main

import (
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// A citation is a Pandoc citation: [@smith2020, 22] in brackets, with
// whatever else the brackets hold, or @smith2020 in the text, with any
// locator in brackets after it. What it becomes on the page depends on a
// bibliography and a citation style, so it is not counted.
type citation struct {
	ast.BaseInline
}

var kindCitation = ast.NewNodeKind("Citation")

func (n *citation) Kind() ast.NodeKind { return kindCitation }

func (n *citation) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, nil, nil)
}

type citationParser struct{}

func (citationParser) Trigger() []byte { return []byte{'[', '@'} }

func (citationParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	if len(line) == 0 {
		return nil
	}
	savedLine, savedPos := block.Position()

	if line[0] == '[' {
		block.Advance(1)
		content, ok := bracketed(block)
		// Brackets followed by a parenthesis or another bracket are a link.
		if next := block.Peek(); !ok || !hasCitationKey(content) || next == '(' || next == '[' {
			block.SetPosition(savedLine, savedPos)
			return nil
		}
		return &citation{}
	}

	// A key in the text. An @ with a letter or digit before it is part of
	// something else, such as an email address.
	if prev := block.PrecendingCharacter(); unicode.IsLetter(prev) || unicode.IsDigit(prev) {
		return nil
	}
	n := citationKeyLen(line[1:])
	if n == 0 {
		return nil
	}
	block.Advance(1 + n)

	// A locator may follow in brackets: @smith2020 [22]
	rest, _ := block.PeekLine()
	if len(rest) > 2 && rest[0] == ' ' && rest[1] == '[' && rest[2] != '[' && rest[2] != '^' {
		afterLine, afterPos := block.Position()
		block.Advance(2)
		if _, ok := bracketed(block); !ok || block.Peek() == '(' {
			block.SetPosition(afterLine, afterPos)
		}
	}
	return &citation{}
}

// hasCitationKey reports whether the text inside a pair of brackets cites
// anything: whether it has an @ that begins a citation key.
func hasCitationKey(content []byte) bool {
	for i, c := range content {
		if c != '@' {
			continue
		}
		if i > 0 {
			if prev, _ := utf8.DecodeLastRune(content[:i]); unicode.IsLetter(prev) || unicode.IsDigit(prev) {
				continue
			}
		}
		if citationKeyLen(content[i+1:]) > 0 {
			return true
		}
	}
	return false
}

// citationKeyLen returns the length of the citation key at the start of b,
// which is what follows an @, or zero if there is none. By Pandoc's rules a
// key starts with a letter, a digit or an underscore, and may have single
// punctuation marks inside it, but not at its end. A key in braces may hold
// anything: @{https://example.com}.
func citationKeyLen(b []byte) int {
	if len(b) > 0 && b[0] == '{' {
		for i := 1; i < len(b) && b[i] != '\n'; i++ {
			if b[i] == '}' {
				return i + 1
			}
		}
		return 0
	}
	n := 0 // The length of the key so far, which ends in a letter or digit
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			i += size
			n = i
		case n == i && n > 0 && isKeyPunctuation(r):
			i += size // Part of the key only if a letter or digit follows
		default:
			return n
		}
	}
	return n
}

func isKeyPunctuation(r rune) bool {
	switch r {
	case ':', '.', '#', '$', '%', '&', '-', '+', '?', '<', '>', '~', '/':
		return true
	}
	return false
}
