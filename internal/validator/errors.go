package validator

import (
	"strings"
)

type ValidationError struct {
	Errors []string
}

func (v *ValidationError) Add(msg string) {
	v.Errors = append(v.Errors, msg)
}

func (v *ValidationError) HasErrors() bool {
	return len(v.Errors) > 0
}

func (v *ValidationError) Error() string {
	return "validation failed:\n - " + strings.Join(v.Errors, "\n - ")
}
