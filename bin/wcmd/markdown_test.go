package main

import (
	"strings"
	"testing"
)

func TestCountMarkdown(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		body      int
		footnotes int
	}{
		{"empty", "", 0, 0},
		{"paragraph", "Four words are here.", 4, 0},
		{"two paragraphs", "One two.\n\nThree four five.", 5, 0},
		{"soft line break", "One two\nthree four.", 4, 0},
		{"hard line break", "One two  \nthree four.\\\nFive.", 5, 0},

		// Markup inside a word does not split it.
		{"emphasis", "This is *very* **important** text.", 5, 0},
		{"emphasis inside a word", "It is *un*believable.", 3, 0},
		{"strikethrough", "~~Gone~~ but here.", 3, 0},
		{"escapes", `\*Not emphasis\* at all.`, 4, 0},
		{"entities", "Smith &amp; Wesson&mdash;guns&#8212;here&nbsp;now.", 5, 0},

		// Headings are prose; their attributes are not.
		{"heading", "# The title\n\nText here.", 4, 0},
		{"setext heading", "The title\n=========\n\nText here.", 4, 0},
		{"heading attributes", "## The title {#sec:title .unnumbered}\n", 2, 0},
		{"thematic break", "One.\n\n---\n\nTwo.\n\n***\n", 2, 0},

		// Code blocks are not prose. Inline code is part of its sentence.
		{"fenced code", "Before.\n\n```go\nfmt.Println(\"no\")\n```\n\nAfter.", 2, 0},
		{"tilde fence", "Before.\n\n~~~\nnot counted\n~~~\n\nAfter.", 2, 0},
		{"indented code", "Before.\n\n    not counted here\n\nAfter.", 2, 0},
		{"inline code", "Run `go test` now.", 4, 0},

		// Links count for their text, images not at all.
		{"link", "See [the text](https://example.com/a/b/c) here.", 4, 0},
		{"reference link", "See [the text][ref] here.\n\n[ref]: https://example.com/a \"A title\"\n", 4, 0},
		{"autolink", "See <https://example.com/a/b?c=d&e=f> now.", 3, 0},
		{"bare URL", "See https://example.com/a/b/ and www.example.org now.", 5, 0},
		{"email", "Write <someone@example.com> today.", 3, 0},
		{"image", "Before. ![Alternative text here](img.png \"Title\") After.", 2, 0},
		{"image with attributes", "![Caption](img.png){width=50%}\n\nAfter.", 1, 0},

		// Raw HTML: the text inside it is prose, but tags, attributes and
		// comments are not, nor are captions, code and scripts.
		{"html comment", "Before.\n\n<!--more-->\n\nAfter. <!-- not this -->", 2, 0},
		{"html comment over lines", "Before.\n\n<!--\nNot this.\n\nNor this.\n-->\n\nAfter.", 2, 0},
		{"inline html", "The 19<sup>th</sup> century, <em>emphatically</em>.", 4, 0},
		{"line break tag", "One<br>two<br/>three.", 3, 0},
		{"html paragraph", "Before.\n\n<p>These words count.</p>\n\nAfter.", 5, 0},
		{"html paragraph over lines", "<p class=\"lead\">These words\ncount <em>too</em>.</p>\n", 4, 0},
		{"html div", "<div class=\"note\">\nThese words count.\n</div>\n", 3, 0},
		{"html div around markdown", "<div class=\"note\">\n\nThese *words* count.\n\n</div>\n", 3, 0},
		{"html blocks divide words", "<p>One</p><p>two</p>\n", 2, 0},
		{"html entities", "<p>Smith &amp; Wesson&mdash;guns&nbsp;here.</p>\n", 4, 0},
		{"html image", "Before.\n\n<img src=\"a.png\" alt=\"Alternative text here\" title=\"A title\">\n\nAfter.", 2, 0},
		{"html image inline", "Before <img src=\"a.png\" alt=\"Alternative text\"> after.", 2, 0},
		{"html figure", "Before.\n\n<figure>\n<img src=\"a.png\" alt=\"Not this\">\n<figcaption>A caption</figcaption>\n</figure>\n\nAfter.", 2, 0},
		{"html figure around markdown", "<figure>\n<figcaption>\n\nA *caption* here.\n\n</figcaption>\n</figure>\n\nAfter.", 1, 0},
		{"html caption left open", "<figure>\n<figcaption>A caption\n</figure>\n\nAfter.", 1, 0},
		{"html table", "<table>\n<caption>Not this</caption>\n<tr><th>Name</th><th>Count</th></tr>\n<tr><td>one two</td><td>3</td></tr>\n</table>\n", 5, 0},
		{"html script and style", "Before.\n\n<script>\nvar x = 1;\n\nvar y = 2;\n</script>\n\n<style>\np { color: red; }\n</style>\n\nAfter.", 2, 0},
		{"html pre", "Before.\n\n<pre><code>not counted here</code></pre>\n\nAfter.", 2, 0},
		{"html code inline", "<p>Run <code>go test</code> now.</p>\n", 4, 0},
		{"html video", "<video controls>\n<source src=\"a.mp4\">\nYour browser cannot play this.\n</video>\n\nAfter.", 1, 0},
		{"html details", "<details>\n<summary>The summary</summary>\n\nThe hidden text.\n\n</details>\n", 5, 0},
		{"html inline element dropped", "Before <script>var x = 1;</script> after.", 2, 0},
		{"html link", "<p>See <a href=\"https://example.com/a/b\">the page</a>.</p>\n", 3, 0},
		{"html in a footnote", "Body.[^1]\n\n[^1]: A note.\n\n    <p>More of it.</p>\n", 1, 5},
		{"html in a list", "- item\n\n  <p>More of it.</p>\n", 4, 0},

		{"block quote", "> Quoted words here.\n>\n> And more.\n\nAfter.", 6, 0},
		{"list", "- one item\n- another item\n\n1. numbered item\n2. last", 7, 0},
		{"loose list", "- one item\n\n- another item\n\n  with a paragraph\n", 7, 0},
		{"task list", "- [ ] do this\n- [x] did that\n", 4, 0},
		{"table", "| Name | Count |\n|------|------:|\n| one two | 3 |\n", 5, 0},

		// Footnotes are counted apart from the body.
		{"footnote", "Body text.[^1]\n\n[^1]: The note text.\n", 2, 3},
		{"named footnote", "Body text.[^note]\n\n[^note]: The note text.\n", 2, 3},
		{"footnote before its reference", "[^1]: The note text.\n\nBody text.[^1]\n", 2, 3},
		{"two footnotes", "One.[^a] Two.[^b]\n\n[^a]: First note.\n[^b]: Second note here.\n", 2, 5},
		{"footnote with paragraphs", "Body.[^1]\n\n[^1]: First paragraph.\n\n    Second paragraph here.\n\nBody again.\n", 3, 5},
		{"footnote with a quote", "Body.[^1]\n\n[^1]: He said:\n\n    > Quoted in note.\n", 1, 5},
		{"footnote with code", "Body.[^1]\n\n[^1]: See `the code` here.\n", 1, 4},
		{"footnote with a URL", "Body.[^1]\n\n[^1]: See <https://example.com/a/b>.\n", 1, 2},
		{"footnote in a heading", "# Title[^1]\n\n[^1]: Note.\n", 1, 1},
		{"unreferenced footnote", "Body text.\n\n[^1]: Never referred to.\n", 2, 0},
		{"inline footnote", "Body text.^[An inline note.] More body.", 4, 3},
		{"inline footnote with markup", "Body.^[See *Smith*, [the book](https://example.com), 22.]", 1, 5},
		{"inline footnote with brackets", "Body.^[He wrote [sic] this.] End.", 2, 4},
		{"inline footnote over lines", "Body text.^[A note that\nruns on.] More.", 3, 5},
		{"inline footnote with a URL", "Body.^[See <https://example.com/a>.]", 1, 2},
		{"inline footnote in a footnote", "Body.[^1]\n\n[^1]: Outer.^[Inner note.]\n", 1, 3},
		{"unclosed inline footnote", "Body.^[Not a note here.", 5, 0},
		{"caret alone", "E = mc^2 and x^y.", 6, 0},

		// Hugo shortcodes
		{"shortcode", "Before.\n\n{{< figure src=\"a.png\" caption=\"A caption not counted\" >}}\n\nAfter.", 2, 0},
		{"shortcode inline", "Before {{< ref \"other-post.md\" >}} after.", 2, 0},
		{"shortcode between words", "End.{{< sidenote >}}A note.{{< /sidenote >}}Start.", 4, 0},
		{"shortcode over lines", "Before.\n\n{{< figure\n  src=\"a.png\"\n  caption=\"Not counted\"\n>}}\n\nAfter.", 2, 0},
		{"paired shortcode", "{{< aside >}}\nThese words count.\n{{< /aside >}}\n", 3, 0},
		{"markdown shortcode", "{{% note %}}\nThese *words* count.\n{{% /note %}}\n", 3, 0},
		{"highlight shortcode", "Before.\n\n{{< highlight go \"linenos=table\" >}}\nvar x = 1\n{{< /highlight >}}\n\nAfter.", 2, 0},
		{"inline shortcode", "Year: {{< year.inline >}}{{ now.Year }}{{< /year.inline >}}.", 1, 0},
		{"shortcode comment", "Write {{</* figure src=\"a.png\" */>}} to show it.", 4, 0},
		{"unclosed shortcode", "Odd {{< text here.", 3, 0},

		// Obsidian
		{"wikilink", "See [[Some Note]] here.", 4, 0},
		{"wikilink alias", "See [[Some Long Note Name|the note]] here.", 4, 0},
		{"wikilink heading", "See [[Note#Heading]] here.", 4, 0},
		{"wikilink block", "See [[Note#^a1b2c3]] here.", 3, 0},
		{"wikilink heading alias", "See [[Note#Heading|this]] here.", 3, 0},
		{"embed", "Before.\n\n![[image.png]]\n\n![[Other Note#Section|300]]\n\nAfter.", 2, 0},
		{"embed inline", "Before ![[image.png|A caption]] after.", 2, 0},
		{"comment", "Before %%a hidden comment%% after.", 2, 0},
		{"block comment", "Before.\n\n%%\nA hidden comment.\n\nOver two paragraphs.\n%%\n\nAfter.", 2, 0},
		{"unclosed comment", "Before %% after stays.", 3, 0},
		{"comment marker in code", "Before.\n\n```matlab\n%% Section\n```\n\nIn between.\n\n```matlab\n%% Section\n```\n\nAfter.", 4, 0},
		{"comment marker in inline code", "Use `%%` to open and `%%` to close.", 6, 0},
		{"callout", "> [!note] The title\n> The contents here.\n", 5, 0},
		{"folded callout", "> [!warning]- Folded\n> Contents.\n", 2, 0},
		{"nested callout", "> [!note]\n> Outer.\n> > [!tip]+ Inner title\n> > Inner.\n", 4, 0},
		{"block identifier", "A paragraph here. ^a1b2c3\n\n- item ^list-1\n\n> quote\n\n^quote-id\n", 5, 0},
		{"tag", "Text with a #tag here.", 5, 0},
		{"highlight", "Some ==highlighted words== here.", 4, 0},

		// Pandoc
		{"fenced div", "::: {.callout-note}\nInside the div.\n:::\n\nAfter.", 4, 0},
		{"nested fenced div", ":::: warning\n::: inner\nInside.\n:::\n::::\n", 1, 0},
		{"span attributes", "[Small caps]{.smallcaps} and [a link](https://example.com){target=_blank}.", 5, 0},
		{"code attributes", "Run `the code`{.go} now.", 4, 0},
		{"block attributes", "A paragraph.\n{.lead}\n\nAfter.", 3, 0},
		{"raw latex", "Before.\n\n\\newpage\n\n\\vspace{1em}\n\n\\begin{center}\nCentered text.\n\\end{center}\n\nAfter.", 4, 0},
		{"table caption after", "| A | B |\n|---|---|\n| c | d |\n\n: The caption of the table\n", 4, 0},
		{"table caption before", "Table: The caption of the table\n\n| A | B |\n|---|---|\n| c | d |\n", 4, 0},
		{"colon without a table", "Before.\n\n: not a caption\n", 4, 0},
		{"citation", "As argued [@smith2020, 22] and by @jones2019.", 7, 0},
		{"line block", "| The first line\n| The second line\n", 6, 0},
		{"definition list", "Term\n: The definition here.\n", 4, 0},
	}
	for _, tt := range tests {
		got := countMarkdown([]byte(tt.src))
		if got.Body != tt.body || got.Footnotes != tt.footnotes {
			t.Errorf("%s: body %d, footnotes %d; want body %d, footnotes %d\n%s",
				tt.name, got.Body, got.Footnotes, tt.body, tt.footnotes, indent(tt.src))
		}
	}
}

// Inline footnotes nested absurdly deep are still counted, without parsing
// each level of them again.
func TestDeeplyNestedInlineNotes(t *testing.T) {
	src := strings.Repeat("a ^[b ", 1000) + strings.Repeat("]", 1000)
	got := countMarkdown([]byte(src))
	if got.Body != 1 || got.Footnotes != 1999 {
		t.Errorf("body %d, footnotes %d; want body 1, footnotes 1999", got.Body, got.Footnotes)
	}
}

func indent(s string) string {
	return "\t" + strings.ReplaceAll(s, "\n", "\n\t")
}

func TestClean(t *testing.T) {
	tests := []struct {
		name, src, want string
	}{
		{"nothing to do", "Plain *text*.\n", "Plain *text*.\n"},
		{"comment", "a %%b%% c", "a   c"},
		{"shortcode", "a {{< b >}} c", "a   c"},
		{"markdown shortcode", "a {{% b %}} c", "a   c"},
		{"fenced code untouched", "```\n%%a%% {{< b >}}\n::: c\n```\n", "```\n%%a%% {{< b >}}\n::: c\n```\n"},
		{"fence in a quote", "> ```\n> %%a%%\n> ```\n", "> ```\n> %%a%%\n> ```\n"},
		{"code span untouched", "`%%a%%` and ``{{< b >}}``", "`%%a%%` and ``{{< b >}}``"},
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
	}
	for _, tt := range tests {
		if got := string(clean([]byte(tt.src))); got != tt.want {
			t.Errorf("%s: clean(%q) = %q, want %q", tt.name, tt.src, got, tt.want)
		}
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
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, src string) {
		c := countMarkdown([]byte(src))
		if c.Body < 0 || c.Footnotes < 0 {
			t.Errorf("negative count: %+v", c)
		}
	})
}
