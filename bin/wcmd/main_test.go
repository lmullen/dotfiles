package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	want := `{"file":"testdata/hugo.md","metadata":{"title":"A Hugo post","date":"2024-05-01T23:30:00-04:00","published":true},"body":28,"footnotes":5,"ancillary":{"headings":2,"blockquotes":0,"captions":6},"words":41}
{"file":"testdata/obsidian.md","metadata":{"title":"An Obsidian note","date":"2023-11-15","published":false},"body":16,"footnotes":4,"ancillary":{"headings":2,"blockquotes":5,"captions":0},"words":27}
{"file":"testdata/pandoc.md","metadata":{"title":"A Pandoc document","date":"2025-01-20","published":null},"body":13,"footnotes":4,"ancillary":{"headings":1,"blockquotes":0,"captions":7},"words":25}
{"file":"testdata/draft.md","metadata":{"title":null,"date":"2024-12-25","published":false},"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}
{"file":"testdata/plain.md","metadata":{"title":null,"date":null,"published":null},"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}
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

// The file in the output is the path that was given, not only its name.
func TestFilePath(t *testing.T) {
	dir := t.TempDir()
	nested := filepath.Join(dir, "content", "posts")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "a.md"), []byte("One two.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	for _, path := range []string{
		"content/posts/a.md",
		"./content/posts/a.md",
		"content/../content/posts/a.md",
		filepath.Join(nested, "a.md"), // An absolute path stays absolute
	} {
		stdout, _, _ := wcmd(t, "", path)
		var rec record
		if err := json.Unmarshal([]byte(stdout), &rec); err != nil {
			t.Fatalf("%s: not JSON: %s", path, stdout)
		}
		if rec.File != path || rec.Body != 2 {
			t.Errorf("file %q, body %d; want file %q, body 2", rec.File, rec.Body, path)
		}
		if stdout, _, _ = wcmd(t, "", "-t", path); stdout != "2 0 0 2 "+path+"\n" {
			t.Errorf("-t: got %q", stdout)
		}
	}
}

// With --total there is one line, for all the files together.
func TestTotal(t *testing.T) {
	stdout, stderr, status := wcmd(t, "", "--total", hugo, obsidian, pandoc)
	want := `{"files":3,"body":57,"footnotes":13,"ancillary":{"headings":5,"blockquotes":5,"captions":13},"words":93}` + "\n"
	if status != 0 || stderr != "" || stdout != want {
		t.Errorf("--total: status %d, stderr %q, got %q, want %q", status, stderr, stdout, want)
	}
	stdout, _, _ = wcmd(t, "", "--total", plain)
	if want := `{"files":1,"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}` + "\n"; stdout != want {
		t.Errorf("--total, one file: got %q, want %q", stdout, want)
	}
	if stdout, _, _ = wcmd(t, "", "-t", "--total", hugo, obsidian, pandoc); stdout != "57 13 23 93\n" {
		t.Errorf("-t --total: got %q", stdout)
	}
	if stdout, _, _ = wcmd(t, "One two.\n", "--total", "-t"); stdout != "2 0 0 2\n" {
		t.Errorf("-t --total, standard input: got %q", stdout)
	}
	// A file that cannot be read is left out of the totals, and reported.
	stdout, stderr, status = wcmd(t, "", "--total", plain, "testdata/nonesuch.md")
	if want := `{"files":1,"body":3,`; status != 1 || !strings.HasPrefix(stdout, want) || stderr == "" {
		t.Errorf("--total with a missing file: status %d, stderr %q, got %q", status, stderr, stdout)
	}
	// Without --total there is no total, in JSON or in text.
	stdout, _, _ = wcmd(t, "", hugo, obsidian, pandoc)
	if strings.Count(stdout, "\n") != 3 || strings.Contains(stdout, `"files"`) {
		t.Errorf("total printed without --total:\n%s", stdout)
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
		{"narrow columns", []string{"-t", plain, draft}, "3 0 0 3 testdata/plain.md\n3 0 0 3 testdata/draft.md\n"},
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
	want := `{"file":"-","metadata":{"title":"Piped","date":null,"published":null},"body":3,"footnotes":3,"ancillary":{"headings":2,"blockquotes":0,"captions":0},"words":8}` + "\n"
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
	if stdout, _, _ = wcmd(t, doc, "-t", plain, "-"); stdout != "3 0 0 3 testdata/plain.md\n3 3 2 8 -\n" {
		t.Errorf("-t file -: got %q", stdout)
	}
}

func TestLineEndingsAndByteOrderMark(t *testing.T) {
	doc := "\uFEFF---\r\ntitle: Windows\r\n---\r\n\r\nThree words here.\r\n\r\nAnd three more.\r\n"
	stdout, _, _ := wcmd(t, doc)
	want := `{"file":"-","metadata":{"title":"Windows","date":null,"published":null},"body":6,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":6}` + "\n"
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
		if want := `{"file":"-","metadata":{` + tt.want + `},"body":1,`; !strings.HasPrefix(stdout, want) {
			t.Errorf("%s: got %s, want it to start %s", tt.name, stdout, want)
		}
	}
}

func TestMissingFile(t *testing.T) {
	stdout, stderr, status := wcmd(t, "", "-t", plain, "testdata/nonesuch.md", "testdata", plain)
	if status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	wantErr := "wcmd: testdata/nonesuch.md: no such file or directory\nwcmd: testdata: is a directory\n"
	if stderr != wantErr {
		t.Errorf("stderr %q, want %q", stderr, wantErr)
	}
	// The files that can be read are still counted.
	if want := "3 0 0 3 testdata/plain.md\n3 0 0 3 testdata/plain.md\n"; stdout != want {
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
	want := `{"file":"testdata/bad-yaml.md","metadata":{"title":null,"date":null,"published":null},"body":3,"footnotes":0,"ancillary":{"headings":0,"blockquotes":0,"captions":0},"words":3}` + "\n"
	if stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
}

// Files are counted several at a time, but the output and the errors are in
// the order the files were given.
func TestManyFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	var args []string
	var want, wantErr strings.Builder
	for i := range 300 {
		name := fmt.Sprintf("%d.md", i)
		switch {
		case i%50 == 20:
			fmt.Fprintf(&wantErr, "wcmd: %s: no such file or directory\n", name)
		case i == 130 || i == 131:
			// Named twice, standard input is empty the second time.
			name = "-"
			fmt.Fprintf(&want, "%3d %3d   0 %3d -\n", 2*(131-i), 131-i, 3*(131-i))
		default:
			// The first files are the longest, so that they finish last.
			n := 300 - i
			src := strings.Repeat("word ", n) + "^[" + strings.Repeat("note ", n) + "]\n"
			if err := os.WriteFile(name, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&want, "%3d %3d   0 %3d %s\n", n, n, 2*n, name)
		}
		args = append(args, name)
	}
	stdout, stderr, status := wcmd(t, "Two words.^[Note.]\n", append(args, "-t")...)
	if status != 1 || stderr != wantErr.String() {
		t.Errorf("status %d, stderr:\n%s\nwant:\n%s", status, stderr, wantErr.String())
	}
	if stdout != want.String() {
		t.Errorf("got:\n%s\nwant:\n%s", stdout, want.String())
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
		{"total only is gone", []string{"--total-only"}, "unknown flag: --total-only"},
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
