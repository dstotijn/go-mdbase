// Package mdbase implements the mdbase specification (https://mdbase.dev/spec.html),
// providing a typed, queryable interface over collections of markdown files.
package mdbase

import (
	"io/fs"
	"os"

	"github.com/dstotijn/go-mdbase/internal/frontmatter"
)

// Collection represents an opened mdbase collection.
type Collection struct {
	root   string   // Filesystem path to collection root (empty for FS-based).
	config *Config
	types  map[string]*TypeDef
	files  []*Record
	fsys   fs.FS
}

// Config returns the parsed collection configuration.
func (c *Collection) Config() *Config { return c.config }

// Types returns all loaded type definitions, keyed by name.
func (c *Collection) Types() map[string]*TypeDef { return c.types }

// Records returns all discovered records in the collection.
func (c *Collection) Records() []*Record { return c.files }

// Open opens an mdbase collection rooted at the given directory path.
func Open(dir string) (*Collection, error) {
	fsys := os.DirFS(dir)

	c, err := openFS(fsys)
	if err != nil {
		return nil, err
	}
	c.root = dir

	return c, nil
}

// OpenFS opens a read-only mdbase collection from the given filesystem.
// This is useful for testing with [testing/fstest.MapFS].
func OpenFS(fsys fs.FS) (*Collection, error) {
	return openFS(fsys)
}

func openFS(fsys fs.FS) (*Collection, error) {
	cfg, err := parseConfig(fsys)
	if err != nil {
		return nil, err
	}

	types, err := loadTypes(fsys, cfg.Settings.TypesFolder)
	if err != nil {
		return nil, err
	}

	paths, err := scanFiles(fsys, cfg.Settings)
	if err != nil {
		return nil, err
	}

	records, err := loadRecords(fsys, paths)
	if err != nil {
		return nil, err
	}

	return &Collection{
		config: cfg,
		types:  types,
		files:  records,
		fsys:   fsys,
	}, nil
}

// loadRecords reads and parses all discovered markdown files.
func loadRecords(fsys fs.FS, paths []string) ([]*Record, error) {
	records := make([]*Record, 0, len(paths))

	for _, filePath := range paths {
		data, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return nil, &Error{
				Code:    ErrFileNotFound,
				Message: "failed to read file",
				Path:    filePath,
				Err:     err,
			}
		}

		info, err := fs.Stat(fsys, filePath)
		if err != nil {
			return nil, &Error{
				Code:    ErrFileNotFound,
				Message: "failed to stat file",
				Path:    filePath,
				Err:     err,
			}
		}

		fields, body, rawYAML, err := frontmatter.Parse(data)
		if err != nil {
			return nil, &Error{
				Code:    ErrInvalidFrontmatter,
				Message: "failed to parse frontmatter",
				Path:    filePath,
				Err:     err,
			}
		}

		records = append(records, &Record{
			Path:           filePath,
			Frontmatter:    fields,
			RawFrontmatter: rawYAML,
			Body:           body,
			File:           NewFileMetadata(filePath, info.Size(), info.ModTime()),
		})
	}

	return records, nil
}
