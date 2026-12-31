package main

import (
	"unicode"

	"github.com/rivo/uniseg"
)

// countWords counts the words in a piece of plain text.
//
// The text is split at the word boundaries defined by the Unicode Text
// Segmentation standard (UAX #29), and a segment is a word if it contains at
// least one letter or number. So punctuation, symbols and whitespace are not
// words; "don't", "U.S." and "1,000.50" are one word each; and words joined
// only by a dash or a slash ("word—word", "and/or") are separate words.
//
// The one departure from the standard is the hyphen. UAX #29 breaks at every
// hyphen, but a hyphenated compound such as "mother-in-law" is one word by
// the convention of word processors and publishers, so words joined by a
// single hyphen, with no space on either side, count as one.
func countWords(s string) int {
	const (
		other      = iota // the last segment was neither of the below
		word              // the last segment was a word
		wordHyphen        // the last two segments were a word and a hyphen
	)
	n, prev, state := 0, other, -1
	for len(s) > 0 {
		var seg string
		seg, s, state = uniseg.FirstWordInString(s, state)
		switch {
		case isWord(seg):
			if prev != wordHyphen {
				n++
			}
			prev = word
		case prev == word && isHyphen(seg):
			prev = wordHyphen
		default:
			prev = other
		}
	}
	return n
}

// isWord reports whether a segment contains a letter or a number.
func isWord(seg string) bool {
	for _, r := range seg {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return true
		}
	}
	return false
}

// isHyphen reports whether a segment is a single hyphen: the ASCII
// hyphen-minus, the Unicode hyphen, or the non-breaking hyphen. Dashes are
// not hyphens.
func isHyphen(seg string) bool {
	return seg == "-" || seg == "\u2010" || seg == "\u2011"
}
