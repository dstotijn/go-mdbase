// Package glob provides glob pattern matching with ** (double-star) support,
// which Go's standard path.Match lacks.
package glob

import (
	"path"
	"strings"
)

// Match reports whether path matches the glob pattern. Patterns use the same
// syntax as [path.Match] with the addition of "**" which matches zero or more
// path segments (directories).
//
// Examples:
//
//	"**/*.md"          matches "foo.md", "a/b/foo.md"
//	"tasks/**/*.md"    matches "tasks/foo.md", "tasks/a/b/foo.md"
//	"*.draft.md"       matches "post.draft.md"
func Match(pattern, name string) bool {
	return match(pattern, name)
}

func match(pattern, name string) bool {
	if pattern == "" {
		return name == ""
	}

	// Find next ** in pattern.
	dsIdx := strings.Index(pattern, "**")
	if dsIdx == -1 {
		// No ** left, use standard match on remaining segments.
		ok, _ := path.Match(pattern, name)
		return ok
	}

	// Match everything before the **.
	before := pattern[:dsIdx]
	after := pattern[dsIdx+2:]

	// Strip trailing slash from before and leading slash from after.
	before = strings.TrimSuffix(before, "/")
	after = strings.TrimPrefix(after, "/")

	// If before is non-empty, the name must start with a prefix matching it.
	if before != "" {
		parts := strings.Split(name, "/")
		beforeParts := strings.Split(before, "/")

		if len(parts) < len(beforeParts) {
			return false
		}

		prefix := strings.Join(parts[:len(beforeParts)], "/")
		ok, _ := path.Match(before, prefix)
		if !ok {
			return false
		}
		// Consume matched prefix.
		name = strings.Join(parts[len(beforeParts):], "/")
	}

	// ** matches zero or more segments.
	if after == "" {
		return true
	}

	// Try matching after against name with 0, 1, 2, ... segments skipped.
	parts := strings.Split(name, "/")
	for i := 0; i <= len(parts); i++ {
		remainder := strings.Join(parts[i:], "/")
		if match(after, remainder) {
			return true
		}
	}
	return false
}
