package mdbase

import (
	"testing"
	"testing/fstest"
)

func TestParseConfig(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		check   func(t *testing.T, cfg *Config)
		wantErr ErrorCode
	}{
		{
			name: "minimal valid config",
			yaml: "spec_version: \"0.2.0\"\n",
			check: func(t *testing.T, cfg *Config) {
				if cfg.SpecVersion != "0.2.0" {
					t.Errorf("SpecVersion = %q, want %q", cfg.SpecVersion, "0.2.0")
				}
			},
		},
		{
			name: "full config",
			yaml: `spec_version: "0.2.0"
name: "My Collection"
description: "Test collection"
settings:
  extensions: ["mdx"]
  exclude: ["drafts/**"]
  include_subfolders: false
  types_folder: "schemas"
  explicit_type_keys: ["kind"]
  default_validation: "error"
  default_strict: "warn"
  timezone: "Europe/Amsterdam"
  id_field: "slug"
  write_nulls: "explicit"
  write_defaults: false
  write_empty_lists: false
  rename_update_refs: false
  cache_folder: ".cache"
`,
			check: func(t *testing.T, cfg *Config) {
				s := cfg.Settings
				if cfg.Name != "My Collection" {
					t.Errorf("Name = %q, want %q", cfg.Name, "My Collection")
				}
				if len(s.Extensions) != 1 || s.Extensions[0] != "mdx" {
					t.Errorf("Extensions = %v, want [mdx]", s.Extensions)
				}
				if *s.IncludeSubfolders != false {
					t.Error("IncludeSubfolders should be false")
				}
				if s.TypesFolder != "schemas" {
					t.Errorf("TypesFolder = %q, want %q", s.TypesFolder, "schemas")
				}
				if *s.DefaultValidation != ValidationError {
					t.Errorf("DefaultValidation = %v, want %v", *s.DefaultValidation, ValidationError)
				}
				if *s.DefaultStrict != StrictWarn {
					t.Errorf("DefaultStrict = %v, want %v", *s.DefaultStrict, StrictWarn)
				}
				if s.IDField != "slug" {
					t.Errorf("IDField = %q, want %q", s.IDField, "slug")
				}
				if *s.WriteNulls != WriteNullExplicit {
					t.Errorf("WriteNulls = %v, want %v", *s.WriteNulls, WriteNullExplicit)
				}
				if *s.WriteDefaults != false {
					t.Error("WriteDefaults should be false")
				}
				if *s.RenameUpdateRefs != false {
					t.Error("RenameUpdateRefs should be false")
				}
				if s.CacheFolder != ".cache" {
					t.Errorf("CacheFolder = %q, want %q", s.CacheFolder, ".cache")
				}
			},
		},
		{
			name: "defaults applied",
			yaml: "spec_version: \"0.2.0\"\n",
			check: func(t *testing.T, cfg *Config) {
				s := cfg.Settings
				if *s.IncludeSubfolders != true {
					t.Error("IncludeSubfolders default should be true")
				}
				if s.TypesFolder != "_types" {
					t.Errorf("TypesFolder default = %q, want %q", s.TypesFolder, "_types")
				}
				if len(s.ExplicitTypeKeys) != 2 || s.ExplicitTypeKeys[0] != "type" {
					t.Errorf("ExplicitTypeKeys default = %v", s.ExplicitTypeKeys)
				}
				if *s.DefaultValidation != ValidationWarn {
					t.Errorf("DefaultValidation default = %v, want %v", *s.DefaultValidation, ValidationWarn)
				}
				if *s.DefaultStrict != StrictOff {
					t.Errorf("DefaultStrict default = %v, want %v", *s.DefaultStrict, StrictOff)
				}
				if s.IDField != "id" {
					t.Errorf("IDField default = %q, want %q", s.IDField, "id")
				}
				if *s.WriteNulls != WriteNullOmit {
					t.Errorf("WriteNulls default = %v, want %v", *s.WriteNulls, WriteNullOmit)
				}
				if *s.WriteDefaults != true {
					t.Error("WriteDefaults default should be true")
				}
				if *s.WriteEmptyLists != true {
					t.Error("WriteEmptyLists default should be true")
				}
				if *s.RenameUpdateRefs != true {
					t.Error("RenameUpdateRefs default should be true")
				}
				if s.CacheFolder != ".mdbase" {
					t.Errorf("CacheFolder default = %q, want %q", s.CacheFolder, ".mdbase")
				}
			},
		},
		{
			name:    "missing spec_version",
			yaml:    "name: test\n",
			wantErr: ErrInvalidConfig,
		},
		{
			name:    "unsupported major version",
			yaml:    "spec_version: \"1.0.0\"\n",
			wantErr: ErrUnsupportedVersion,
		},
		{
			name:    "unsupported minor version in 0.x",
			yaml:    "spec_version: \"0.3.0\"\n",
			wantErr: ErrUnsupportedVersion,
		},
		{
			name: "patch version accepted",
			yaml: "spec_version: \"0.2.1\"\n",
			check: func(t *testing.T, cfg *Config) {
				if cfg.SpecVersion != "0.2.1" {
					t.Errorf("SpecVersion = %q, want %q", cfg.SpecVersion, "0.2.1")
				}
			},
		},
		{
			name: "strict as true",
			yaml: `spec_version: "0.2.0"
settings:
  default_strict: true
`,
			check: func(t *testing.T, cfg *Config) {
				if *cfg.Settings.DefaultStrict != StrictOn {
					t.Errorf("DefaultStrict = %v, want %v", *cfg.Settings.DefaultStrict, StrictOn)
				}
			},
		},
		{
			name: "strict as false",
			yaml: `spec_version: "0.2.0"
settings:
  default_strict: false
`,
			check: func(t *testing.T, cfg *Config) {
				if *cfg.Settings.DefaultStrict != StrictOff {
					t.Errorf("DefaultStrict = %v, want %v", *cfg.Settings.DefaultStrict, StrictOff)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{
				configFile: &fstest.MapFile{Data: []byte(tt.yaml)},
			}

			cfg, err := parseConfig(fsys)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				mdErr, ok := err.(*Error)
				if !ok {
					t.Fatalf("expected *Error, got %T: %v", err, err)
				}
				if mdErr.Code != tt.wantErr {
					t.Errorf("error code = %v, want %v", mdErr.Code, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestParseConfigMissing(t *testing.T) {
	fsys := fstest.MapFS{}
	_, err := parseConfig(fsys)
	if err == nil {
		t.Fatal("expected error for missing config file")
	}
	mdErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if mdErr.Code != ErrInvalidConfig {
		t.Errorf("error code = %v, want %v", mdErr.Code, ErrInvalidConfig)
	}
}
