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
	hugo     = "testdata/hugo.md"     // body 30, footnotes 5
	obsidian = "testdata/obsidian.md" // body 23, footnotes 4
	pandoc   = "testdata/pandoc.md"   // body 16, footnotes 4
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
	want := `{"file":"testdata/hugo.md","body":30,"footnotes":5,"words":35,"meta":{"date":"2024-05-01T23:30:00-04:00","published":true,"tags":["history","religion"],"title":"A Hugo post"}}
{"file":"testdata/obsidian.md","body":23,"footnotes":4,"words":27,"meta":{"date":"2023-11-15","published":false,"title":"An Obsidian note"}}
{"file":"testdata/pandoc.md","body":16,"footnotes":4,"words":20,"meta":{"author":"Lincoln Mullen","date":"2025-01-20","title":"A Pandoc document"}}
{"file":"testdata/draft.md","body":3,"footnotes":0,"words":3,"meta":{"date":"2024-12-25","published":false,"title":null}}
{"file":"testdata/plain.md","body":3,"footnotes":0,"words":3,"meta":{}}
`
	if stdout != want {
		t.Errorf("got:\n%s\nwant:\n%s", stdout, want)
	}
	// Every line must stand by itself as JSON.
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		var rec record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Errorf("not JSON: %s: %v", line, err)
		}
	}
}

func TestJSONTotal(t *testing.T) {
	total := `{"total":true,"files":2,"body":53,"footnotes":9,"words":62}` + "\n"

	stdout, _, _ := wcmd(t, "", "--total=only", hugo, obsidian)
	if stdout != total {
		t.Errorf("--total=only: got %q, want %q", stdout, total)
	}
	stdout, _, _ = wcmd(t, "", "--total", "always", hugo, obsidian)
	if lines := strings.SplitAfter(stdout, "\n"); len(lines) != 4 || lines[2] != total {
		t.Errorf("--total always: got:\n%s", stdout)
	}
	// JSON has no total unless asked: it would get in the way in a pipe.
	stdout, _, _ = wcmd(t, "", hugo, obsidian)
	if strings.Contains(stdout, `"total"`) {
		t.Errorf("total printed by default:\n%s", stdout)
	}
}

func TestText(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"one file", []string{"-t", hugo}, "30  5 35 testdata/hugo.md\n"},
		{"several files", []string{"--text", hugo, obsidian, plain},
			"30  5 35 testdata/hugo.md\n" +
				"23  4 27 testdata/obsidian.md\n" +
				" 3  0  3 testdata/plain.md\n" +
				"56  9 65 total\n"},
		{"wider total", []string{"-t", hugo, hugo, pandoc, pandoc},
			" 30   5  35 testdata/hugo.md\n" +
				" 30   5  35 testdata/hugo.md\n" +
				" 16   4  20 testdata/pandoc.md\n" +
				" 16   4  20 testdata/pandoc.md\n" +
				" 92  18 110 total\n"},
		{"total always", []string{"-t", "--total=always", plain}, "3 0 3 testdata/plain.md\n3 0 3 total\n"},
		{"total never", []string{"-t", "--total=never", plain, plain}, "3 0 3 testdata/plain.md\n3 0 3 testdata/plain.md\n"},
		{"total only", []string{"-t", "--total=only", hugo, obsidian}, "53  9 62\n"},
		{"flags after files", []string{hugo, "-t"}, "30  5 35 testdata/hugo.md\n"},
		{"flags bundled", []string{"-tw", "published=true", hugo, obsidian}, "30  5 35 testdata/hugo.md\n30  5 35 total\n"},
		{"after a double hyphen", []string{"-t", "--", plain}, "3 0 3 testdata/plain.md\n"},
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
	doc := "---\ntitle: Piped\n---\n\nThree words here.^[And a note.]\n"

	stdout, _, status := wcmd(t, doc)
	want := `{"file":"-","body":3,"footnotes":3,"words":6,"meta":{"title":"Piped"}}` + "\n"
	if status != 0 || stdout != want {
		t.Errorf("no arguments: status %d, got %q, want %q", status, stdout, want)
	}
	// As with wc, standard input has no name unless it was named.
	if stdout, _, _ = wcmd(t, doc, "-t"); stdout != "3 3 6\n" {
		t.Errorf("-t: got %q", stdout)
	}
	if stdout, _, _ = wcmd(t, doc, "-t", "-"); stdout != "3 3 6 -\n" {
		t.Errorf("-t -: got %q", stdout)
	}
	if stdout, _, _ = wcmd(t, doc, "-t", plain, "-"); stdout != "3 0 3 testdata/plain.md\n3 3 6 -\n6 3 9 total\n" {
		t.Errorf("-t file -: got %q", stdout)
	}
}

func TestLineEndingsAndByteOrderMark(t *testing.T) {
	doc := "\uFEFF---\r\ntitle: Windows\r\n---\r\n\r\nThree words here.\r\n\r\nAnd three more.\r\n"
	stdout, _, _ := wcmd(t, doc)
	want := `{"file":"-","body":6,"footnotes":0,"words":6,"meta":{"title":"Windows"}}` + "\n"
	if stdout != want {
		t.Errorf("got %q, want %q", stdout, want)
	}
}

func TestFilters(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string // The files that pass
	}{
		{"none", nil, all},
		{"has title", []string{"--has", "title"}, []string{hugo, obsidian, pandoc}},
		{"missing title", []string{"--missing=title"}, []string{draft, plain}},
		{"has date", []string{"--has=date"}, []string{hugo, obsidian, pandoc, draft}},
		{"has published", []string{"--has=published"}, []string{hugo, obsidian, draft}},
		{"published", []string{"--where", "published=true"}, []string{hugo}},
		{"not published", []string{"-w", "published!=true"}, []string{obsidian, pandoc, draft, plain}},
		{"explicitly unpublished", []string{"-w", "published=false"}, []string{obsidian, draft}},
		{"in a year", []string{"-w", "date=2024"}, []string{hugo, draft}},
		{"since a year", []string{"-w", "date>=2024"}, []string{hugo, pandoc, draft}},
		{"before a month", []string{"-w", "date<2024-06"}, []string{hugo, obsidian}},
		{"between dates", []string{"-w", "date>=2023-11-15", "-w", "date<=2024-05-01"}, []string{hugo, obsidian}},
		{"tag", []string{"-w", "tags=history"}, []string{hugo}},
		{"title", []string{"-w", "title=A Pandoc document"}, []string{pandoc}},
		{"filters combine", []string{"--has", "title", "-w", "published!=true", "-w", "date<2025"}, []string{obsidian}},
		{"has and missing", []string{"--has", "date", "--missing", "title"}, []string{draft}},
		{"nothing passes", []string{"--has", "nonesuch"}, nil},
	}
	for _, tt := range tests {
		stdout, stderr, status := wcmd(t, "", append(tt.args, all...)...)
		if status != 0 || stderr != "" {
			t.Errorf("%s: status %d, stderr %q", tt.name, status, stderr)
		}
		var got []string
		for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
			if line == "" {
				continue
			}
			var rec record
			if err := json.Unmarshal([]byte(line), &rec); err != nil {
				t.Fatalf("%s: not JSON: %s", tt.name, line)
			}
			got = append(got, rec.File)
		}
		if strings.Join(got, " ") != strings.Join(tt.want, " ") {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

// The total covers only the files that pass the filters.
func TestFiltersAndTotal(t *testing.T) {
	stdout, _, _ := wcmd(t, "", append([]string{"-t", "--has", "title"}, all...)...)
	want := "30  5 35 testdata/hugo.md\n" +
		"23  4 27 testdata/obsidian.md\n" +
		"16  4 20 testdata/pandoc.md\n" +
		"69 13 82 total\n"
	if stdout != want {
		t.Errorf("got:\n%s\nwant:\n%s", stdout, want)
	}
	stdout, _, _ = wcmd(t, "", append([]string{"--total=only", "--has", "nonesuch"}, all...)...)
	if want := `{"total":true,"files":0,"body":0,"footnotes":0,"words":0}` + "\n"; stdout != want {
		t.Errorf("got %q, want %q", stdout, want)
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
	if want := "3 0 3 testdata/plain.md\n3 0 3 testdata/plain.md\n6 0 6 total\n"; stdout != want {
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
	if want := `{"file":"testdata/bad-yaml.md","body":3,"footnotes":0,"words":3,"meta":{}}` + "\n"; stdout != want {
		t.Errorf("stdout %q, want %q", stdout, want)
	}
	stdout, _, status = wcmd(t, "", "--has", "title", badYAML)
	if status != 1 || stdout != "" {
		t.Errorf("with a filter: status %d, stdout %q", status, stdout)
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
		{"missing argument", []string{"--where"}, "flag needs an argument"},
		{"bad total", []string{"--total=sometimes"}, `invalid argument "sometimes" for --total`},
		{"bad expression", []string{"-w", "title"}, `invalid expression "title"`},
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
