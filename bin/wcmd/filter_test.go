package main

import "testing"

var filterMeta = map[string]any{
	"title":     "A post",
	"subtitle":  nil,
	"empty":     "",
	"blank":     "   ",
	"date":      "2024-05-01",
	"updated":   "2024-05-01T23:30:00-04:00",
	"published": true,
	"draft":     false,
	"weight":    int64(10),
	"ratio":     0.5,
	"tags":      []any{"history", "religion"},
	"notags":    []any{},
	"params":    map[string]any{"featured": true, "series": "Notes"},
	"a.b":       "dotted key",
}

func TestHasAndMissing(t *testing.T) {
	tests := []struct {
		key string
		has bool
	}{
		{"title", true},
		{"published", true},
		{"draft", true}, // false is a value
		{"weight", true},
		{"tags", true},
		{"params", true},
		{"params.featured", true},
		{"a.b", true},
		{"subtitle", false}, // null
		{"empty", false},
		{"blank", false},
		{"notags", false},
		{"undefined", false},
		{"params.undefined", false},
		{"title.nested", false},
		{"Title", false}, // Keys are case-sensitive
	}
	for _, tt := range tests {
		if got := hasFilter(tt.key)(filterMeta); got != tt.has {
			t.Errorf("has %q = %v, want %v", tt.key, got, tt.has)
		}
		if got := missingFilter(tt.key)(filterMeta); got != !tt.has {
			t.Errorf("missing %q = %v, want %v", tt.key, got, !tt.has)
		}
	}
	if hasFilter("title")(map[string]any{}) {
		t.Error("has title is true of a document with no metadata")
	}
}

func TestWhere(t *testing.T) {
	tests := []struct {
		expr string
		want bool
	}{
		// Booleans
		{"published=true", true},
		{"published==true", true},
		{"published = true", true},
		{"published=TRUE", true},
		{"published=yes", true},
		{"published=false", false},
		{"published!=true", false},
		{"published!=false", true},
		{"draft=false", true},
		{"draft!=true", true},
		{"published=maybe", false},

		// A key that is undefined or null satisfies only !=
		{"undefined=true", false},
		{"undefined!=true", true},
		{"undefined=", false},
		{"subtitle=x", false},
		{"subtitle!=x", true},
		{"undefined<5", false},
		{"undefined>5", false},

		// Strings
		{"title=A post", true},
		{`title="A post"`, true},
		{"title='A post'", true},
		{"title=a post", false},
		{"title!=Another", true},
		{"title>A", true},
		{"title<B", true},
		{"empty=", true},
		{"params.series=Notes", true},
		{"a.b=dotted key", true},

		// Numbers
		{"weight=10", true},
		{"weight=10.0", true},
		{"weight!=10", false},
		{"weight>9", true},
		{"weight>=10", true},
		{"weight<10", false},
		{"weight<=10", true},
		{"weight>9.5", true},
		{"weight=ten", false},
		{"ratio<1", true},
		{"ratio=0.5", true},

		// Lists match if any item does
		{"tags=history", true},
		{"tags=religion", true},
		{"tags=law", false},
		{"tags!=law", true},
		{"tags!=history", false},
		{"notags=history", false},
		{"notags!=history", true},

		// Dates: the value names a span of time
		{"date=2024-05-01", true},
		{"date=2024-05", true},
		{"date=2024", true},
		{"date=2023", false},
		{"date!=2023", true},
		{"date=2024-05-02", false},
		{"date>=2024", true},
		{"date>2024", false},
		{"date>2023", true},
		{"date<2024", false},
		{"date<=2024", true},
		{"date<2025", true},
		{"date>=2024-05-01", true},
		{"date>2024-05-01", false},
		{"date<2024-05-02", true},
		{"date>=2024-06", false},
		{"date<2024-06", true},
		{"date>=2024-05-01T00:00:00", true},
		{"date<2024-05-01T00:00:01", true},

		// A date keeps the day it was written with, whatever its zone
		{"updated=2024-05-01", true},
		{"updated=2024-05-02", false},
		{"updated>=2024-05-01T23:00", true},
		{"updated<2024-05-01T23:00", false},
		{"updated=2024", true},
	}
	for _, tt := range tests {
		f, err := whereFilter(tt.expr)
		if err != nil {
			t.Errorf("whereFilter(%q): %v", tt.expr, err)
			continue
		}
		if got := f(filterMeta); got != tt.want {
			t.Errorf("where %q = %v, want %v", tt.expr, got, tt.want)
		}
	}
}

func TestWhereInvalid(t *testing.T) {
	for _, expr := range []string{"", "title", "=value", "!title", "ti tle=x"} {
		if _, err := whereFilter(expr); err == nil {
			t.Errorf("whereFilter(%q) gave no error", expr)
		}
	}
}

func TestParseDateTime(t *testing.T) {
	for _, s := range []string{
		"2024-05-01",
		"2024-05-01T23:30:00-04:00",
		"2024-05-01T23:30:00Z",
		"2024-05-01T23:30:00.123Z",
		"2024-05-01T23:30:00",
		"2024-05-01T23:30",
		"2024-05-01 23:30:00",
		"2024-05-01 23:30:00 -0400",
		"2024-05-01 23:30:00 -04:00",
		"2024-05-01 23:30",
	} {
		got, ok := parseDateTime(s)
		if !ok {
			t.Errorf("parseDateTime(%q) failed", s)
			continue
		}
		if y, m, d := got.Date(); y != 2024 || m != 5 || d != 1 {
			t.Errorf("parseDateTime(%q) = %v, want May 1, 2024", s, got)
		}
	}
	for _, s := range []string{"", "May 1, 2024", "2024", "2024-13-01", "yesterday"} {
		if got, ok := parseDateTime(s); ok {
			t.Errorf("parseDateTime(%q) = %v, want failure", s, got)
		}
	}
}
