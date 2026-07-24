package validator

import (
	"strings"
)

type ErrorClass string

const (
	Repairable ErrorClass = "REPAIRABLE"

	RetryLLM ErrorClass = "RETRY_LLM"

	Reject ErrorClass = "REJECT"
)

// ValidationIssue represents one validation problem
// with its own classification.
type ValidationIssue struct {
	Message string

	Class ErrorClass
}

type ValidationError struct {
	Issues []ValidationIssue
}

func (v *ValidationError) Add(msg string) {

	v.Issues = append(
		v.Issues,
		ValidationIssue{
			Message: msg,
			Class:   ClassifyMessage(msg),
		},
	)

}

func (v *ValidationError) HasErrors() bool {

	return len(v.Issues) > 0

}

func (v *ValidationError) Error() string {

	var messages []string

	for _, issue := range v.Issues {

		messages =
			append(
				messages,
				issue.Message,
			)
	}

	return "validation failed:\n - " +
		strings.Join(
			messages,
			"\n - ",
		)

}

func (v *ValidationError) HasClass(
	class ErrorClass,
) bool {

	for _, issue := range v.Issues {

		if issue.Class == class {

			return true
		}
	}

	return false
}
