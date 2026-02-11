package mdbase

import (
	"path"
	"strings"
	"time"
)

// Record represents a single markdown file in the collection.
type Record struct {
	// Path is the file path relative to the collection root.
	Path string

	// Frontmatter holds the parsed YAML frontmatter key-value pairs.
	// Null semantics: key present with nil value = null; key absent = undefined.
	Frontmatter map[string]any

	// RawFrontmatter is the original YAML bytes, for round-tripping.
	RawFrontmatter []byte

	// Body is the markdown content after the frontmatter.
	Body string

	// File holds filesystem metadata about the record.
	File FileMetadata

	// Types lists the names of all types matched to this record.
	Types []string
}

// FileMetadata contains filesystem information about a record's file.
type FileMetadata struct {
	// Path is the relative path from the collection root.
	Path string
	// Basename is the filename without extension.
	Basename string
	// Ext is the file extension (without leading dot).
	Ext string
	// Size is the file size in bytes.
	Size int64
	// Created is the file creation time (may equal Modified if unavailable).
	Created time.Time
	// Modified is the last modification time.
	Modified time.Time
}

// NewFileMetadata constructs FileMetadata from a path, size, and modification time.
func NewFileMetadata(filePath string, size int64, modTime time.Time) FileMetadata {
	base := path.Base(filePath)
	ext := path.Ext(base)

	return FileMetadata{
		Path:     filePath,
		Basename: strings.TrimSuffix(base, ext),
		Ext:      strings.TrimPrefix(ext, "."),
		Size:     size,
		Modified: modTime,
		Created:  modTime, // fs.FS doesn't expose creation time; use modTime as fallback.
	}
}
