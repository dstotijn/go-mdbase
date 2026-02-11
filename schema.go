package mdbase

import (
	"io/fs"
	"path"
	"strings"

	"github.com/dstotijn/go-mdbase/internal/frontmatter"
	"github.com/goccy/go-yaml"
)

// FieldType represents the type of a field in a type definition.
type FieldType string

const (
	FieldTypeString   FieldType = "string"
	FieldTypeInteger  FieldType = "integer"
	FieldTypeNumber   FieldType = "number"
	FieldTypeBoolean  FieldType = "boolean"
	FieldTypeDate     FieldType = "date"
	FieldTypeDatetime FieldType = "datetime"
	FieldTypeTime     FieldType = "time"
	FieldTypeEnum     FieldType = "enum"
	FieldTypeList     FieldType = "list"
	FieldTypeObject   FieldType = "object"
	FieldTypeLink     FieldType = "link"
	FieldTypeAny      FieldType = "any"
)

// FieldDef describes a single field in a type schema.
type FieldDef struct {
	Type        FieldType         `yaml:"type"`
	Required    bool              `yaml:"required,omitempty"`
	Default     any               `yaml:"default,omitempty"`
	Generated   string            `yaml:"generated,omitempty"`
	Description string            `yaml:"description,omitempty"`
	Deprecated  bool              `yaml:"deprecated,omitempty"`
	Unique      bool              `yaml:"unique,omitempty"`
	Computed    string            `yaml:"computed,omitempty"`

	// String constraints.
	MinLength *int   `yaml:"min_length,omitempty"`
	MaxLength *int   `yaml:"max_length,omitempty"`
	Pattern   string `yaml:"pattern,omitempty"`

	// Number/integer constraints.
	Min *float64 `yaml:"min,omitempty"`
	Max *float64 `yaml:"max,omitempty"`

	// Enum.
	Values []string `yaml:"values,omitempty"`

	// List.
	Items    *FieldDef `yaml:"items,omitempty"`
	MinItems *int      `yaml:"min_items,omitempty"`
	MaxItems *int      `yaml:"max_items,omitempty"`

	// Object.
	Fields map[string]*FieldDef `yaml:"fields,omitempty"`

	// Link.
	Target         string `yaml:"target,omitempty"`
	ValidateExists *bool  `yaml:"validate_exists,omitempty"`
}

// MatchRule defines conditions for automatically matching files to a type.
type MatchRule struct {
	PathGlob      string            `yaml:"path_glob,omitempty"`
	FieldsPresent []string          `yaml:"fields_present,omitempty"`
	Where         map[string]any    `yaml:"where,omitempty"`
}

// TypeDef represents a type definition loaded from a file in the types folder.
type TypeDef struct {
	Name        string               `yaml:"name"`
	Description string               `yaml:"description,omitempty"`
	Version     int                  `yaml:"version,omitempty"`
	Extends     string               `yaml:"extends,omitempty"`
	Strict      *Strictness          `yaml:"strict,omitempty"`
	Match       *MatchRule           `yaml:"match,omitempty"`
	PathPattern string               `yaml:"path_pattern,omitempty"`
	Fields      map[string]*FieldDef `yaml:"fields,omitempty"`

	// resolved indicates that inheritance has been applied.
	resolved bool
}

// loadTypes reads all type definitions from the types folder in the filesystem.
func loadTypes(fsys fs.FS, typesFolder string) (map[string]*TypeDef, error) {
	types := make(map[string]*TypeDef)

	entries, err := fs.ReadDir(fsys, typesFolder)
	if err != nil {
		// If the types folder doesn't exist, that's fine — no types defined.
		if isNotExist(err) {
			return types, nil
		}
		return nil, &Error{
			Code:    ErrInvalidTypeDefn,
			Message: "failed to read types folder",
			Path:    typesFolder,
			Err:     err,
		}
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := path.Ext(name)
		if ext != ".md" {
			continue
		}

		typeName := strings.TrimSuffix(name, ext)
		filePath := path.Join(typesFolder, name)

		data, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return nil, &Error{
				Code:    ErrInvalidTypeDefn,
				Message: "failed to read type definition file",
				Path:    filePath,
				Err:     err,
			}
		}

		td, err := parseTypeDef(data, typeName, filePath)
		if err != nil {
			return nil, err
		}

		types[td.Name] = td
	}

	// Resolve inheritance.
	if err := resolveInheritance(types); err != nil {
		return nil, err
	}

	return types, nil
}

// parseTypeDef parses a single type definition markdown file.
func parseTypeDef(data []byte, expectedName, filePath string) (*TypeDef, error) {
	fields, _, _, err := frontmatter.Parse(data)
	if err != nil {
		return nil, &Error{
			Code:    ErrInvalidTypeDefn,
			Message: "failed to parse type definition frontmatter",
			Path:    filePath,
			Err:     err,
		}
	}

	// Re-marshal and unmarshal to get proper struct mapping.
	yamlBytes, err := yaml.Marshal(fields)
	if err != nil {
		return nil, &Error{
			Code:    ErrInvalidTypeDefn,
			Message: "failed to process type definition",
			Path:    filePath,
			Err:     err,
		}
	}

	var td TypeDef
	if err := yaml.Unmarshal(yamlBytes, &td); err != nil {
		return nil, &Error{
			Code:    ErrInvalidTypeDefn,
			Message: "failed to unmarshal type definition",
			Path:    filePath,
			Err:     err,
		}
	}

	// Validate name matches filename.
	if td.Name == "" {
		td.Name = expectedName
	} else if td.Name != expectedName {
		return nil, &Error{
			Code:    ErrInvalidTypeDefn,
			Message: "type name " + td.Name + " does not match filename " + expectedName,
			Path:    filePath,
		}
	}

	return &td, nil
}

// resolveInheritance applies "extends" chains, merging parent fields into children.
func resolveInheritance(types map[string]*TypeDef) error {
	for _, td := range types {
		if err := resolveType(td, types, nil); err != nil {
			return err
		}
	}
	return nil
}

// resolveType resolves a single type's inheritance, detecting circular extends.
func resolveType(td *TypeDef, types map[string]*TypeDef, seen []string) error {
	if td.resolved {
		return nil
	}

	if td.Extends == "" {
		td.resolved = true
		return nil
	}

	// Check for circular inheritance.
	for _, name := range seen {
		if name == td.Name {
			return &Error{
				Code:    ErrCircularInheritance,
				Message: "circular inheritance: " + strings.Join(append(seen, td.Name), " -> "),
			}
		}
	}

	parent, ok := types[td.Extends]
	if !ok {
		return &Error{
			Code:    ErrUnknownType,
			Message: "type " + td.Name + " extends unknown type " + td.Extends,
		}
	}

	// Resolve parent first.
	if err := resolveType(parent, types, append(seen, td.Name)); err != nil {
		return err
	}

	// Merge parent fields into child (child overrides parent).
	if parent.Fields != nil {
		if td.Fields == nil {
			td.Fields = make(map[string]*FieldDef)
		}
		for name, fieldDef := range parent.Fields {
			if _, exists := td.Fields[name]; !exists {
				td.Fields[name] = fieldDef
			}
		}
	}

	td.resolved = true
	return nil
}

func isNotExist(err error) bool {
	return err == fs.ErrNotExist || strings.Contains(err.Error(), "not exist") || strings.Contains(err.Error(), "no such file")
}
