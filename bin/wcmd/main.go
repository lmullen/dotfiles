// wcmd counts the words in Markdown files of the kind that Obsidian, Hugo
// and Pandoc use. It is modeled on wc, but counts only words, and only the
// words of the prose: not metadata, code, captions or shortcodes. Words in
// footnotes are counted separately from words in the body.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime/debug"
	"strconv"

	"github.com/spf13/pflag"
)

const usage = `Usage: wcmd [OPTION]... [FILE]...

Count the words in Markdown files of the kind used by Obsidian, Hugo and
Pandoc. Only prose is counted: not YAML metadata, code blocks, captions,
shortcodes or comments. Words in footnotes are counted apart from the body.

With no FILE, or when FILE is -, read standard input.

Output:
  -t, --text           print columns of text, as wc does, and not JSON: the
                       words in the body, in the footnotes, and in both,
                       then the file name
      --total=WHEN     when to print a line of totals: auto, always, only or
                       never (default auto: in text mode, for more than one
                       file)

Filters, on a file's YAML metadata. A file is counted only if it passes
every filter. Each may be given more than once:
      --has=KEY        KEY has a value that is not empty
      --missing=KEY    KEY is undefined, null or empty
  -w, --where=EXPR     KEY=VALUE, or KEY and VALUE with one of != < <= > >=
                       between them, such as published=true, draft!=true or
                       'date>=2024-06'

  -h, --help           show this help
      --version        show the version

By default each file is one line of JSON:

  {"file":"post.md","body":1200,"footnotes":150,"words":1350,"meta":{...}}

where meta is the file's metadata. A KEY may be a path into nested metadata
(params.featured). A date VALUE may be a year, a month, a day or a full
date and time, and stands for that whole span: date=2024 is any day of 2024.
A list matches if any item in it does, so tags=history finds that tag.

Examples:
  wcmd content/posts/*.md | jq -s 'map(.words) | add'
  wcmd --where published=true --where 'date>=2024' -t *.md
  wcmd --missing title notes/*.md | jq -r .file
`

// A record is the count for one file, and one line of JSON output.
type record struct {
	File      string         `json:"file"`
	Body      int            `json:"body"`
	Footnotes int            `json:"footnotes"`
	Words     int            `json:"words"`
	Meta      map[string]any `json:"meta"`
}

// A summary is the total over every file counted.
type summary struct {
	Total     bool `json:"total"`
	Files     int  `json:"files"`
	Body      int  `json:"body"`
	Footnotes int  `json:"footnotes"`
	Words     int  `json:"words"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is the whole program: it takes the command line's arguments and
// returns the exit status, which is 1 if any file could not be read or had
// metadata that could not be parsed, and 2 if the command line was wrong.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var (
		textMode, help, showVersion bool
		totalWhen                   string
		has, missing, where         []string
	)
	flags := pflag.NewFlagSet("wcmd", pflag.ContinueOnError)
	flags.SetOutput(io.Discard) // Errors and help are printed below
	flags.BoolVarP(&textMode, "text", "t", false, "")
	flags.StringVar(&totalWhen, "total", "auto", "")
	flags.StringArrayVar(&has, "has", nil, "")
	flags.StringArrayVar(&missing, "missing", nil, "")
	flags.StringArrayVarP(&where, "where", "w", nil, "")
	flags.BoolVarP(&help, "help", "h", false, "")
	flags.BoolVar(&showVersion, "version", false, "")

	usageError := func(err error) int {
		fmt.Fprintf(stderr, "wcmd: %v\nTry 'wcmd --help' for more information.\n", err)
		return 2
	}
	if err := flags.Parse(args); err != nil {
		return usageError(err)
	}
	if help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if showVersion {
		fmt.Fprintln(stdout, "wcmd", version())
		return 0
	}
	switch totalWhen {
	case "auto", "always", "only", "never":
	default:
		return usageError(fmt.Errorf("invalid argument %q for --total: use auto, always, only or never", totalWhen))
	}

	var filters []filter
	for _, key := range has {
		filters = append(filters, hasFilter(key))
	}
	for _, key := range missing {
		filters = append(filters, missingFilter(key))
	}
	for _, expr := range where {
		f, err := whereFilter(expr)
		if err != nil {
			return usageError(err)
		}
		filters = append(filters, f)
	}

	// With no files, read standard input, and as wc does, print no name
	// for it in text mode.
	files := flags.Args()
	implicitStdin := len(files) == 0
	if implicitStdin {
		files = []string{"-"}
	}

	out := bufio.NewWriter(stdout)
	defer out.Flush()
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)

	status := 0
	var records []record // Kept only in text mode, to line up the columns
	var total summary
	total.Total = true

	for _, name := range files {
		src, err := readFile(name, stdin)
		if err != nil {
			fmt.Fprintf(stderr, "wcmd: %s: %v\n", name, err)
			status = 1
			continue
		}
		rec, keep, err := count(name, src, filters)
		if err != nil {
			fmt.Fprintf(stderr, "wcmd: %s: %v\n", name, err)
			status = 1
		}
		if !keep {
			continue
		}
		total.Files++
		total.Body += rec.Body
		total.Footnotes += rec.Footnotes
		total.Words += rec.Words
		switch {
		case totalWhen == "only":
		case textMode:
			records = append(records, rec)
		default:
			enc.Encode(rec)
			out.Flush() // One line at a time, for whatever reads the pipe
		}
	}

	showTotal := totalWhen == "always" || totalWhen == "only" ||
		(totalWhen == "auto" && textMode && len(files) > 1)
	switch {
	case !textMode:
		if showTotal {
			enc.Encode(total)
		}
	default:
		writeText(out, records, total, showTotal, totalWhen == "only", implicitStdin)
	}
	return status
}

// readFile reads a file, or standard input if the name is a hyphen.
func readFile(name string, stdin io.Reader) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(stdin)
	}
	src, err := os.ReadFile(name)
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return nil, pathErr.Err // The name is printed by the caller
	}
	return src, err
}

// count counts the words in one document. It reports whether the document
// passed the filters. A document whose metadata cannot be parsed is treated
// as having none, and is still counted, but the error is returned.
func count(name string, src []byte, filters []filter) (rec record, keep bool, err error) {
	src = bytes.TrimPrefix(src, []byte("\uFEFF")) // Byte order mark
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))

	yamlSrc, body := splitFrontMatter(src)
	meta, err := parseFrontMatter(yamlSrc)
	if err != nil {
		meta = map[string]any{}
		err = fmt.Errorf("invalid YAML metadata: %w", err)
	}
	for _, f := range filters {
		if !f(meta) {
			return rec, false, err
		}
	}
	c := countMarkdown(body)
	rec = record{
		File:      name,
		Body:      c.Body,
		Footnotes: c.Footnotes,
		Words:     c.Body + c.Footnotes,
		Meta:      meta,
	}
	return rec, true, err
}

// writeText prints the counts as wc does: right-aligned columns, then the
// file name, with the totals on a last line.
func writeText(w io.Writer, records []record, total summary, showTotal, onlyTotal, noNames bool) {
	// Every number is as wide as the widest, which is in the totals.
	width := len(strconv.Itoa(total.Words))
	line := func(body, footnotes, words int, name string) {
		fmt.Fprintf(w, "%*d %*d %*d", width, body, width, footnotes, width, words)
		if name != "" {
			fmt.Fprintf(w, " %s", name)
		}
		fmt.Fprintln(w)
	}
	for _, r := range records {
		name := r.File
		if noNames {
			name = ""
		}
		line(r.Body, r.Footnotes, r.Words, name)
	}
	if showTotal {
		label := "total"
		if onlyTotal {
			label = ""
		}
		line(total.Body, total.Footnotes, total.Words, label)
	}
}

// version reports the version of the module this program was built from.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(unknown)"
}
