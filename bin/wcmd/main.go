// wcmd counts the words in Markdown files of the kind that Obsidian, Hugo
// and Pandoc use. It is modeled on wc, but counts only words, and only the
// words of the prose: not metadata, code, tables, citations or math. Words
// in the body are counted apart from words in footnotes and from ancillary
// text: headings, block quotes and captions.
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
Pandoc. Only prose is counted: not YAML metadata, code, tables, citations,
math, shortcodes or comments. Words are counted apart for the body, for
footnotes, and for ancillary text: headings, block quotes and captions.

With no FILE, or when FILE is -, read standard input.

  -t, --text         print columns of text, as wc does, and not JSON: the
                     words in the body, in footnotes, in ancillary text and
                     in all of them, then the file name
      --total        print a last line with the totals for all the files
      --total-only   print only the totals
  -h, --help         show this help
      --version      show the version

By default each file is one line of JSON, with the title, date and
published fields of its YAML metadata, or null where it has none:

  {"file":"post.md","title":"A post","date":"2024-05-01","published":true,
   "body":1200,"footnotes":150,
   "ancillary":{"headings":12,"blockquotes":80,"captions":20},"words":1462}

Anything more is a job for jq:

  wcmd *.md | jq -s 'map(.body + .footnotes) | add'
  wcmd *.md | jq -c 'select(.published == true and .date >= "2024")'
  wcmd *.md | jq -r 'select(.title == null or .title == "") | .file'
`

// ancillary holds the counts of text that is prose, but is not the running
// text of the document.
type ancillary struct {
	Headings    int `json:"headings"`
	Blockquotes int `json:"blockquotes"`
	Captions    int `json:"captions"`
}

func (a ancillary) total() int { return a.Headings + a.Blockquotes + a.Captions }

// A record is the count for one file, and one line of JSON output.
type record struct {
	File      string    `json:"file"`
	Title     any       `json:"title"`
	Date      any       `json:"date"`
	Published any       `json:"published"`
	Body      int       `json:"body"`
	Footnotes int       `json:"footnotes"`
	Ancillary ancillary `json:"ancillary"`
	Words     int       `json:"words"` // All of the above
}

// A summary is the total over every file counted.
type summary struct {
	Total     bool      `json:"total"`
	Files     int       `json:"files"`
	Body      int       `json:"body"`
	Footnotes int       `json:"footnotes"`
	Ancillary ancillary `json:"ancillary"`
	Words     int       `json:"words"`
}

func (s *summary) add(r record) {
	s.Files++
	s.Body += r.Body
	s.Footnotes += r.Footnotes
	s.Ancillary.Headings += r.Ancillary.Headings
	s.Ancillary.Blockquotes += r.Ancillary.Blockquotes
	s.Ancillary.Captions += r.Ancillary.Captions
	s.Words += r.Words
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run is the whole program: it takes the command line's arguments and
// returns the exit status, which is 1 if any file could not be read or had
// metadata that could not be parsed, and 2 if the command line was wrong.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var textMode, showTotal, onlyTotal, help, showVersion bool
	flags := pflag.NewFlagSet("wcmd", pflag.ContinueOnError)
	flags.SetOutput(io.Discard) // Errors and help are printed below
	flags.BoolVarP(&textMode, "text", "t", false, "")
	flags.BoolVar(&showTotal, "total", false, "")
	flags.BoolVar(&onlyTotal, "total-only", false, "")
	flags.BoolVarP(&help, "help", "h", false, "")
	flags.BoolVar(&showVersion, "version", false, "")

	if err := flags.Parse(args); err != nil {
		fmt.Fprintf(stderr, "wcmd: %v\nTry 'wcmd --help' for more information.\n", err)
		return 2
	}
	if help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if showVersion {
		fmt.Fprintln(stdout, "wcmd", version())
		return 0
	}
	showTotal = showTotal || onlyTotal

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
	total := summary{Total: true}

	for _, name := range files {
		src, err := readFile(name, stdin)
		if err != nil {
			fmt.Fprintf(stderr, "wcmd: %s: %v\n", name, err)
			status = 1
			continue
		}
		rec, err := count(name, src)
		if err != nil {
			fmt.Fprintf(stderr, "wcmd: %s: %v\n", name, err)
			status = 1
		}
		total.add(rec)
		switch {
		case onlyTotal:
		case textMode:
			records = append(records, rec)
		default:
			enc.Encode(rec)
			out.Flush() // One line at a time, for whatever reads the pipe
		}
	}

	switch {
	case textMode:
		writeText(out, records, total, showTotal, onlyTotal, implicitStdin)
	case showTotal:
		enc.Encode(total)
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

// count counts the words in one document. A document whose metadata cannot
// be parsed is treated as having none, and is still counted, but the error
// is returned.
func count(name string, src []byte) (record, error) {
	src = bytes.TrimPrefix(src, []byte("\uFEFF")) // Byte order mark
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))

	yamlSrc, text := splitFrontMatter(src)
	meta, err := parseFrontMatter(yamlSrc)
	if err != nil {
		err = fmt.Errorf("invalid YAML metadata: %w", err)
	}
	c := countMarkdown(text)
	return record{
		File:      name,
		Title:     field(meta, "title"),
		Date:      field(meta, "date"),
		Published: field(meta, "published"),
		Body:      c[body],
		Footnotes: c[footnotes],
		Ancillary: ancillary{
			Headings:    c[headings],
			Blockquotes: c[blockquotes],
			Captions:    c[captions],
		},
		Words: c.total(),
	}, err
}

// writeText prints the counts as wc does: right-aligned columns, then the
// file name, with the totals on a last line if they were asked for.
func writeText(w io.Writer, records []record, total summary, showTotal, onlyTotal, noNames bool) {
	// Every number is as wide as the widest, which is in the totals.
	width := len(strconv.Itoa(total.Words))
	line := func(body, footnotes, ancillary, words int, name string) {
		fmt.Fprintf(w, "%*d %*d %*d %*d", width, body, width, footnotes, width, ancillary, width, words)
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
		line(r.Body, r.Footnotes, r.Ancillary.total(), r.Words, name)
	}
	if showTotal {
		label := "total"
		if onlyTotal {
			label = ""
		}
		line(total.Body, total.Footnotes, total.Ancillary.total(), total.Words, label)
	}
}

// version reports the version of the module this program was built from.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(unknown)"
}
