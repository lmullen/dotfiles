package main

import (
	"reflect"
	"testing"
)

func TestSplitFrontMatter(t *testing.T) {
	tests := []struct {
		name, src, meta, body string
	}{
		{"none", "Just text.\n", "", "Just text.\n"},
		{"empty document", "", "", ""},
		{"block", "---\ntitle: A\n---\nText.\n", "title: A\n", "Text.\n"},
		{"closed with dots", "---\ntitle: A\n...\nText.\n", "title: A\n", "Text.\n"},
		{"empty block", "---\n---\nText.\n", "", "Text.\n"},
		{"nothing after block", "---\ntitle: A\n---", "title: A\n", ""},
		{"trailing spaces", "--- \ntitle: A\n---\t\nText.\n", "title: A\n", "Text.\n"},
		{"never closed", "---\ntitle: A\nText.\n", "", "---\ntitle: A\nText.\n"},
		{"not at the start", "Text.\n---\ntitle: A\n---\n", "", "Text.\n---\ntitle: A\n---\n"},
		{"blank line first", "\n---\ntitle: A\n---\n", "", "\n---\ntitle: A\n---\n"},
		{"longer rule", "----\ntitle: A\n----\n", "", "----\ntitle: A\n----\n"},
		{"dots do not open", "...\ntitle: A\n...\n", "", "...\ntitle: A\n...\n"},
		{"rule inside body", "---\ntitle: A\n---\nOne\n\n---\n\nTwo\n", "title: A\n", "One\n\n---\n\nTwo\n"},
	}
	for _, tt := range tests {
		meta, body := splitFrontMatter([]byte(tt.src))
		if string(meta) != tt.meta || string(body) != tt.body {
			t.Errorf("%s: splitFrontMatter(%q) = %q, %q; want %q, %q",
				tt.name, tt.src, meta, body, tt.meta, tt.body)
		}
	}
}

func TestParseFrontMatter(t *testing.T) {
	src := `title: "A post"
subtitle:
empty: ""
date: 2024-05-01
updated: 2024-05-02T10:30:00-04:00
published: true
draft: false
weight: 10
ratio: 0.5
year: "2024"
tags: [history, religion]
authors:
  - name: Lincoln
params:
  featured: true
`
	want := map[string]any{
		"title":     "A post",
		"subtitle":  nil,
		"empty":     "",
		"date":      "2024-05-01", // As written, not a timestamp
		"updated":   "2024-05-02T10:30:00-04:00",
		"published": true,
		"draft":     false,
		"weight":    int64(10),
		"ratio":     0.5,
		"year":      "2024",
		"tags":      []any{"history", "religion"},
		"authors":   []any{map[string]any{"name": "Lincoln"}},
		"params":    map[string]any{"featured": true},
	}
	got, err := parseFrontMatter([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseFrontMatter:\n got %#v\nwant %#v", got, want)
	}
}

func TestParseFrontMatterEmpty(t *testing.T) {
	for _, src := range []string{"", "\n", "# only a comment\n", "~\n"} {
		got, err := parseFrontMatter([]byte(src))
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("parseFrontMatter(%q) = %#v, %v; want an empty map", src, got, err)
		}
	}
}

func TestParseFrontMatterInvalid(t *testing.T) {
	for _, src := range []string{
		"title: [unclosed\n",
		"title: A\n  bad: indent\n",
		"- a list\n- not a map\n",
		"just a string\n",
	} {
		if got, err := parseFrontMatter([]byte(src)); err == nil {
			t.Errorf("parseFrontMatter(%q) = %#v, want an error", src, got)
		}
	}
}

func TestParseFrontMatterAlias(t *testing.T) {
	got, err := parseFrontMatter([]byte("a: &x [1, 2]\nb: *x\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"a": []any{int64(1), int64(2)}, "b": []any{int64(1), int64(2)}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestField(t *testing.T) {
	meta := map[string]any{"title": "A", "Date": "2024-05-01", "PUBLISHED": true, "Published": false, "subtitle": nil}
	tests := []struct {
		name string
		want any
	}{
		{"title", "A"},
		{"date", "2024-05-01"}, // In any capitalization
		{"published", true},    // The first in order, of two
		{"subtitle", nil},
		{"author", nil},
	}
	for _, tt := range tests {
		if got := field(meta, tt.name); got != tt.want {
			t.Errorf("field(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
	if got := field(nil, "title"); got != nil {
		t.Errorf("field of no metadata = %v, want nil", got)
	}
}
