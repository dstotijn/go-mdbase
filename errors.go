package mdbase

import "fmt"

// ErrorCode represents a category of error from the mdbase specification.
type ErrorCode string

const (
	ErrMissingRequired      ErrorCode = "missing_required"
	ErrTypeMismatch         ErrorCode = "type_mismatch"
	ErrConstraintViolation  ErrorCode = "constraint_violation"
	ErrDuplicateValue       ErrorCode = "duplicate_value"
	ErrTypeConflict         ErrorCode = "type_conflict"
	ErrUnknownType          ErrorCode = "unknown_type"
	ErrInvalidTypeDefn      ErrorCode = "invalid_type_definition"
	ErrDuplicateID          ErrorCode = "duplicate_id"
	ErrInvalidPath          ErrorCode = "invalid_path"
	ErrCircularComputed     ErrorCode = "circular_computed"
	ErrCircularInheritance  ErrorCode = "circular_inheritance"
	ErrInvalidConfig        ErrorCode = "invalid_config"
	ErrUnsupportedVersion   ErrorCode = "unsupported_version"
	ErrInvalidFrontmatter   ErrorCode = "invalid_frontmatter"
	ErrUnknownField         ErrorCode = "unknown_field"
	ErrFileNotFound         ErrorCode = "file_not_found"
	ErrInvalidExpression    ErrorCode = "invalid_expression"
	ErrLinkResolutionFailed ErrorCode = "link_resolution_failed"
)

// Error represents an operational error in the mdbase library.
type Error struct {
	Code    ErrorCode
	Message string
	// Path is the file path relative to the collection root, if applicable.
	Path string
	// Field is the field name, if applicable.
	Field string
	// Err is the underlying error, if any.
	Err error
}

func (e *Error) Error() string {
	s := string(e.Code)
	if e.Path != "" {
		s += " [" + e.Path + "]"
	}
	if e.Field != "" {
		s += " field " + e.Field
	}
	if e.Message != "" {
		s += ": " + e.Message
	}
	if e.Err != nil {
		s += ": " + e.Err.Error()
	}
	return s
}

func (e *Error) Unwrap() error {
	return e.Err
}

func errorf(code ErrorCode, format string, args ...any) *Error {
	return &Error{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
	}
}

// ValidationLevel controls how validation issues are reported.
type ValidationLevel string

const (
	ValidationOff   ValidationLevel = "off"
	ValidationWarn  ValidationLevel = "warn"
	ValidationError ValidationLevel = "error"
)

// ValidationIssue represents a single validation problem found in a record.
type ValidationIssue struct {
	Code    ErrorCode
	Message string
	Path    string
	Field   string
}

// ValidationResult collects all validation issues for a record or operation.
type ValidationResult struct {
	Issues []ValidationIssue
}

// Valid returns true if there are no issues.
func (r *ValidationResult) Valid() bool {
	return len(r.Issues) == 0
}

// AddIssue appends a validation issue.
func (r *ValidationResult) AddIssue(code ErrorCode, path, field, message string) {
	r.Issues = append(r.Issues, ValidationIssue{
		Code:    code,
		Message: message,
		Path:    path,
		Field:   field,
	})
}
