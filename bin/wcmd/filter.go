package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A filter decides from a document's metadata whether the document is
// counted.
type filter func(meta map[string]any) bool

// hasFilter keeps documents in which key has a value that is not empty.
func hasFilter(key string) filter {
	return func(meta map[string]any) bool { return !isEmpty(lookup(meta, key)) }
}

// missingFilter keeps documents in which key is undefined, null or empty.
func missingFilter(key string) filter {
	return func(meta map[string]any) bool { return isEmpty(lookup(meta, key)) }
}

var whereRe = regexp.MustCompile(`^\s*([^\s=!<>]+)\s*(==|!=|<=|>=|=|<|>)\s*(.*?)\s*$`)

// whereFilter keeps documents whose metadata satisfies an expression of the
// form KEY OP VALUE, where OP is one of = != < <= > >=.
func whereFilter(expr string) (filter, error) {
	m := whereRe.FindStringSubmatch(expr)
	if m == nil {
		return nil, fmt.Errorf("invalid expression %q: expected KEY=VALUE, with = != < <= > or >=", expr)
	}
	key, op, want := m[1], m[2], m[3]
	if op == "==" {
		op = "="
	}
	if len(want) >= 2 && (want[0] == '"' || want[0] == '\'') && want[len(want)-1] == want[0] {
		want = want[1 : len(want)-1]
	}
	return func(meta map[string]any) bool { return matches(lookup(meta, key), op, want) }, nil
}

// lookup finds a key in the metadata. A key that is not found as written is
// read as a dotted path into nested maps, so "params.featured" finds the
// "featured" key inside "params".
func lookup(meta map[string]any, key string) any {
	if v, ok := meta[key]; ok {
		return v
	}
	head, rest, ok := strings.Cut(key, ".")
	if !ok {
		return nil
	}
	if sub, ok := meta[head].(map[string]any); ok {
		return lookup(sub, rest)
	}
	return nil
}

// isEmpty reports whether a value is undefined or null, a string of nothing
// but whitespace, or a list or map with nothing in it.
func isEmpty(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(v) == ""
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	}
	return false
}

// matches reports whether a metadata value satisfies OP VALUE. A value that
// is undefined or null satisfies only !=. A list satisfies = (and the
// ordering operators) if any of its items does, and != if none of its items
// equals the value.
func matches(v any, op, want string) bool {
	if op == "!=" {
		return !matches(v, "=", want)
	}
	switch v := v.(type) {
	case nil, map[string]any:
		return false
	case []any:
		for _, item := range v {
			if matches(item, op, want) {
				return true
			}
		}
		return false
	case bool:
		b, err := parseBool(want)
		return err == nil && op == "=" && v == b
	case int64:
		return compareNumber(float64(v), op, want)
	case float64:
		return compareNumber(v, op, want)
	case string:
		if t, ok := parseDateTime(v); ok {
			if from, to, ok := parseDateRange(want); ok {
				return compareDate(t, op, from, to)
			}
		}
		return ordered(strings.Compare(v, want), op)
	}
	return false
}

func parseBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "true", "yes":
		return true, nil
	case "false", "no":
		return false, nil
	}
	return false, fmt.Errorf("not a boolean: %q", s)
}

func compareNumber(v float64, op, want string) bool {
	w, err := strconv.ParseFloat(want, 64)
	if err != nil {
		return false
	}
	switch {
	case v < w:
		return ordered(-1, op)
	case v > w:
		return ordered(1, op)
	}
	return ordered(0, op)
}

// ordered turns the result of a three-way comparison into the answer to op.
func ordered(cmp int, op string) bool {
	switch op {
	case "=":
		return cmp == 0
	case "<":
		return cmp < 0
	case "<=":
		return cmp <= 0
	case ">":
		return cmp > 0
	case ">=":
		return cmp >= 0
	}
	return false
}

// compareDate compares a date in the metadata with the span of time
// [from, to) that the filter's value names. A value of 2024 names the whole
// year, so date=2024 is true of any day in it, date<2024 of any day before
// it, and date>2024 of any day after it.
func compareDate(t time.Time, op string, from, to time.Time) bool {
	switch op {
	case "=":
		return !t.Before(from) && t.Before(to)
	case "<":
		return t.Before(from)
	case "<=":
		return t.Before(to)
	case ">":
		return !t.Before(to)
	case ">=":
		return !t.Before(from)
	}
	return false
}

// The ways a date and time is written in metadata, tried in order.
var dateTimeLayouts = []string{
	"2006-01-02",
	time.RFC3339Nano,
	"2006-01-02T15:04:05",
	"2006-01-02T15:04Z07:00",
	"2006-01-02T15:04",
	"2006-01-02 15:04:05Z07:00",
	"2006-01-02 15:04:05 Z07:00",
	"2006-01-02 15:04:05 -0700",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
}

// parseDateTime reads a date, with or without a time, from metadata. It
// keeps the date and the time of day as written and drops the time zone: a
// post dated late on May 1 in New York belongs to May 1, though it was
// already May 2 in UTC.
func parseDateTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range dateTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			y, m, d := t.Date()
			return time.Date(y, m, d, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC), true
		}
	}
	return time.Time{}, false
}

// parseDateRange reads a filter's value as the span of time it names: a
// year, a month, a day, or an exact date and time.
func parseDateRange(s string) (from, to time.Time, ok bool) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse("2006", s); err == nil {
		return t, t.AddDate(1, 0, 0), true
	}
	if t, err := time.Parse("2006-01", s); err == nil {
		return t, t.AddDate(0, 1, 0), true
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, t.AddDate(0, 0, 1), true
	}
	if t, ok := parseDateTime(s); ok {
		return t, t.Add(time.Nanosecond), true
	}
	return time.Time{}, time.Time{}, false
}
