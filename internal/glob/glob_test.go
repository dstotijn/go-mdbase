package glob

import "testing"

func TestMatch(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		// Standard glob patterns.
		{"*.md", "foo.md", true},
		{"*.md", "foo.txt", false},
		{"*.md", "dir/foo.md", false},

		// Double-star patterns.
		{"**/*.md", "foo.md", true},
		{"**/*.md", "a/foo.md", true},
		{"**/*.md", "a/b/c/foo.md", true},
		{"**/*.md", "foo.txt", false},

		// Prefix with double-star.
		{"tasks/**/*.md", "tasks/foo.md", true},
		{"tasks/**/*.md", "tasks/a/b/foo.md", true},
		{"tasks/**/*.md", "other/foo.md", false},

		// Double-star matching zero segments.
		{"tasks/**", "tasks/foo.md", true},
		{"tasks/**", "tasks/a/b/c", true},

		// Exact match.
		{"README.md", "README.md", true},
		{"README.md", "docs/README.md", false},

		// Wildcard in filename.
		{"*.draft.md", "post.draft.md", true},
		{"*.draft.md", "draft.md", false},

		// Patterns with directory separators.
		{"docs/*.md", "docs/guide.md", true},
		{"docs/*.md", "docs/sub/guide.md", false},
		{"docs/**/*.md", "docs/sub/guide.md", true},

		// Single character wildcard.
		{"?.md", "a.md", true},
		{"?.md", "ab.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern+"_"+tt.path, func(t *testing.T) {
			got := Match(tt.pattern, tt.path)
			if got != tt.want {
				t.Errorf("Match(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
			}
		})
	}
}
