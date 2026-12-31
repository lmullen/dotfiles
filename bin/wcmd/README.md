# wcmd

Counts the words in Markdown files of the kind that Obsidian, Hugo and Pandoc use. It is modeled on `wc`, but it counts only words, and only the words of the prose: not the YAML metadata, code, captions, shortcodes or comments. Words in footnotes are counted apart from words in the body.

```
wcmd [OPTION]... [FILE]...
```

With no file, or when the file is `-`, it reads standard input.

## Install

```
go install github.com/lmullen/dotfiles/bin/wcmd@latest
```

The Brewfiles install it this way. From a checkout, run `go install .` in this directory.

## Output

By default each file is one line of JSON, for `jq`:

```json
{"file":"post.md","body":1200,"footnotes":150,"words":1350,"meta":{"date":"2024-05-01","published":true,"title":"A post"}}
```

`words` is `body` plus `footnotes`. `meta` is the file's YAML metadata, whole, so that anything in it can be used further down the pipeline. Dates are given as they are written in the file.

With `-t` or `--text` the output is columns of text, as from `wc`: the words in the body, in the footnotes, and in both, then the file name.

```
1200  150 1350 post.md
 800    0  800 other.md
2000  150 2150 total
```

`--total=WHEN` says when to print totals, as in GNU `wc`: `auto` (the default), `always`, `only` or `never`. In text mode `auto` prints them for more than one file. In JSON `auto` never prints them, since a total would get in the way of whatever reads the pipe; when asked for, it is a last line of its own:

```json
{"total":true,"files":2,"body":2000,"footnotes":150,"words":2150}
```

## Filters

A file can be counted or passed over according to its metadata. Each of these options may be given more than once, and a file must pass all of them.

| Option | Keeps a file when |
|---|---|
| `--has=KEY` | `KEY` has a value that is not empty |
| `--missing=KEY` | `KEY` is undefined, null, an empty string or an empty list |
| `-w`, `--where=EXPR` | `EXPR` is true, where `EXPR` is `KEY=VALUE`, or one of `!=` `<` `<=` `>` `>=` in place of `=` |

How a value is compared depends on what the metadata holds:

- **Booleans.** `published=true`, `draft=false`. `yes` and `no` work too.
- **Dates.** The value may be a year, a month, a day, or a date and time, and stands for that whole span: `date=2024` is any day in 2024, `date>=2024-06` is June 1, 2024 or later, and `date<2024` is anything before 2024. A date in the metadata keeps the day it was written with, whatever its time zone.
- **Numbers** are compared as numbers, and other **strings** exactly, and in alphabetical order for `<` and `>`.
- **Lists** match if any item in them does: `tags=history`.
- A key that is **undefined or null** satisfies only `!=`. So `published!=true` finds the files where `published` is false and the files that never say.

A key is matched exactly, capitals included. A key with dots in it is a path into nested metadata, such as `params.featured`. A file with no metadata has no keys.

```
wcmd content/posts/*.md | jq -s 'map(.words) | add'
wcmd --where published=true --where 'date>=2024' -t *.md
wcmd --missing title notes/*.md | jq -r .file
wcmd *.md | jq -r '[.meta.date, .words, .file] | @tsv' | sort
```

## What is counted

The file is parsed as Markdown, by [goldmark](https://github.com/yuin/goldmark), the parser Hugo uses, and the words of its text are counted.

Counted in `body`:

- Paragraphs, headings, block quotes, list items and table cells.
- The text of a link, but not its address. A bare URL or an email address is one word.
- Inline code, which is part of its sentence.
- An Obsidian wikilink, as the text a reader sees: the alias of `[[Note|alias]]`, the name of `[[Note]]`.
- Text inside raw HTML, such as a `<p>` or a `<div>`.
- The text between an opening and a closing Hugo shortcode.

Counted in `footnotes`:

- Footnotes that the text refers to (`[^1]`), however many paragraphs they have.
- Pandoc and Obsidian inline footnotes (`^[like this]`).

Not counted:

- YAML metadata: a block at the very start of the file between `---` lines.
- Code blocks, fenced or indented, and HTML `<pre>`.
- Images and their alternative text, including Obsidian embeds (`![[file]]`) and HTML `<img>`.
- Captions: the `caption` of a Hugo `figure` shortcode, HTML `<figcaption>` and `<caption>`, and Pandoc table captions (`Table: ...`).
- Hugo shortcodes themselves (`{{< ... >}}` and `{{% ... %}}`) with their parameters, and everything inside `highlight` and inline shortcodes.
- Comments: HTML (`<!-- ... -->`, so also `<!--more-->`) and Obsidian (`%% ... %%`).
- HTML tags and attributes, and the contents of `<script>`, `<style>` and embedded media.
- Markers that are not text: the `[!note]` of an Obsidian callout, block identifiers (`^a1b2c3`), Pandoc attributes (`{#id .class}`), the fences of Pandoc divs (`:::`), and a line that is only a LaTeX command (`\newpage`).
- A footnote that is defined but never referred to, which neither Hugo nor Pandoc would print.

Some things are counted as they are written, with no attempt to work out what they would become:

- A Pandoc citation counts for its key and any locator, so `[@smith2020, 22]` is two words.
- Math is not recognized, and is counted like any other text.
- TOML and JSON metadata, which Hugo also allows, is not recognized.

## What a word is

Text is divided at the word boundaries of the Unicode Text Segmentation standard ([UAX #29](https://unicode.org/reports/tr29/)), and a piece is a word if it has at least one letter or number in it. This is slower than splitting at spaces, and more correct:

- Punctuation and symbols alone are not words: an `&` or a dash set off by spaces counts for nothing.
- Words joined by a dash or a slash are separate words: `word—word` and `and/or` are two each.
- An apostrophe, straight or curly, is part of a word: `don't` and `Jones’s` are one each.
- Periods and commas inside abbreviations and numbers do not divide them: `U.S.`, `e.g.` and `1,000.50` are one each.
- Markup inside a word does not divide it: `*un*believable` is one.
- Chinese and Japanese, which are written without spaces between words, are counted roughly by the character, as most word counters do.

There is one departure from the standard, which breaks at every hyphen. A hyphenated compound such as `mother-in-law` or `well-known` counts as one word, as it does in a word processor and for a publisher's word limit.

## Exit status

`0` if all went well, `1` if a file could not be read or its metadata could not be parsed, and `2` if the command line was wrong. A file whose metadata cannot be parsed is reported, and is still counted, as though it had no metadata.

## Tests

```
go test ./...
```
