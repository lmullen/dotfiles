package main

import (
	"strings"
	"testing"
)

func TestCountMarkdown(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want counts
	}{
		{"empty", "", counts{}},
		{"paragraph", "Four words are here.", counts{body: 4}},
		{"two paragraphs", "One two.\n\nThree four five.", counts{body: 5}},
		{"soft line break", "One two\nthree four.", counts{body: 4}},
		{"hard line break", "One two  \nthree four.\\\nFive.", counts{body: 5}},

		// Markup inside a word does not split it.
		{"emphasis", "This is *very* **important** text.", counts{body: 5}},
		{"emphasis inside a word", "It is *un*believable.", counts{body: 3}},
		{"strikethrough", "~~Gone~~ but here.", counts{body: 3}},
		{"escapes", `\*Not emphasis\* at all.`, counts{body: 4}},
		{"entities", "Smith &amp; Wesson&mdash;guns&#8212;here&nbsp;now.", counts{body: 5}},

		// Headings are counted apart; their attributes are not counted.
		{"heading", "# The title\n\nText here.", counts{headings: 2, body: 2}},
		{"setext heading", "The title\n=========\n\nText here.", counts{headings: 2, body: 2}},
		{"heading attributes", "## The title {#sec:title .unnumbered}\n", counts{headings: 2}},
		{"heading with markup", "### A *very* `short` [title](https://example.com)\n", counts{headings: 4}},
		{"thematic break", "One.\n\n---\n\nTwo.\n\n***\n", counts{body: 2}},

		// Block quotes are counted apart, with whatever is in them.
		{"block quote", "> Quoted words here.\n>\n> And more.\n\nAfter.", counts{blockquotes: 5, body: 1}},
		{"lazy block quote", "> Quoted words\nrun on here.\n\nAfter.", counts{blockquotes: 5, body: 1}},
		{"nested block quote", "> Outer.\n>\n> > Inner words.\n", counts{blockquotes: 3}},
		{"heading in a block quote", "> ## The title\n>\n> Text.\n", counts{blockquotes: 3}},
		{"list in a block quote", "> - one item\n> - another\n", counts{blockquotes: 3}},
		{"block quote in a list", "- item\n\n  > Quoted words.\n", counts{body: 1, blockquotes: 2}},

		// Code blocks and tables are not prose. Inline code is part of its
		// sentence.
		{"fenced code", "Before.\n\n```go\nfmt.Println(\"no\")\n```\n\nAfter.", counts{body: 2}},
		{"tilde fence", "Before.\n\n~~~\nnot counted\n~~~\n\nAfter.", counts{body: 2}},
		{"fence on a list marker line", "- ```go\n  a\n\n  b\n  ```\n\nOne $x+y$ two.\n\n> [!note] Quoted words\n", counts{body: 2, blockquotes: 2}},
		{"fence in an ordered list", "1. ~~~\n   a\n   ~~~\n\nOne $x+y$ two ^abc123\n", counts{body: 2}},
		{"fence in nested markers", "> - 1) ```\n>      a\n>\n>      b\n>      ```\n\nOne $x+y$ two.\n", counts{body: 2}},
		{"comment marker in a list fence", "- ```matlab\n  %% Section\n\n  x = 1\n  ```\n\nOne two.\n\nThree %%not this%% four.\n", counts{body: 4}},
		{"list marker inside a fence", "```\n- ```\n%% a\n```\n\nOne $x+y$ two.\n", counts{body: 2}},
		{"indented code", "Before.\n\n    not counted here\n\nAfter.", counts{body: 2}},
		{"inline code", "Run `go test` now.", counts{body: 4}},
		{"table", "Before.\n\n| Name | Count |\n|------|------:|\n| one two | 3 |\n\nAfter.", counts{body: 2}},
		{"table with markup", "| *Name* | [Count](https://example.com) |\n|---|---|\n| `one` | ^[A note.] |\n", counts{}},

		// Links count for their text, not their address.
		{"link", "See [the text](https://example.com/a/b/c) here.", counts{body: 4}},
		{"reference link", "See [the text][ref] here.\n\n[ref]: https://example.com/a \"A title\"\n", counts{body: 4}},
		{"autolink", "See <https://example.com/a/b?c=d&e=f> now.", counts{body: 3}},
		{"bare URL", "See https://example.com/a/b/ and www.example.org now.", counts{body: 5}},
		{"email", "Write <someone@example.com> today.", counts{body: 3}},

		// An image that is a paragraph by itself is a figure, and its text
		// a caption. The text of any other image is not prose.
		{"figure", "Before.\n\n![A caption here](img.png \"Title\")\n\nAfter.", counts{body: 2, captions: 3}},
		{"figure with attributes", "![A *short* caption](img.png){width=50%}\n\nAfter.", counts{body: 1, captions: 3}},
		{"figure with no caption", "![](img.png)\n", counts{}},
		{"inline image", "Before ![Alternative text here](img.png) after.", counts{body: 2}},
		{"two images", "![One caption](a.png) ![Another caption](b.png)\n", counts{}},
		{"linked image", "[![Alternative text](img.png)](https://example.com)\n", counts{}},
		{"image in a list", "- ![Alternative text](img.png)\n- item\n", counts{body: 1}},

		// Raw HTML: the text inside it is prose, but tags, attributes and
		// comments are not, nor are tables, code and scripts.
		{"html comment", "Before.\n\n<!--more-->\n\nAfter. <!-- not this -->", counts{body: 2}},
		{"html comment over lines", "Before.\n\n<!--\nNot this.\n\nNor this.\n-->\n\nAfter.", counts{body: 2}},
		{"inline html comment over lines", "Before <!-- not\nthis, nor\nthis --> after.", counts{body: 2}},
		{"inline html tag over lines", "One <span\n title=\"not this\">two</span> three.", counts{body: 3}},
		{"html noscript", "Before.\n\n<noscript>\n<img src=\"a.jpg\" alt=\"Not this\">\n</noscript>\n\nAfter.", counts{body: 2}},
		{"html noscript inline", "Before <noscript><img src=\"a.jpg\" alt=\"Not this\"></noscript> after.", counts{body: 2}},
		{"inline html", "The 19<sup>th</sup> century, <em>emphatically</em>.", counts{body: 4}},
		{"line break tag", "One<br>two<br/>three.", counts{body: 3}},
		{"html paragraph", "Before.\n\n<p>These words count.</p>\n\nAfter.", counts{body: 5}},
		{"html paragraph over lines", "<p class=\"lead\">These words\ncount <em>too</em>.</p>\n", counts{body: 4}},
		{"html div", "<div class=\"note\">\nThese words count.\n</div>\n", counts{body: 3}},
		{"html div around markdown", "<div class=\"note\">\n\nThese *words* count.\n\n</div>\n", counts{body: 3}},
		{"html blocks divide words", "<p>One</p><p>two</p>\n", counts{body: 2}},
		{"html entities", "<p>Smith &amp; Wesson&mdash;guns&nbsp;here.</p>\n", counts{body: 4}},
		{"html image", "Before.\n\n<img src=\"a.png\" alt=\"Alternative text here\" title=\"A title\">\n\nAfter.", counts{body: 2}},
		{"html image inline", "Before <img src=\"a.png\" alt=\"Alternative text\"> after.", counts{body: 2}},
		{"html figure", "Before.\n\n<figure>\n<img src=\"a.png\" alt=\"Not this\">\n<figcaption>A caption</figcaption>\n</figure>\n\nAfter.", counts{body: 2, captions: 2}},
		{"html figure around markdown", "<figure>\n<figcaption>\n\nA *caption* here.\n\n</figcaption>\n</figure>\n\nAfter.", counts{body: 1, captions: 3}},
		{"html caption left open", "<figure>\n<figcaption>A caption\n</figure>\n\nAfter.", counts{body: 1, captions: 2}},
		{"html table", "<table>\n<caption>The caption</caption>\n<tr><th>Name</th><th>Count</th></tr>\n<tr><td>one two</td><td>3</td></tr>\n</table>\n\nAfter.", counts{body: 1, captions: 2}},
		{"html table around markdown", "<table>\n<tr><td>\n\nNot *this*.\n\n</td></tr>\n</table>\n\nAfter.", counts{body: 1}},
		{"html heading", "<h2 id=\"x\">The title</h2>\n\nText.", counts{headings: 2, body: 1}},
		{"html block quote", "<blockquote>\n<p>Quoted words.</p>\n</blockquote>\n\nAfter.", counts{blockquotes: 2, body: 1}},
		{"html block quote around markdown", "<blockquote>\n\nQuoted *words* here.\n\n</blockquote>\n\nAfter.", counts{blockquotes: 3, body: 1}},
		{"html script and style", "Before.\n\n<script>\nvar x = 1;\n\nvar y = 2;\n</script>\n\n<style>\np { color: red; }\n</style>\n\nAfter.", counts{body: 2}},
		{"html pre", "Before.\n\n<pre><code>not counted here</code></pre>\n\nAfter.", counts{body: 2}},
		{"html code inline", "<p>Run <code>go test</code> now.</p>\n", counts{body: 4}},
		{"html video", "<video controls>\n<source src=\"a.mp4\">\nYour browser cannot play this.\n</video>\n\nAfter.", counts{body: 1}},
		{"html details", "<details>\n<summary>The summary</summary>\n\nThe hidden text.\n\n</details>\n", counts{body: 5}},
		{"html inline element dropped", "Before <script>var x = 1;</script> after.", counts{body: 2}},
		{"html link", "<p>See <a href=\"https://example.com/a/b\">the page</a>.</p>\n", counts{body: 3}},
		{"html in a footnote", "Body.[^1]\n\n[^1]: A note.\n\n    <p>More of it.</p>\n", counts{body: 1, footnotes: 5}},
		{"html in a list", "- item\n\n  <p>More of it.</p>\n", counts{body: 4}},

		{"list", "- one item\n- another item\n\n1. numbered item\n2. last", counts{body: 7}},
		{"loose list", "- one item\n\n- another item\n\n  with a paragraph\n", counts{body: 7}},
		{"task list", "- [ ] do this\n- [x] did that\n", counts{body: 4}},

		// Footnotes are counted apart, with whatever is in them.
		{"footnote", "Body text.[^1]\n\n[^1]: The note text.\n", counts{body: 2, footnotes: 3}},
		{"named footnote", "Body text.[^note]\n\n[^note]: The note text.\n", counts{body: 2, footnotes: 3}},
		{"footnote before its reference", "[^1]: The note text.\n\nBody text.[^1]\n", counts{body: 2, footnotes: 3}},
		{"two footnotes", "One.[^a] Two.[^b]\n\n[^a]: First note.\n[^b]: Second note here.\n", counts{body: 2, footnotes: 5}},
		{"footnote with paragraphs", "Body.[^1]\n\n[^1]: First paragraph.\n\n    Second paragraph here.\n\nBody again.\n", counts{body: 3, footnotes: 5}},
		{"footnote with a quote", "Body.[^1]\n\n[^1]: He said:\n\n    > Quoted in note.\n", counts{body: 1, footnotes: 5}},
		{"footnote with code", "Body.[^1]\n\n[^1]: See `the code` here.\n", counts{body: 1, footnotes: 4}},
		{"footnote with a URL", "Body.[^1]\n\n[^1]: See <https://example.com/a/b>.\n", counts{body: 1, footnotes: 2}},
		{"footnote in a heading", "# Title[^1]\n\n[^1]: Note.\n", counts{headings: 1, footnotes: 1}},
		{"footnote in a block quote", "> Quoted.[^1]\n\n[^1]: The note.\n", counts{blockquotes: 1, footnotes: 2}},
		{"unreferenced footnote", "Body text.\n\n[^1]: Never referred to.\n", counts{body: 2}},
		{"inline footnote", "Body text.^[An inline note.] More body.", counts{body: 4, footnotes: 3}},
		{"inline footnote with markup", "Body.^[See *Smith*, [the book](https://example.com), 22.]", counts{body: 1, footnotes: 5}},
		{"inline footnote with brackets", "Body.^[He wrote [sic] this.] End.", counts{body: 2, footnotes: 4}},
		{"inline footnote over lines", "Body text.^[A note that\nruns on.] More.", counts{body: 3, footnotes: 5}},
		{"inline footnote with a URL", "Body.^[See <https://example.com/a>.]", counts{body: 1, footnotes: 2}},
		{"inline footnote in a footnote", "Body.[^1]\n\n[^1]: Outer.^[Inner note.]\n", counts{body: 1, footnotes: 3}},
		{"inline footnote in a block quote", "> Quoted.^[The note.]\n", counts{blockquotes: 1, footnotes: 2}},
		{"inline footnote in a heading", "# Title^[The note.]\n", counts{headings: 1, footnotes: 2}},
		{"unclosed inline footnote", "Body.^[Not a note here.", counts{body: 5}},
		{"caret alone", "E = mc^2 and x^y.", counts{body: 6}},

		// Hugo shortcodes are not counted, but a caption given to one is.
		{"shortcode", "Before.\n\n{{< youtube id=\"abc123\" title=\"Not counted\" >}}\n\nAfter.", counts{body: 2}},
		{"shortcode inline", "Before {{< ref \"other-post.md\" >}} after.", counts{body: 2}},
		{"shortcode between words", "End.{{< sidenote >}}A note.{{< /sidenote >}}Start.", counts{body: 4}},
		{"paired shortcode", "{{< aside >}}\nThese words count.\n{{< /aside >}}\n", counts{body: 3}},
		{"markdown shortcode", "{{% note %}}\nThese *words* count.\n{{% /note %}}\n", counts{body: 3}},
		{"highlight shortcode", "Before.\n\n{{< highlight go \"linenos=table\" >}}\nvar x = 1\n{{< /highlight >}}\n\nAfter.", counts{body: 2}},
		{"inline shortcode", "Year: {{< year.inline >}}{{ now.Year }}{{< /year.inline >}}.", counts{body: 1}},
		{"shortcode comment", "Write {{</* figure src=\"a.png\" */>}} to show it.", counts{body: 4}},
		{"unclosed shortcode", "Odd {{< text here.", counts{body: 3}},
		{"figure shortcode", "Before.\n\n{{< figure src=\"a.png\" alt=\"Not this\" caption=\"A caption that counts\" >}}\n\nAfter.", counts{body: 2, captions: 4}},
		{"figure shortcode over lines", "{{< figure\n  src=\"a.png\"\n  caption=\"A *short* caption\"\n>}}\n", counts{captions: 3}},
		{"figure shortcode with quotes", `{{< figure src="a.png" caption="He said \"yes\" twice" >}}`, counts{captions: 4}},
		{"figure shortcode with backticks", "{{< figure src=\"a.png\" caption=`A raw caption` >}}", counts{captions: 3}},
		{"figure shortcode with a link", `{{< figure src="a.png" caption="From [the archive](https://example.com/a/b)." >}}`, counts{captions: 3}},
		{"figure shortcode with no caption", `{{< figure src="a.png" title="Not this" >}}`, counts{}},

		// Obsidian
		{"wikilink", "See [[Some Note]] here.", counts{body: 4}},
		{"wikilink alias", "See [[Some Long Note Name|the note]] here.", counts{body: 4}},
		{"wikilink heading", "See [[Note#Heading]] here.", counts{body: 4}},
		{"wikilink block", "See [[Note#^a1b2c3]] here.", counts{body: 3}},
		{"wikilink heading alias", "See [[Note#Heading|this]] here.", counts{body: 3}},
		{"embed", "Before.\n\n![[image.png]]\n\n![[Other Note#Section|300]]\n\nAfter.", counts{body: 2}},
		{"embed inline", "Before ![[image.png|A caption]] after.", counts{body: 2}},
		{"comment", "Before %%a hidden comment%% after.", counts{body: 2}},
		{"block comment", "Before.\n\n%%\nA hidden comment.\n\nOver two paragraphs.\n%%\n\nAfter.", counts{body: 2}},
		{"unclosed comment", "Before %% after stays.", counts{body: 3}},
		{"comment marker in code", "Before.\n\n```matlab\n%% Section\n```\n\nIn between.\n\n```matlab\n%% Section\n```\n\nAfter.", counts{body: 4}},
		{"comment marker in inline code", "Use `%%` to open and `%%` to close.", counts{body: 6}},
		{"callout", "> [!note] The title\n> The contents here.\n", counts{blockquotes: 5}},
		{"folded callout", "> [!warning]- Folded\n> Contents.\n", counts{blockquotes: 2}},
		{"nested callout", "> [!note]\n> Outer.\n> > [!tip]+ Inner title\n> > Inner.\n", counts{blockquotes: 4}},
		{"block identifier", "A paragraph here. ^a1b2c3\n\n- item ^list-1\n\n> quote\n\n^quote-id\n", counts{body: 4, blockquotes: 1}},
		{"tag", "Text with a #tag here.", counts{body: 5}},
		{"highlight", "Some ==highlighted words== here.", counts{body: 4}},

		// Pandoc
		{"fenced div", "::: {.callout-note}\nInside the div.\n:::\n\nAfter.", counts{body: 4}},
		{"nested fenced div", ":::: warning\n::: inner\nInside.\n:::\n::::\n", counts{body: 1}},
		{"span attributes", "[Small caps]{.smallcaps} and [a link](https://example.com){target=_blank}.", counts{body: 5}},
		{"code attributes", "Run `the code`{.go} now.", counts{body: 4}},
		{"block attributes", "A paragraph.\n{.lead}\n\nAfter.", counts{body: 3}},
		{"raw latex", "Before.\n\n\\newpage\n\n\\vspace{1em}\n\n\\begin{center}\nCentered text.\n\\end{center}\n\nAfter.", counts{body: 4}},
		{"table caption after", "| A | B |\n|---|---|\n| c | d |\n\n: The caption of the table\n", counts{captions: 5}},
		{"table caption before", "Table: The caption of the table\n\n| A | B |\n|---|---|\n| c | d |\n", counts{captions: 5}},
		{"colon without a table", "Before.\n\n: not a caption\n", counts{body: 4}},
		{"line block", "| The first line\n| The second line\n", counts{body: 6}},
		{"definition list", "Term\n: The definition here.\n", counts{body: 4}},

		// Pandoc citations are not counted: what they become depends on the
		// bibliography.
		{"citation", "As argued [@smith2020, 22] and by @jones2019.", counts{body: 4}},
		{"citation with prefix and suffix", "Blah blah [see @doe99, pp. 33-35; also @smith04, chap. 1].", counts{body: 2}},
		{"several citations", "Blah [@doe99; @smith2000; @smith2004].", counts{body: 1}},
		{"citation without author", "Smith says blah [-@smith04].", counts{body: 3}},
		{"citation in text with locator", "@smith04 [p. 33] says blah.", counts{body: 2}},
		{"citation key with punctuation", "See @smith:2020-a. Then @doe_99; next.", counts{body: 3}},
		{"citation key in braces", "See @{https://example.com/a?b=c}. Next.", counts{body: 2}},
		{"citation over lines", "Blah [see @doe99, and\nalso @smith04] end.", counts{body: 2}},
		{"citation in a footnote", "Body.[^1]\n\n[^1]: See @smith2020, 22, and [@doe99, 5].\n", counts{body: 1, footnotes: 3}},
		{"citation in an inline footnote", "Body.^[See [@smith2020, 22] here.]", counts{body: 1, footnotes: 2}},
		{"citation then a link", "As @smith04 [says here](https://example.com).", counts{body: 3}},
		{"brackets that cite nothing", "A [bracketed aside] and [an @ sign].", counts{body: 6}},
		{"link text with an email", "Write to [me@example.com](mailto:me@example.com) now.", counts{body: 5}},
		{"email in text", "Write someone@example.com now.", counts{body: 3}},
		{"at sign alone", "Meet @ noon.", counts{body: 2}},

		// Math is not prose.
		{"inline math", "The value $x^2 + y^2$ is small.", counts{body: 4}},
		{"inline math with markup characters", "So $a_i * b_j$ and *more* $c_k * d$.", counts{body: 3}},
		{"display math", "Before.\n\n$$\nE = mc^2\n$$\n\nAfter.", counts{body: 2}},
		{"display math on one line", "Before $$E = mc^2$$ after.", counts{body: 2}},
		{"display math that looks like a list", "$$\nx = a\n- b\n+ c\n$$\n\nAfter.", counts{body: 1}},
		{"math environment", "Before.\n\n\\begin{align*}\na &= b \\\\\nc &= d\n\\end{align*}\n\nAfter.", counts{body: 2}},
		{"prices", "It cost $5 and then $10 more.", counts{body: 7}},
		{"price range", "Between $5–$10 or $5-$10.", counts{body: 6}},
		{"escaped dollar signs", `\$x\$ is not math.`, counts{body: 4}},
		{"math in inline code", "Write `$x$` for math.", counts{body: 4}},
		{"unclosed display math", "A $$ B.", counts{body: 2}},
		{"display math past a blank line", "A $$ B.\n\nC $$ D.", counts{body: 4}},
	}
	for _, tt := range tests {
		if got := countMarkdown([]byte(tt.src)); got != tt.want {
			t.Errorf("%s:\n\t got %s\n\twant %s\n%s", tt.name, describe(got), describe(tt.want), indent(tt.src))
		}
	}
}

func describe(c counts) string {
	names := [numBuckets]string{body: "body", headings: "headings", blockquotes: "blockquotes", captions: "captions", footnotes: "footnotes"}
	var parts []string
	for b, n := range c {
		if n != 0 {
			parts = append(parts, names[b]+" "+itoa(n))
		}
	}
	if parts == nil {
		return "nothing"
	}
	return strings.Join(parts, ", ")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for ; n > 0; n /= 10 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
	}
	return string(digits)
}

func indent(s string) string {
	return "\t" + strings.ReplaceAll(s, "\n", "\n\t")
}

// Inline footnotes nested absurdly deep are still counted, without parsing
// each level of them again.
func TestDeeplyNestedInlineNotes(t *testing.T) {
	src := strings.Repeat("a ^[b ", 1000) + strings.Repeat("]", 1000)
	want := counts{body: 1, footnotes: 1999}
	if got := countMarkdown([]byte(src)); got != want {
		t.Errorf("got %s, want %s", describe(got), describe(want))
	}
}

func TestClean(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"nothing to do", "Plain *text*.\n", "Plain *text*.\n"},
		{"comment", "a %%b%% c", "a   c"},
		{"shortcode", "a {{< b >}} c", "a   c"},
		{"markdown shortcode", "a {{% b %}} c", "a   c"},
		{"fenced code untouched", "```\n%%a%% {{< b >}} $c$\n::: d\n```\n", "```\n%%a%% {{< b >}} $c$\n::: d\n```\n"},
		{"fence in a quote", "> ```\n> %%a%%\n> ```\n", "> ```\n> %%a%%\n> ```\n"},
		{"code span untouched", "`%%a%%` and ``{{< b >}}`` and `$c$`", "`%%a%%` and ``{{< b >}}`` and `$c$`"},
		{"fence closes", "```\ncode\n```\n%%a%%\n", "```\ncode\n```\n \n"},
		{"longer fence", "````\n```\n%%a%%\n````\n%%b%%\n", "````\n```\n%%a%%\n````\n \n"},
		{"callout marker", "> [!note]+ Title\n", ">  Title\n"},
		{"div", "::: {.a}\ntext\n:::\n", "\ntext\n\n"},
		{"attributes", "[a]{.b} ![c](d){width=50%}", "[a] ![c](d)"},
		{"braces that are not attributes", "f(x){y} and [a]{b}", "f(x){y} and [a]{b}"},
		{"block identifier", "text ^abc-1\n", "text\n"},
		{"inline footnote is not an identifier", "text ^[note]\n", "text ^[note]\n"},
		{"latex", "\\newpage\ntext\n", "\ntext\n"},
		{"escaped character is not latex", "\\*text\\*\n", "\\*text\\*\n"},
		{"inline math", "a $x + y$ b", "a   b"},
		{"display math", "a $$x + y$$ b", "a   b"},
		{"display math over lines", "$$\nx\n$$\n", " \n"},
		{"prices", "$5 and $10", "$5 and $10"},
		{"escaped dollar signs", `\$x\$`, `\$x\$`},
		{"escaped backtick", "\\`%%a%%\\`", "\\` \\`"},
		{"backslash at the end of a line", "a\\\n%%b%%\n", "a\\\n \n"},
		{"math environment", "\\begin{equation}\nx\n\\end{equation}\n", " \n"},
		{"other environment", "\\begin{center}\nx\n\\end{center}\n", "\nx\n\n"},
	}
	for _, tt := range tests {
		if got, _ := clean([]byte(tt.src)); string(got) != tt.want {
			t.Errorf("%s: clean(%q) = %q, want %q", tt.name, tt.src, got, tt.want)
		}
	}
}

func TestCleanCaptions(t *testing.T) {
	src := `{{< figure src="a.png" caption="One" >}} {{< img caption="Two \"2\"" >}} {{< x >}}`
	_, captions := clean([]byte(src))
	if len(captions) != 2 || string(captions[0]) != "One" || string(captions[1]) != `Two "2"` {
		t.Errorf("captions = %q", captions)
	}
}

// No input should make the parser panic or loop, however malformed.
func FuzzCountMarkdown(f *testing.F) {
	for _, seed := range []string{
		"Text.^[note [nested] here] and [[link|alias]] ![[embed]]",
		"%%comment%% {{< shortcode >}} {{% a %}}b{{% /a %}}",
		"```\ncode\n```\n> [!note] Title\n> text ^id\n",
		"[^1]: note\n\ntext[^1] ^[",
		"{{< highlight go >}}x{{< /highlight >}} `a` ``b`",
		"[see @key, 22; @other] and @key [p. 3] $x$ $$y$$ \\$",
		"<figure><figcaption>a</figcaption></figure>\n\n<table>\n\n<blockquote>\n\n# h\n",
		"{{< figure caption=\"a ^[b]\" >}} ![c](d)\n\nTable: e\n",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		for b, n := range countMarkdown([]byte(src)) {
			if n < 0 {
				t.Errorf("negative count in bucket %d: %d", b, n)
			}
		}
	})
}
