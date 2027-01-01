# wcmd

Counts the words in Markdown files of the kind that Obsidian, Hugo and Pandoc use. It is modeled on `wc`, but it counts only words, and only the words of the prose: not the YAML metadata, code, tables, citations, math, shortcodes or comments. It counts three kinds of text apart: the body, the footnotes, and ancillary text, which is headings, block quotes and captions.

```
wcmd [OPTION]... [FILE]...
```

With no file, or when the file is `-`, it reads standard input. It counts several files at a time, one for each CPU, but the output is always in the order the files were given.

| Option | |
|---|---|
| `-t`, `--text` | Print columns of text, as `wc` does, and not JSON |
| `--total` | Print only the totals for all the files, and not a line for each file |
| `-h`, `--help` | Show the help |
| `--version` | Show the version |

## Install

```
go install github.com/lmullen/dotfiles/bin/wcmd@latest
```

The Brewfiles install it this way. From a checkout, run `go install .` in this directory. It needs Go 1.26.

## Output

By default each file is one line of JSON:

```json
{"file":"content/posts/a.md","metadata":{"title":"A post","date":"2024-05-01","published":true},"body":1200,"footnotes":150,"ancillary":{"headings":12,"blockquotes":80,"captions":20},"words":1462}
```

- `file` is the path to the file as it was given on the command line, directories and all, so a relative path stays relative. For standard input it is `-`.
- `metadata` has the `title`, `date` and `published` fields of the file's YAML metadata, each `null` where the file has none. The date is given as it is written in the file. The keys are found in any capitalization.
- `body`, `footnotes` and the three counts in `ancillary` are words of each kind. Every word is counted in exactly one of them.
- `words` is all of them added up.

With `--total` there is one line, for all the files together, and none for each file:

```json
{"files":2,"body":2000,"footnotes":150,"ancillary":{"headings":20,"blockquotes":80,"captions":20},"words":2270}
```

With `-t` the output is columns of text, as from `wc`: the words in the body, in the footnotes, in ancillary text and in all of them, then the path.

```
1200  150  112 1462 content/posts/a.md
 800    0    8  808 content/posts/b.md
```

With `-t --total` it is the four totals alone:

```
2000 150 120 2270
```

## Filtering and adding up with jq

`wcmd` counts, and leaves the rest to `jq`. That includes totals for only some of the files, since `--total` covers every file named.

```
# The words in the body and footnotes of all the files
wcmd *.md | jq -s 'map(.body + .footnotes) | add'

# Published posts from 2024 on
wcmd *.md | jq -c 'select(.metadata.published == true and .metadata.date >= "2024")'

# Posts of 2024 that are not published, whether false or not said
wcmd *.md | jq -c 'select(.metadata.published != true and (.metadata.date // "" | startswith("2024")))'

# Files with no title: absent, null or empty
wcmd *.md | jq -r 'select(.metadata.title == null or .metadata.title == "") | .file'

# Totals for the published posts only
wcmd *.md | jq -s 'map(select(.metadata.published == true)) | {files: length, body: map(.body) | add}'

# Columns of text, as from -t, for the published posts only
wcmd *.md | jq -r 'select(.metadata.published == true) | [.body, .footnotes, .words, .file] | @tsv'

# A table by date
wcmd *.md | jq -r '[.metadata.date, .body, .file] | @tsv' | sort
```

Dates written in the ISO form (`2024-05-01`, `2024-05-01T10:30:00-04:00`) sort and compare correctly as strings.

## What is counted

The file is parsed as Markdown, by [goldmark](https://github.com/yuin/goldmark), the parser Hugo uses, and the words of its text are counted.

`body`:

- Paragraphs and list items.
- The text of a link, but not its address. A bare URL or an email address is one word.
- Inline code, which is part of its sentence.
- An Obsidian wikilink, as the text a reader sees: the alias of `[[Note|alias]]`, the name of `[[Note]]`.
- Text inside raw HTML, such as a `<p>` or a `<div>`.
- The text between an opening and a closing Hugo shortcode.

`footnotes`:

- Footnotes that the text refers to (`[^1]`), however many paragraphs they have.
- Pandoc and Obsidian inline footnotes (`^[like this]`).

`ancillary.headings`:

- Markdown headings and HTML `<h1>` to `<h6>`.

`ancillary.blockquotes`:

- Markdown block quotes and HTML `<blockquote>`. An Obsidian callout is a block quote.

`ancillary.captions`:

- The `caption` given to a Hugo shortcode, such as `figure`.
- The text of a Markdown image that is a paragraph by itself, which Pandoc makes the caption of a figure.
- HTML `<figcaption>` and `<caption>`.
- Pandoc table captions (`Table: ...`, or `: ...` next to a table).

Where text could be of two kinds, it is counted as the later in this order: headings, block quotes, captions, footnotes. So a heading inside a block quote is part of the block quote, and anything inside a footnote is part of the footnote.

Not counted:

- YAML metadata: a block at the very start of the file between `---` lines.
- Code blocks, fenced or indented, and HTML `<pre>`.
- Tables, Markdown or HTML.
- Pandoc citations: `[@smith2020, 22]` with everything in its brackets, and `@smith2020` in the text with any locator in brackets after it.
- Math: `$...$`, `$$...$$`, and LaTeX math environments such as `\begin{equation}`.
- Images that are not figures, and their alternative text, including Obsidian embeds (`![[file]]`) and HTML `<img>`.
- Hugo shortcodes themselves (`{{< ... >}}` and `{{% ... %}}`) with their parameters, and everything inside `highlight`, which is code, and inline shortcodes, which are templates.
- Comments: HTML (`<!-- ... -->`, so also `<!--more-->`) and Obsidian (`%% ... %%`).
- HTML tags and attributes, and the contents of `<script>`, `<style>`, `<noscript>` and embedded media.
- Markers that are not text: the `[!note]` of an Obsidian callout, block identifiers (`^a1b2c3`), Pandoc attributes (`{#id .class}`), the fences of Pandoc divs (`:::`), and a line that is only a LaTeX command (`\newpage`).
- A footnote that is defined but never referred to, which neither Hugo nor Pandoc would print.

Some limits:

- Anything that looks like a citation is taken for one, so a handle such as `@someone` is not counted.
- A dollar sign opens math only by Pandoc's rules, which keep prices from being taken for math: `$5 and $10` is counted.
- TOML and JSON metadata, which Hugo also allows, is not recognized.

## What a word is

Text is divided at the word boundaries of the Unicode Text Segmentation standard ([UAX #29](https://unicode.org/reports/tr29/)), and a piece is a word if it has at least one letter or number in it. This is slower than splitting at spaces, and more correct:

- Punctuation and symbols alone are not words: an `&` or a dash set off by spaces counts for nothing.
- Words joined by a dash or a slash are separate words: `word—word` and `and/or` are two each.
- An apostrophe, straight or curly, is part of a word: `don't` and `Jones’s` are one each.
- Periods and commas inside abbreviations and numbers do not divide them: `U.S.`, `e.g.` and `1,000.50` are one each.
- Markup inside a word does not divide it: `*un*believable` is one.
- Chinese and Japanese, which are written without spaces between words, are counted roughly by the character, as most word counters do.

There is one departure from the standard, which breaks at every hyphen. A hyphenated compound such as `mother-in-law` or `well-known` counts as one word, as it does in a word processor and for a publisher's word limit. This costs nothing in speed.

## Exit status

`0` if all went well, `1` if a file could not be read or its metadata could not be parsed, and `2` if the command line was wrong. A file whose metadata cannot be parsed is reported, and is still counted, as though it had no metadata.

## Tests

```
go test ./...
```

GitHub Actions runs them, with `gofmt`, `go vet` and a build, for every Go module in the repository: see `.github/workflows/go.yml`.
