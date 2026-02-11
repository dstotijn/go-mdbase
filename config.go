package mdbase

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/goccy/go-yaml"
)

const (
	configFile         = "mdbase.yaml"
	supportedMajor     = 0
	supportedMinor     = 2
	defaultTypesFolder = "_types"
	defaultIDField     = "id"
	defaultCacheFolder = ".mdbase"
)

// Strictness controls how unknown fields are handled during validation.
type Strictness int

const (
	StrictOff  Strictness = iota // Unknown fields allowed silently.
	StrictWarn                   // Unknown fields produce warnings.
	StrictOn                     // Unknown fields cause validation failure.
)

func (s *Strictness) UnmarshalYAML(unmarshal func(any) error) error {
	var boolVal bool
	if err := unmarshal(&boolVal); err == nil {
		if boolVal {
			*s = StrictOn
		} else {
			*s = StrictOff
		}
		return nil
	}

	var strVal string
	if err := unmarshal(&strVal); err == nil && strVal == "warn" {
		*s = StrictWarn
		return nil
	}

	return fmt.Errorf("invalid strictness value: must be false, true, or \"warn\"")
}

// WriteNullMode controls how null values are written to frontmatter.
type WriteNullMode string

const (
	WriteNullOmit     WriteNullMode = "omit"
	WriteNullExplicit WriteNullMode = "explicit"
)

// Config represents the contents of an mdbase.yaml file.
type Config struct {
	SpecVersion string   `yaml:"spec_version"`
	Name        string   `yaml:"name,omitempty"`
	Description string   `yaml:"description,omitempty"`
	Settings    Settings `yaml:"settings,omitempty"`
}

// Settings holds all configurable collection settings.
type Settings struct {
	// File discovery.
	Extensions        []string `yaml:"extensions,omitempty"`
	Exclude           []string `yaml:"exclude,omitempty"`
	IncludeSubfolders *bool    `yaml:"include_subfolders,omitempty"`

	// Types.
	TypesFolder      string   `yaml:"types_folder,omitempty"`
	ExplicitTypeKeys []string `yaml:"explicit_type_keys,omitempty"`

	// Validation.
	DefaultValidation *ValidationLevel `yaml:"default_validation,omitempty"`
	DefaultStrict     *Strictness      `yaml:"default_strict,omitempty"`

	// Timezone.
	Timezone string `yaml:"timezone,omitempty"`

	// Link resolution.
	IDField string `yaml:"id_field,omitempty"`

	// Writing.
	WriteNulls     *WriteNullMode `yaml:"write_nulls,omitempty"`
	WriteDefaults  *bool          `yaml:"write_defaults,omitempty"`
	WriteEmptyLists *bool         `yaml:"write_empty_lists,omitempty"`

	// Operations.
	RenameUpdateRefs *bool  `yaml:"rename_update_refs,omitempty"`
	CacheFolder      string `yaml:"cache_folder,omitempty"`
}

// applyDefaults fills in default values for unset settings fields.
func (s *Settings) applyDefaults() {
	if s.IncludeSubfolders == nil {
		s.IncludeSubfolders = boolPtr(true)
	}
	if s.TypesFolder == "" {
		s.TypesFolder = defaultTypesFolder
	}
	if len(s.ExplicitTypeKeys) == 0 {
		s.ExplicitTypeKeys = []string{"type", "types"}
	}
	if s.DefaultValidation == nil {
		v := ValidationWarn
		s.DefaultValidation = &v
	}
	if s.DefaultStrict == nil {
		strict := StrictOff
		s.DefaultStrict = &strict
	}
	if s.IDField == "" {
		s.IDField = defaultIDField
	}
	if s.WriteNulls == nil {
		wn := WriteNullOmit
		s.WriteNulls = &wn
	}
	if s.WriteDefaults == nil {
		s.WriteDefaults = boolPtr(true)
	}
	if s.WriteEmptyLists == nil {
		s.WriteEmptyLists = boolPtr(true)
	}
	if s.RenameUpdateRefs == nil {
		s.RenameUpdateRefs = boolPtr(true)
	}
	if s.CacheFolder == "" {
		s.CacheFolder = defaultCacheFolder
	}
}

func boolPtr(b bool) *bool { return &b }

// parseConfig reads and parses the mdbase.yaml config from the given filesystem.
func parseConfig(fsys fs.FS) (*Config, error) {
	data, err := fs.ReadFile(fsys, configFile)
	if err != nil {
		return nil, &Error{
			Code:    ErrInvalidConfig,
			Message: "failed to read config file",
			Err:     err,
		}
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, &Error{
			Code:    ErrInvalidConfig,
			Message: "failed to parse config file",
			Err:     err,
		}
	}

	if err := validateSpecVersion(cfg.SpecVersion); err != nil {
		return nil, err
	}

	cfg.Settings.applyDefaults()

	return &cfg, nil
}

// validateSpecVersion checks that the spec_version is present and compatible.
func validateSpecVersion(version string) error {
	if version == "" {
		return errorf(ErrInvalidConfig, "spec_version is required")
	}

	parts := strings.Split(version, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return errorf(ErrUnsupportedVersion, "invalid spec_version format: %q", version)
	}

	var major, minor int
	if _, err := fmt.Sscanf(parts[0], "%d", &major); err != nil {
		return errorf(ErrUnsupportedVersion, "invalid spec_version major: %q", version)
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &minor); err != nil {
		return errorf(ErrUnsupportedVersion, "invalid spec_version minor: %q", version)
	}

	if major != supportedMajor {
		return errorf(ErrUnsupportedVersion, "unsupported major version %d (supported: %d)", major, supportedMajor)
	}

	// During 0.x, minor versions may be incompatible.
	if major == 0 && minor != supportedMinor {
		return errorf(ErrUnsupportedVersion, "unsupported spec_version %q (supported: 0.%d.x)", version, supportedMinor)
	}

	return nil
}
