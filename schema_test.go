package mdbase

import (
	"testing"
	"testing/fstest"
)

func TestLoadTypes(t *testing.T) {
	fsys := fstest.MapFS{
		"_types/task.md": &fstest.MapFile{Data: []byte(`---
name: task
description: "A unit of work"
fields:
  title:
    type: string
    required: true
  status:
    type: enum
    values:
      - open
      - done
    default: open
  priority:
    type: integer
    min: 1
    max: 5
---
Documentation for tasks.
`)},
		"_types/note.md": &fstest.MapFile{Data: []byte(`---
name: note
fields:
  content:
    type: string
---
`)},
	}

	types, err := loadTypes(fsys, "_types")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(types) != 2 {
		t.Fatalf("expected 2 types, got %d", len(types))
	}

	task := types["task"]
	if task == nil {
		t.Fatal("expected 'task' type")
	}
	if task.Description != "A unit of work" {
		t.Errorf("task description = %q", task.Description)
	}
	if len(task.Fields) != 3 {
		t.Errorf("task has %d fields, want 3", len(task.Fields))
	}
	titleField := task.Fields["title"]
	if titleField == nil || titleField.Type != FieldTypeString || !titleField.Required {
		t.Errorf("title field = %+v", titleField)
	}
	statusField := task.Fields["status"]
	if statusField == nil || statusField.Type != FieldTypeEnum || len(statusField.Values) != 2 {
		t.Errorf("status field = %+v", statusField)
	}
}

func TestLoadTypesNoFolder(t *testing.T) {
	fsys := fstest.MapFS{}

	types, err := loadTypes(fsys, "_types")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(types) != 0 {
		t.Errorf("expected 0 types, got %d", len(types))
	}
}

func TestLoadTypesNameMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"_types/task.md": &fstest.MapFile{Data: []byte(`---
name: wrong_name
---
`)},
	}

	_, err := loadTypes(fsys, "_types")
	if err == nil {
		t.Fatal("expected error for name mismatch")
	}
	mdErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if mdErr.Code != ErrInvalidTypeDefn {
		t.Errorf("error code = %v, want %v", mdErr.Code, ErrInvalidTypeDefn)
	}
}

func TestInheritance(t *testing.T) {
	fsys := fstest.MapFS{
		"_types/base.md": &fstest.MapFile{Data: []byte(`---
name: base
fields:
  title:
    type: string
    required: true
  created:
    type: datetime
---
`)},
		"_types/task.md": &fstest.MapFile{Data: []byte(`---
name: task
extends: base
fields:
  status:
    type: enum
    values: [open, done]
  title:
    type: string
    required: true
    max_length: 100
---
`)},
	}

	types, err := loadTypes(fsys, "_types")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	task := types["task"]
	if task == nil {
		t.Fatal("expected 'task' type")
	}

	// Should have inherited "created" from base.
	if task.Fields["created"] == nil {
		t.Error("expected inherited 'created' field")
	}
	if task.Fields["created"].Type != FieldTypeDatetime {
		t.Errorf("created type = %v, want datetime", task.Fields["created"].Type)
	}

	// Child's "title" should override parent's.
	titleField := task.Fields["title"]
	if titleField == nil {
		t.Fatal("expected 'title' field")
	}
	maxLen := 100
	if titleField.MaxLength == nil || *titleField.MaxLength != maxLen {
		t.Errorf("title max_length = %v, want %d", titleField.MaxLength, maxLen)
	}

	// Should have own "status" field.
	if task.Fields["status"] == nil {
		t.Error("expected 'status' field")
	}
}

func TestCircularInheritance(t *testing.T) {
	fsys := fstest.MapFS{
		"_types/a.md": &fstest.MapFile{Data: []byte(`---
name: a
extends: b
---
`)},
		"_types/b.md": &fstest.MapFile{Data: []byte(`---
name: b
extends: a
---
`)},
	}

	_, err := loadTypes(fsys, "_types")
	if err == nil {
		t.Fatal("expected error for circular inheritance")
	}
	mdErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if mdErr.Code != ErrCircularInheritance {
		t.Errorf("error code = %v, want %v", mdErr.Code, ErrCircularInheritance)
	}
}

func TestMatchRule(t *testing.T) {
	fsys := fstest.MapFS{
		"_types/task.md": &fstest.MapFile{Data: []byte(`---
name: task
match:
  path_glob: "tasks/**/*.md"
  fields_present:
    - status
  where:
    status: open
fields:
  status:
    type: string
---
`)},
	}

	types, err := loadTypes(fsys, "_types")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	task := types["task"]
	if task.Match == nil {
		t.Fatal("expected match rule")
	}
	if task.Match.PathGlob != "tasks/**/*.md" {
		t.Errorf("path_glob = %q", task.Match.PathGlob)
	}
	if len(task.Match.FieldsPresent) != 1 || task.Match.FieldsPresent[0] != "status" {
		t.Errorf("fields_present = %v", task.Match.FieldsPresent)
	}
	if task.Match.Where["status"] != "open" {
		t.Errorf("where = %v", task.Match.Where)
	}
}
