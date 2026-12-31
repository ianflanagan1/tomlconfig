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

// refused is the full paths of the keys in a document that Parse refuses: those
// its ParseFunc never reads, and those it reads but can do without.
type refused struct {
	unread   []string
	optional []string
}

func (r refused) with(other refused) refused {
	return refused{
		unread:   slices.Concat(r.unread, other.unread),
		optional: slices.Concat(r.optional, other.optional),
	}
}

// refusedKeys returns the keys in root that a parser never reads or can do
// without, in order. A table that is read, alone or in an array, has its own keys
// checked; one that isn't is named as a whole.
//
// fails reports whether the parser fails on a document. It must not fail on
// root itself, so failing on root with one key's value withheld means that the
// parser reads that key, and failing on root without the key that it requires it.
func refusedKeys(root map[string]any, fails func(map[string]any) bool) refused {
	return refusedInTable("", root, fails)
}

// refusedInTable is refusedKeys for the table at path. fails reports whether the
// parser fails on the document with another table in this one's place.
func refusedInTable(path string, table map[string]any, fails func(map[string]any) bool) refused {
	found := refused{unread: nil, optional: nil}
	for _, key := range slices.Sorted(maps.Keys(table)) {
		failsWith := func(value any) bool {
			changed := maps.Clone(table)
			changed[key] = value
			return fails(changed)
		}
		if !failsWith(withheld{}) {
			found.unread = append(found.unread, keyPath(path, key))
			continue
		}
		without := maps.Clone(table)
		delete(without, key)
		if !fails(without) {
			found.optional = append(found.optional, keyPath(path, key))
		}
		found = found.with(refusedInValue(keyPath(path, key), table[key], failsWith))
	}
	return found
}

// refusedInValue returns the refused keys inside a value that is read: those of
// a table, or of each table in an array.
func refusedInValue(path string, value any, fails func(any) bool) refused {
	found := refused{unread: nil, optional: nil}
	switch v := value.(type) {
	case map[string]any:
		return refusedInTable(path, v, func(table map[string]any) bool { return fails(table) })
	case []any:
		for i, element := range v {
			failsWith := func(value any) bool {
				changed := slices.Clone(v)
				changed[i] = value
				return fails(changed)
			}
			found = found.with(refusedInValue(elementPath(path, i), element, failsWith))
		}
		return found
	default:
		return found
	}
}
