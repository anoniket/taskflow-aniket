package httpx

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var ErrInvalidJSON = errors.New("invalid JSON body")

// BindJSON decodes the request body into dst. Returns ErrInvalidJSON if the
// body is missing, malformed, or contains unknown fields.
func BindJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return ErrInvalidJSON
	}
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return ErrInvalidJSON
	}
	return nil
}

// ParseUUID parses a UUID string. Returns the parsed UUID and an empty error
// message on success, or uuid.Nil and a validation error message on failure.
// The error message is suitable for a fields map in a 400 response.
func ParseUUID(s string) (uuid.UUID, string) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, "must be a valid UUID"
	}
	return id, ""
}

// NormalizeEmail lowercases and trims whitespace from an email address.
// Called before insert and before lookup so "User@X.com" and "user@x.com"
// are treated as the same account.
func NormalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Validation helpers return an empty string on success, or a human-readable
// error message on failure. They're designed to populate a fields map cleanly.

func ValidateRequired(value string) string {
	if strings.TrimSpace(value) == "" {
		return "is required"
	}
	return ""
}

func ValidateEmail(email string) string {
	if email == "" {
		return "is required"
	}
	if !emailRegex.MatchString(email) {
		return "must be a valid email"
	}
	return ""
}

func ValidateMinLength(value string, min int) string {
	if len(value) < min {
		return "is too short"
	}
	return ""
}

func ValidateMaxLength(value string, max int) string {
	if len(value) > max {
		return "is too long"
	}
	return ""
}

// ValidateEnum returns an error if value is not in the allowed set.
func ValidateEnum(value string, allowed ...string) string {
	for _, a := range allowed {
		if value == a {
			return ""
		}
	}
	return "must be one of " + strings.Join(allowed, ", ")
}
