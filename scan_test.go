package mdbase

import (
	"slices"
	"testing"
	"testing/fstest"
)

func TestScanFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"mdbase.yaml":              &fstest.MapFile{Data: []byte("spec_version: \"0.2.0\"\n")},
		"README.md":                &fstest.MapFile{Data: []byte("# Hello\n")},
		"tasks/todo.md":            &fstest.MapFile{Data: []byte("---\ntitle: Todo\n---\n")},
		"tasks/sub/deep.md":        &fstest.MapFile{Data: []byte("deep\n")},
		"notes.txt":                &fstest.MapFile{Data: []byte("not markdown\n")},
		".git/config":              &fstest.MapFile{Data: []byte("")},
		"node_modules/pkg/file.md": &fstest.MapFile{Data: []byte("")},
		"_types/task.md":           &fstest.MapFile{Data: []byte("---\nname: task\n---\n")},
		".mdbase/cache":            &fstest.MapFile{Data: []byte("")},
		"draft.draft.md":           &fstest.MapFile{Data: []byte("draft\n")},
	}

	settings := Settings{}
	settings.applyDefaults()

	paths, err := scanFiles(fsys, settings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should include markdown files.
	for _, want := range []string{"README.md", "tasks/todo.md", "tasks/sub/deep.md", "draft.draft.md"} {
		if !slices.Contains(paths, want) {
			t.Errorf("expected %q in results, got %v", want, paths)
		}
	}

	// Should exclude non-markdown, .git, node_modules, _types, .mdbase.
	for _, noWant := range []string{"notes.txt", ".git/config", "node_modules/pkg/file.md", "_types/task.md", ".mdbase/cache"} {
		if slices.Contains(paths, noWant) {
			t.Errorf("should not contain %q, got %v", noWant, paths)
		}
	}
}

func TestScanFilesWithExcludes(t *testing.T) {
	fsys := fstest.MapFS{
		"mdbase.yaml":   &fstest.MapFile{Data: []byte("spec_version: \"0.2.0\"\n")},
		"README.md":     &fstest.MapFile{Data: []byte("# Hello\n")},
		"draft.draft.md": &fstest.MapFile{Data: []byte("draft\n")},
		"tasks/todo.md":  &fstest.MapFile{Data: []byte("todo\n")},
	}

	settings := Settings{
		Exclude: []string{"*.draft.md"},
	}
	settings.applyDefaults()

	paths, err := scanFiles(fsys, settings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if slices.Contains(paths, "draft.draft.md") {
		t.Errorf("should have excluded draft.draft.md, got %v", paths)
	}
	if !slices.Contains(paths, "README.md") {
		t.Errorf("should contain README.md, got %v", paths)
	}
}

func TestScanFilesExtraExtensions(t *testing.T) {
	fsys := fstest.MapFS{
		"mdbase.yaml": &fstest.MapFile{Data: []byte("spec_version: \"0.2.0\"\n")},
		"doc.md":      &fstest.MapFile{Data: []byte("md\n")},
		"doc.mdx":     &fstest.MapFile{Data: []byte("mdx\n")},
		"doc.txt":     &fstest.MapFile{Data: []byte("txt\n")},
	}

	settings := Settings{
		Extensions: []string{"mdx"},
	}
	settings.applyDefaults()

	paths, err := scanFiles(fsys, settings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !slices.Contains(paths, "doc.md") || !slices.Contains(paths, "doc.mdx") {
		t.Errorf("expected both .md and .mdx files, got %v", paths)
	}
	if slices.Contains(paths, "doc.txt") {
		t.Errorf("should not contain .txt, got %v", paths)
	}
}

func TestScanFilesNoSubfolders(t *testing.T) {
	fsys := fstest.MapFS{
		"mdbase.yaml":   &fstest.MapFile{Data: []byte("spec_version: \"0.2.0\"\n")},
		"root.md":       &fstest.MapFile{Data: []byte("root\n")},
		"sub/nested.md": &fstest.MapFile{Data: []byte("nested\n")},
	}

	noSubfolders := false
	settings := Settings{
		IncludeSubfolders: &noSubfolders,
	}
	settings.applyDefaults()

	paths, err := scanFiles(fsys, settings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !slices.Contains(paths, "root.md") {
		t.Errorf("expected root.md, got %v", paths)
	}
	if slices.Contains(paths, "sub/nested.md") {
		t.Errorf("should not contain nested file, got %v", paths)
	}
}

func TestScanFilesNestedCollection(t *testing.T) {
	fsys := fstest.MapFS{
		"mdbase.yaml":              &fstest.MapFile{Data: []byte("spec_version: \"0.2.0\"\n")},
		"root.md":                  &fstest.MapFile{Data: []byte("root\n")},
		"nested/mdbase.yaml":       &fstest.MapFile{Data: []byte("spec_version: \"0.2.0\"\n")},
		"nested/should_skip.md":    &fstest.MapFile{Data: []byte("skip\n")},
	}

	settings := Settings{}
	settings.applyDefaults()

	paths, err := scanFiles(fsys, settings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !slices.Contains(paths, "root.md") {
		t.Errorf("expected root.md, got %v", paths)
	}
	if slices.Contains(paths, "nested/should_skip.md") {
		t.Errorf("should not contain files from nested collection, got %v", paths)
	}
}
