package tomlconfig

import (
	"maps"
	"slices"
)

// withheld stands in for a key's value while Parse finds out whether its
// ParseFunc reads that key: every accessor asked for the key returns
// errWithheld.
type withheld struct{}

const errWithheld = sentinelError("value withheld to find out whether its key is read")

// unreadKeys returns the full path of each key in root that a parser never
// reads, in order. A table that is read, alone or in an array, has its own keys
// checked; one that isn't is named as a whole.
//
// fails reports whether the parser fails on a document. It must not fail on
// root itself, so failing on root with one key's value withheld means that the
// parser reads that key.
func unreadKeys(root map[string]any, fails func(map[string]any) bool) []string {
	return unreadInTable("", root, fails)
}

// unreadInTable is unreadKeys for the table at path. fails reports whether the
// parser fails on the document with another table in this one's place.
func unreadInTable(path string, table map[string]any, fails func(map[string]any) bool) []string {
	var unread []string
	for _, key := range slices.Sorted(maps.Keys(table)) {
		failsWith := func(value any) bool {
			changed := maps.Clone(table)
			changed[key] = value
			return fails(changed)
		}
		if !failsWith(withheld{}) {
			unread = append(unread, keyPath(path, key))
			continue
		}
		unread = append(unread, unreadInValue(keyPath(path, key), table[key], failsWith)...)
	}
	return unread
}

// unreadInValue returns the unread keys inside a value that is read: those of
// a table, or of each table in an array.
func unreadInValue(path string, value any, fails func(any) bool) []string {
	switch v := value.(type) {
	case map[string]any:
		return unreadInTable(path, v, func(table map[string]any) bool { return fails(table) })
	case []any:
		var unread []string
		for i, element := range v {
			failsWith := func(value any) bool {
				changed := slices.Clone(v)
				changed[i] = value
				return fails(changed)
			}
			unread = append(unread, unreadInValue(elementPath(path, i), element, failsWith)...)
		}
		return unread
	default:
		return nil
	}
}
