package main

import "testing"

func TestCountWords(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{"", 0},
		{"   \n\t ", 0},
		{"hello", 1},
		{"hello world", 2},
		{"Hello, world!", 2},
		{"… — ! ?", 0},

		// Apostrophes are part of a word, straight or curly.
		{"don't", 1},
		{"don’t", 1},
		{"it's 5 o'clock", 3},
		{"the Joneses' house", 3},
		{"rock 'n' roll", 3},
		{"l'homme", 1},

		// A hyphen joins a compound into one word; a dash does not.
		{"mother-in-law", 1},
		{"twenty-first-century history", 2},
		{"non\u2011breaking", 1},
		{"1914-1918", 1},
		{"pre- and post-war", 3},
		{"x - y", 2},
		{"well -known", 2},
		{"word—word", 2},
		{"word–word", 2},
		{"word--word", 2},
		{"word---word", 2},
		{"1914–1918", 2},
		{"-5 degrees", 2},

		// Other punctuation separates words, except inside numbers and
		// abbreviations.
		{"and/or", 2},
		{"9/11", 2},
		{"U.S. history", 2},
		{"e.g., this", 2},
		{"J. R. R. Tolkien", 4},
		{"1,000.50 dollars", 2},
		{"3.14", 1},
		{"$5", 1},
		{"100%", 1},
		{"C++", 1},
		{"#tag", 1},
		{"snake_case", 1},
		{"end.Start", 1}, // No space after the period: not a sentence break
		{"Smith & Wesson", 2},

		// Not only English, and not only ASCII.
		{"naïve café", 2},
		{"e\u0301cole", 1}, // A combining accent
		{"снег идёт", 2},
		{"Hello, 世界", 3}, // Each Han character is a word
		{"👍 ok", 1},
		{"½ cup", 2},
	}
	for _, tt := range tests {
		if got := countWords(tt.text); got != tt.want {
			t.Errorf("countWords(%q) = %d, want %d", tt.text, got, tt.want)
		}
	}
}
