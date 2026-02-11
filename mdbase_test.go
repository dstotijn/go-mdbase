package mdbase

import (
	"testing"
	"testing/fstest"
)

func TestOpenFS(t *testing.T) {
	fsys := fstest.MapFS{
		"mdbase.yaml": &fstest.MapFile{Data: []byte(`spec_version: "0.2.0"
name: "Test Collection"
description: "A test collection"
settings:
  extensions: ["mdx"]
`)},
		"_types/task.md": &fstest.MapFile{Data: []byte(`---
name: task
description: "A task type"
fields:
  title:
    type: string
    required: true
  status:
    type: enum
    values: [open, in_progress, done]
    default: open
---
Tasks represent units of work.
`)},
		"_types/note.md": &fstest.MapFile{Data: []byte(`---
name: note
fields:
  content:
    type: string
---
`)},
		"tasks/todo.md": &fstest.MapFile{Data: []byte(`---
title: Fix the bug
status: open
priority: 3
---
Need to fix the login issue.
`)},
		"tasks/done.md": &fstest.MapFile{Data: []byte(`---
title: Write docs
status: done
---
Documentation is complete.
`)},
		"notes/idea.md": &fstest.MapFile{Data: []byte(`---
content: An interesting idea
---
More details here.
`)},
		"README.md": &fstest.MapFile{Data: []byte(`# My Collection

This is a test.
`)},
		"page.mdx": &fstest.MapFile{Data: []byte(`---
title: MDX Page
---
Some MDX content.
`)},
	}

	c, err := OpenFS(fsys)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check config.
	if c.Config().Name != "Test Collection" {
		t.Errorf("name = %q, want %q", c.Config().Name, "Test Collection")
	}

	// Check types.
	if len(c.Types()) != 2 {
		t.Errorf("types count = %d, want 2", len(c.Types()))
	}
	if c.Types()["task"] == nil {
		t.Error("expected 'task' type")
	}
	if c.Types()["note"] == nil {
		t.Error("expected 'note' type")
	}

	// Check records.
	records := c.Records()
	if len(records) != 5 {
		t.Errorf("records count = %d, want 5", len(records))
	}

	// Verify a specific record.
	var todoRecord *Record
	for _, r := range records {
		if r.Path == "tasks/todo.md" {
			todoRecord = r
			break
		}
	}
	if todoRecord == nil {
		t.Fatal("expected to find tasks/todo.md")
	}
	if todoRecord.Frontmatter["title"] != "Fix the bug" {
		t.Errorf("title = %v, want %q", todoRecord.Frontmatter["title"], "Fix the bug")
	}
	if todoRecord.Body != "Need to fix the login issue.\n" {
		t.Errorf("body = %q", todoRecord.Body)
	}
	if todoRecord.File.Basename != "todo" {
		t.Errorf("basename = %q, want %q", todoRecord.File.Basename, "todo")
	}
	if todoRecord.File.Ext != "md" {
		t.Errorf("ext = %q, want %q", todoRecord.File.Ext, "md")
	}

	// Verify README (no frontmatter).
	var readme *Record
	for _, r := range records {
		if r.Path == "README.md" {
			readme = r
			break
		}
	}
	if readme == nil {
		t.Fatal("expected to find README.md")
	}
	if readme.Frontmatter != nil {
		t.Errorf("README should have nil frontmatter, got %v", readme.Frontmatter)
	}
	if readme.Body != "# My Collection\n\nThis is a test.\n" {
		t.Errorf("README body = %q", readme.Body)
	}

	// Verify .mdx file was included.
	var mdxRecord *Record
	for _, r := range records {
		if r.Path == "page.mdx" {
			mdxRecord = r
			break
		}
	}
	if mdxRecord == nil {
		t.Fatal("expected to find page.mdx (extra extension)")
	}
}

func TestOpenFSMissingConfig(t *testing.T) {
	fsys := fstest.MapFS{
		"README.md": &fstest.MapFile{Data: []byte("hello\n")},
	}

	_, err := OpenFS(fsys)
	if err == nil {
		t.Fatal("expected error for missing config")
	}
}

func TestOpenFSInvalidVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"mdbase.yaml": &fstest.MapFile{Data: []byte("spec_version: \"1.0.0\"\n")},
	}

	_, err := OpenFS(fsys)
	if err == nil {
		t.Fatal("expected error for unsupported version")
	}
	mdErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if mdErr.Code != ErrUnsupportedVersion {
		t.Errorf("error code = %v, want %v", mdErr.Code, ErrUnsupportedVersion)
	}
}
