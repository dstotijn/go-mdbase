package mdbase

import (
	"io/fs"
	"path"
	"strings"

	"github.com/dstotijn/go-mdbase/internal/glob"
)

// defaultExcludes are directories always excluded from scanning.
var defaultExcludes = []string{
	".git",
	"node_modules",
}

// scanFiles walks the filesystem and returns paths of all markdown files
// that should be part of the collection.
func scanFiles(fsys fs.FS, settings Settings) ([]string, error) {
	extensions := map[string]bool{".md": true}
	for _, ext := range settings.Extensions {
		ext = strings.TrimPrefix(ext, ".")
		extensions["."+ext] = true
	}

	cacheFolder := settings.CacheFolder
	typesFolder := settings.TypesFolder
	includeSubfolders := settings.IncludeSubfolders == nil || *settings.IncludeSubfolders

	var paths []string

	err := fs.WalkDir(fsys, ".", func(filePath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if filePath == "." {
			return nil
		}

		name := d.Name()

		if d.IsDir() {
			// Skip excluded directories.
			for _, excl := range defaultExcludes {
				if name == excl {
					return fs.SkipDir
				}
			}
			if filePath == cacheFolder || filePath == typesFolder {
				return fs.SkipDir
			}

			// Skip nested collections (directories containing mdbase.yaml).
			if filePath != "." {
				if _, err := fs.Stat(fsys, path.Join(filePath, configFile)); err == nil {
					return fs.SkipDir
				}
			}

			if !includeSubfolders && filePath != "." {
				return fs.SkipDir
			}

			return nil
		}

		// Check file extension.
		ext := path.Ext(name)
		if !extensions[ext] {
			return nil
		}

		// Apply user exclude patterns.
		for _, pattern := range settings.Exclude {
			if glob.Match(pattern, filePath) || glob.Match(pattern, name) {
				return nil
			}
		}

		paths = append(paths, filePath)
		return nil
	})

	return paths, err
}
