package main

import (
	"bytes"
	"errors"
	"math"
	"strings"

	"go.yaml.in/yaml/v3"
)

// splitFrontMatter separates a YAML metadata block at the very start of a
// document from the text that follows it. The block opens with a line of
// three hyphens and closes with a line of three hyphens or, as Pandoc also
// allows, three dots. Without both lines there is no metadata, and the whole
// document is returned as the body.
func splitFrontMatter(src []byte) (meta, body []byte) {
	first, rest, ok := cutLine(src)
	if !ok || !isDelimiter(first, false) {
		return nil, src
	}
	meta = rest
	for len(rest) > 0 {
		line, after, _ := cutLine(rest)
		if isDelimiter(line, true) {
			return meta[:len(meta)-len(rest)], after
		}
		rest = after
	}
	return nil, src
}

// cutLine returns the first line of src without its newline, and what
// follows it. It reports whether the line ended in a newline.
func cutLine(src []byte) (line, rest []byte, ok bool) {
	i := bytes.IndexByte(src, '\n')
	if i < 0 {
		return src, nil, false
	}
	return src[:i], src[i+1:], true
}

// isDelimiter reports whether a line opens or closes a metadata block.
func isDelimiter(line []byte, closing bool) bool {
	s := string(bytes.TrimRight(line, " \t"))
	return s == "---" || (closing && s == "...")
}

// parseFrontMatter turns a YAML metadata block into plain values: maps with
// string keys, slices, strings, booleans, numbers and nil. Dates and times
// stay strings, exactly as written in the document, so that a date such as
// 2024-05-01 is not turned into a timestamp with a time of day and a zone
// it never had.
func parseFrontMatter(src []byte) (map[string]any, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	if doc.Kind == 0 || len(doc.Content) == 0 {
		return map[string]any{}, nil // An empty block
	}
	switch v := yamlValue(doc.Content[0], 0).(type) {
	case map[string]any:
		return v, nil
	case nil:
		return map[string]any{}, nil
	default:
		return nil, errors.New("metadata is not a set of keys and values")
	}
}

// maxYAMLDepth bounds how deeply nested the metadata may be, which also
// stops a self-referential alias from recursing forever.
const maxYAMLDepth = 64

func yamlValue(n *yaml.Node, depth int) any {
	if depth > maxYAMLDepth {
		return nil
	}
	switch n.Kind {
	case yaml.AliasNode:
		return yamlValue(n.Alias, depth+1)
	case yaml.MappingNode:
		m := make(map[string]any, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			m[n.Content[i].Value] = yamlValue(n.Content[i+1], depth+1)
		}
		return m
	case yaml.SequenceNode:
		s := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			s = append(s, yamlValue(c, depth+1))
		}
		return s
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!null":
			return nil
		case "!!bool":
			var b bool
			if n.Decode(&b) == nil {
				return b
			}
		case "!!int":
			var i int64
			if n.Decode(&i) == nil {
				return i
			}
		case "!!float":
			var f float64
			if n.Decode(&f) == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
				return f
			}
		}
		return n.Value
	}
	return nil
}

// field finds a key in a document's metadata: as named, or failing that in
// any other capitalization, as Hugo reads keys. It is nil for a key that is
// absent, as for one that is null.
func field(meta map[string]any, name string) any {
	if v, ok := meta[name]; ok {
		return v
	}
	match := ""
	for key := range meta {
		if strings.EqualFold(key, name) && (match == "" || key < match) {
			match = key // The first in order, if there is more than one
		}
	}
	if match == "" {
		return nil
	}
	return meta[match]
}
