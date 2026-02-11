package frontmatter

import (
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantFields map[string]any
		wantBody   string
		wantErr    bool
	}{
		{
			name:       "no frontmatter",
			input:      "Just body content.\n",
			wantFields: nil,
			wantBody:   "Just body content.\n",
		},
		{
			name:  "basic frontmatter",
			input: "---\ntitle: Hello\ntags:\n  - go\n  - test\n---\nBody here.\n",
			wantFields: map[string]any{
				"title": "Hello",
				"tags":  []any{"go", "test"},
			},
			wantBody: "Body here.\n",
		},
		{
			name:  "empty frontmatter",
			input: "---\n---\nBody only.\n",
			wantFields: map[string]any{},
			wantBody:   "Body only.\n",
		},
		{
			name:  "null value (explicit)",
			input: "---\ntitle: null\n---\n",
			wantFields: map[string]any{
				"title": nil,
			},
			wantBody: "",
		},
		{
			name:  "null value (tilde)",
			input: "---\ntitle: ~\n---\n",
			wantFields: map[string]any{
				"title": nil,
			},
			wantBody: "",
		},
		{
			name:  "empty string value",
			input: "---\ntitle: \"\"\n---\n",
			wantFields: map[string]any{
				"title": "",
			},
			wantBody: "",
		},
		{
			name:    "missing closing delimiter",
			input:   "---\ntitle: Hello\n",
			wantErr: true,
		},
		{
			name:       "not starting with delimiter",
			input:      "Some text\n---\ntitle: Hello\n---\n",
			wantFields: nil,
			wantBody:   "Some text\n---\ntitle: Hello\n---\n",
		},
		{
			name:  "frontmatter with BOM",
			input: "\xef\xbb\xbf---\ntitle: Hello\n---\nBody.\n",
			wantFields: map[string]any{
				"title": "Hello",
			},
			wantBody: "Body.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields, body, _, err := Parse([]byte(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if body != tt.wantBody {
				t.Errorf("body = %q, want %q", body, tt.wantBody)
			}
			if tt.wantFields == nil {
				if fields != nil {
					t.Errorf("fields = %v, want nil", fields)
				}
				return
			}
			for k, want := range tt.wantFields {
				got, ok := fields[k]
				if !ok {
					t.Errorf("missing field %q", k)
					continue
				}
				if !valueEqual(got, want) {
					t.Errorf("field %q = %v (%T), want %v (%T)", k, got, got, want, want)
				}
			}
		})
	}
}

func TestNullVsMissing(t *testing.T) {
	input := "---\npresent: null\nhas_value: hello\n---\n"
	fields, _, _, err := Parse([]byte(input))
	if err != nil {
		t.Fatal(err)
	}

	// "present" should exist with nil value.
	val, exists := fields["present"]
	if !exists {
		t.Error("expected 'present' key to exist")
	}
	if val != nil {
		t.Errorf("expected 'present' to be nil, got %v", val)
	}

	// "missing" should not exist.
	_, exists = fields["missing"]
	if exists {
		t.Error("expected 'missing' key to not exist")
	}

	// "has_value" should exist with value.
	val, exists = fields["has_value"]
	if !exists {
		t.Error("expected 'has_value' key to exist")
	}
	if val != "hello" {
		t.Errorf("expected 'has_value' = %q, got %v", "hello", val)
	}
}

func TestSerialize(t *testing.T) {
	fields := map[string]any{
		"title":  "Hello",
		"status": "open",
	}
	body := "Body content.\n"

	data, err := Serialize(fields, body)
	if err != nil {
		t.Fatal(err)
	}

	// Parse back and verify.
	gotFields, gotBody, _, err := Parse(data)
	if err != nil {
		t.Fatalf("failed to parse serialized output: %v", err)
	}
	if gotBody != body {
		t.Errorf("body = %q, want %q", gotBody, body)
	}
	if gotFields["title"] != "Hello" {
		t.Errorf("title = %v, want %q", gotFields["title"], "Hello")
	}
	if gotFields["status"] != "open" {
		t.Errorf("status = %v, want %q", gotFields["status"], "open")
	}
}

func TestSerializeEmpty(t *testing.T) {
	data, err := Serialize(nil, "Just body.\n")
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "Just body.\n" {
		t.Errorf("got %q, want %q", data, "Just body.\n")
	}
}

func valueEqual(a, b any) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}

	switch va := a.(type) {
	case []any:
		vb, ok := b.([]any)
		if !ok || len(va) != len(vb) {
			return false
		}
		for i := range va {
			if !valueEqual(va[i], vb[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}
