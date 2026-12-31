package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// wcmd runs the program with the given arguments and standard input.
func wcmd(t *testing.T, stdin string, args ...string) (stdout, stderr string, status int) {
	t.Helper()
	var out, errs bytes.Buffer
	status = run(args, strings.NewReader(stdin), &out, &errs)
	return out.String(), errs.String(), status
}

// The test documents, and the counts worked out by hand for each.
var (
	hugo     = "testdata/hugo.md"     // body 28, footnotes 5, headings 2, captions 6
	obsidian = "testdata/obsidian.md" // body 16, footnotes 4, headings 2, blockquotes 5
	pandoc   = "testdata/pandoc.md"   // body 13, footnotes 4, headings 1, captions 7
	draft    = "testdata/draft.md"    // body 3
	plain    = "testdata/plain.md"    // body 3
	badYAML  = "testdata/bad-yaml.md" // body 3
	all      = []string{hugo, obsidian, pandoc, draft, plain}
)

func TestJSON(t *testing.T) {
	stdout, stderr, status := wcmd(t, "", all...)
	if status != 0 || stderr != "" {
		t.Fatalf("status %d, stderr %q", status, stderr)
	}
	want := `{"file":"testdata/hugo.md","title":"A Hugo post","date":"2024-05-01T23:30:00-04:00","published":true,"body":28,"footnotes":5,"ancillary":{"headings":2,"blockquotes":0,"captions":6},"words":41}
{"file":"testdata/obsidian.md","title":"An Obsidian note","date":"2023-11-15","published":false,"body":16,"footnotes":4,"ancillary":{"headings":2,"blockquotes":5,"captions":0},"words":27}
{"file":"testdata/pandoc.md","title":"A Pandoc document","date":"2025-01-20","published":null,"body":13,"footnotes":4,"ancillary":{"headings":1,"blockquotes":0,"captions":7},"words":25}
{"file":"testdata/draft.md","title":null,"date":"2024-12-25","published":false,"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}
{"file":"testdata/plain.md","title":null,"date":null,"published":null,"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}
`
	if stdout != want {
		t.Errorf("got:\n%s\nwant:\n%s", stdout, want)
	}
	// Every line must stand by itself as JSON, and add up.
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		var rec record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Errorf("not JSON: %s: %v", line, err)
		}
		if rec.Words != rec.Body+rec.Footnotes+rec.Ancillary.total() {
			t.Errorf("words is not the sum of the counts: %s", line)
		}
	}
}

func TestJSONTotal(t *testing.T) {
	total := `{"total":true,"files":3,"body":57,"footnotes":13,"ancillary":{"headings":5,"blockquotes":5,"captions":13},"words":93}` + "\n"

	stdout, _, _ := wcmd(t, "", "--total-only", hugo, obsidian, pandoc)
	if stdout != total {
		t.Errorf("--total-only: got %q, want %q", stdout, total)
	}
	stdout, _, _ = wcmd(t, "", "--total", hugo, obsidian, pandoc)
	if lines := strings.SplitAfter(stdout, "\n"); len(lines) != 5 || lines[3] != total {
		t.Errorf("--total: got:\n%s", stdout)
	}
	// There is no total unless it is asked for.
	stdout, _, _ = wcmd(t, "", hugo, obsidian, pandoc)
	if strings.Contains(stdout, `"total"`) || strings.Count(stdout, "\n") != 3 {
		t.Errorf("total printed by default:\n%s", stdout)
	}
	// One file can have a total too, and no files a total of nothing.
	stdout, _, _ = wcmd(t, "", "--total-only", plain)
	if want := `{"total":true,"files":1,"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}` + "\n"; stdout != want {
		t.Errorf("--total-only, one file: got %q, want %q", stdout, want)
	}
}

func TestText(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"one file", []string{"-t", hugo}, "28  5  8 41 testdata/hugo.md\n"},
		{"several files", []string{"--text", hugo, obsidian, pandoc, plain},
			"28  5  8 41 testdata/hugo.md\n" +
				"16  4  7 27 testdata/obsidian.md\n" +
				"13  4  8 25 testdata/pandoc.md\n" +
				" 3  0  0  3 testdata/plain.md\n"},
		{"total", []string{"-t", "--total", hugo, obsidian, pandoc, plain},
			"28  5  8 41 testdata/hugo.md\n" +
				"16  4  7 27 testdata/obsidian.md\n" +
				"13  4  8 25 testdata/pandoc.md\n" +
				" 3  0  0  3 testdata/plain.md\n" +
				"60 13 23 96 total\n"},
		{"wider total", []string{"-t", "--total", hugo, hugo, obsidian},
			" 28   5   8  41 testdata/hugo.md\n" +
				" 28   5   8  41 testdata/hugo.md\n" +
				" 16   4   7  27 testdata/obsidian.md\n" +
				" 72  14  23 109 total\n"},
		{"total of one file", []string{"-t", "--total", plain}, "3 0 0 3 testdata/plain.md\n3 0 0 3 total\n"},
		{"total only", []string{"-t", "--total-only", hugo, obsidian}, "44  9 15 68\n"},
		{"total only wins", []string{"-t", "--total", "--total-only", hugo, obsidian}, "44  9 15 68\n"},
		{"flags after files", []string{hugo, "-t"}, "28  5  8 41 testdata/hugo.md\n"},
		{"after a double hyphen", []string{"-t", "--", plain}, "3 0 0 3 testdata/plain.md\n"},
	}
	for _, tt := range tests {
		stdout, stderr, status := wcmd(t, "", tt.args...)
		if status != 0 || stderr != "" {
			t.Errorf("%s: status %d, stderr %q", tt.name, status, stderr)
		}
		if stdout != tt.want {
			t.Errorf("%s: got:\n%s\nwant:\n%s", tt.name, stdout, tt.want)
		}
	}
}

func TestStdin(t *testing.T) {
	doc := "---\ntitle: Piped\n---\n\n# A heading\n\nThree words here.^[And a note.]\n"

	stdout, _, status := wcmd(t, doc)
	want := `{"file":"-","title":"Piped","date":null,"published":null,"body":3,"footnotes":3,"ancillary":{"headings":2,"blockquotes":0,"captions":0},"words":8}` + "\n"
	if status != 0 || stdout != want {
		t.Errorf("no arguments: status %d, got %q, want %q", status, stdout, want)
	}
	// As with wc, standard input has no name unless it was named.
	if stdout, _, _ = wcmd(t, doc, "-t"); stdout != "3 3 2 8\n" {
		t.Errorf("-t: got %q", stdout)
	}
	if stdout, _, _ = wcmd(t, doc, "-t", "-"); stdout != "3 3 2 8 -\n" {
		t.Errorf("-t -: got %q", stdout)
	}
	if stdout, _, _ = wcmd(t, doc, "-t", "--total", plain, "-"); stdout != " 3  0  0  3 testdata/plain.md\n 3  3  2  8 -\n 6  3  2 11 total\n" {
		t.Errorf("-t --total file -: got %q", stdout)
	}
}

func TestLineEndingsAndByteOrderMark(t *testing.T) {
	doc := "\uFEFF---\r\ntitle: Windows\r\n---\r\n\r\nThree words here.\r\n\r\nAnd three more.\r\n"
	stdout, _, _ := wcmd(t, doc)
	want := `{"file":"-","title":"Windows","date":null,"published":null,"body":6,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":6}` + "\n"
	if stdout != want {
		t.Errorf("got %q, want %q", stdout, want)
	}
}

// The metadata in the output is what the document has, of any type, and
// null for a key it lacks.
func TestMetadataFields(t *testing.T) {
	tests := []struct {
		name, meta, want string
	}{
		{"all three", "title: A\ndate: 2024-05-01\npublished: true\n", `"title":"A","date":"2024-05-01","published":true`},
		{"others ignored", "title: A\nauthor: B\ntags: [c, d]\ndraft: true\n", `"title":"A","date":null,"published":null`},
		{"null and empty", "title:\ndate: \"\"\npublished: false\n", `"title":null,"date":"","published":false`},
		{"date and time", "date: 2024-05-01T10:30:00-04:00\n", `"title":null,"date":"2024-05-01T10:30:00-04:00","published":null`},
		{"a year alone is a number", "date: 2024\n", `"title":null,"date":2024,"published":null`},
		{"capitalized keys", "Title: A\nDate: 2024-05-01\nPublished: true\n", `"title":"A","date":"2024-05-01","published":true`},
		{"markup in a title", "title: 'The <em>title</em> & more'\n", `"title":"The <em>title</em> & more","date":null,"published":null`},
	}
	for _, tt := range tests {
		stdout, stderr, status := wcmd(t, "---\n"+tt.meta+"---\n\nText.\n")
		if status != 0 || stderr != "" {
			t.Errorf("%s: status %d, stderr %q", tt.name, status, stderr)
		}
		if want := `{"file":"-",` + tt.want + `,"body":1,`; !strings.HasPrefix(stdout, want) {
			t.Errorf("%s: got %s, want it to start %s", tt.name, stdout, want)
		}
	}
}

func TestMissingFile(t *testing.T) {
	stdout, stderr, status := wcmd(t, "", "-t", "--total", plain, "testdata/nonesuch.md", "testdata", plain)
	if status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	wantErr := "wcmd: testdata/nonesuch.md: no such file or directory\nwcmd: testdata: is a directory\n"
	if stderr != wantErr {
		t.Errorf("stderr %q, want %q", stderr, wantErr)
	}
	// The files that can be read are still counted.
	if want := "3 0 0 3 testdata/plain.md\n3 0 0 3 testdata/plain.md\n6 0 0 6 total\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
}

// Metadata that cannot be parsed is reported, and the file is counted as
// though it had none.
func TestInvalidMetadata(t *testing.T) {
	stdout, stderr, status := wcmd(t, "", badYAML)
	if status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	if !strings.HasPrefix(stderr, "wcmd: testdata/bad-yaml.md: invalid YAML metadata: ") {
		t.Errorf("stderr %q", stderr)
	}
	want := `{"file":"testdata/bad-yaml.md","title":null,"date":null,"published":null,"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}` + "\n"
	if stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
}

func TestUsageErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		message string
	}{
		{"unknown flag", []string{"--bogus"}, "unknown flag: --bogus"},
		{"unknown short flag", []string{"-x"}, "unknown shorthand flag"},
		{"filters are gone", []string{"--where", "published=true"}, "unknown flag: --where"},
		{"flag with a value it does not take", []string{"--total=always"}, "invalid argument"},
	}
	for _, tt := range tests {
		stdout, stderr, status := wcmd(t, "", tt.args...)
		if status != 2 || stdout != "" {
			t.Errorf("%s: status %d, stdout %q", tt.name, status, stdout)
		}
		if !strings.HasPrefix(stderr, "wcmd: ") || !strings.Contains(stderr, tt.message) ||
			!strings.HasSuffix(stderr, "Try 'wcmd --help' for more information.\n") {
			t.Errorf("%s: stderr %q", tt.name, stderr)
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		stdout, stderr, status := wcmd(t, "", flag)
		if status != 0 || stderr != "" || !strings.HasPrefix(stdout, "Usage: wcmd ") {
			t.Errorf("%s: status %d, stderr %q, stdout %q", flag, status, stderr, stdout)
		}
	}
	stdout, _, status := wcmd(t, "", "--version")
	if status != 0 || !strings.HasPrefix(stdout, "wcmd ") {
		t.Errorf("--version: status %d, stdout %q", status, stdout)
	}
}
