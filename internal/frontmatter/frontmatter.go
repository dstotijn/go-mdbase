// Package frontmatter handles parsing and serializing YAML frontmatter
// in markdown files, preserving null/missing/empty semantics.
package frontmatter

import (
	"bytes"
	"errors"

	"github.com/goccy/go-yaml"
)

var delimiter = []byte("---")

// Parse splits a markdown file into frontmatter fields and body content.
// Returns the parsed fields as map[string]any, the body text, the raw YAML
// bytes (for round-tripping), and any error.
//
// Null semantics:
//   - "field:" or "field: null" or "field: ~" → key present, value is nil
//   - "field: ''" → key present, value is ""
//   - Key absent → key not in map
func Parse(data []byte) (fields map[string]any, body string, rawYAML []byte, err error) {
	data = bytes.TrimLeft(data, "\xef\xbb\xbf") // Strip BOM if present.

	// Check for opening delimiter.
	if !bytes.HasPrefix(data, delimiter) {
		// No frontmatter — entire content is body.
		return nil, string(data), nil, nil
	}

	// Find closing delimiter.
	rest := data[len(delimiter):]
	// The opening delimiter must be followed by a newline.
	if len(rest) == 0 || (rest[0] != '\n' && rest[0] != '\r') {
		return nil, string(data), nil, nil
	}
	rest = rest[1:]
	if len(rest) > 0 && rest[0] == '\n' && data[len(delimiter)] == '\r' {
		rest = rest[1:]
	}

	// The closing delimiter can be at the very start of rest (empty frontmatter)
	// or after a newline.
	var after []byte

	if bytes.HasPrefix(rest, delimiter) {
		rawYAML = rest[:0]
		after = rest[len(delimiter):]
	} else {
		closeIdx := bytes.Index(rest, append([]byte("\n"), delimiter...))
		if closeIdx == -1 {
			// Try with \r\n.
			closeIdx = bytes.Index(rest, append([]byte("\r\n"), delimiter...))
			if closeIdx == -1 {
				return nil, "", nil, errors.New("frontmatter: missing closing delimiter")
			}
		}
		rawYAML = rest[:closeIdx]
		after = rest[closeIdx+1+len(delimiter):] // Skip newline + delimiter.
	}

	// The closing delimiter must be followed by newline or EOF.
	if len(after) > 0 {
		if after[0] == '\r' {
			after = after[1:]
		}
		if len(after) > 0 && after[0] == '\n' {
			after = after[1:]
		}
	}
	body = string(after)

	// Parse YAML.
	fields = make(map[string]any)
	if len(bytes.TrimSpace(rawYAML)) > 0 {
		if err := yaml.Unmarshal(rawYAML, &fields); err != nil {
			return nil, "", rawYAML, err
		}
	}

	return fields, body, rawYAML, nil
}

// Serialize writes fields as YAML frontmatter followed by the body content.
func Serialize(fields map[string]any, body string) ([]byte, error) {
	var buf bytes.Buffer

	if len(fields) > 0 {
		yamlBytes, err := yaml.Marshal(fields)
		if err != nil {
			return nil, err
		}

		buf.Write(delimiter)
		buf.WriteByte('\n')
		buf.Write(yamlBytes)
		// go-yaml Marshal already ends with a newline.
		buf.Write(delimiter)
		buf.WriteByte('\n')
	}

	buf.WriteString(body)
	return buf.Bytes(), nil
}
