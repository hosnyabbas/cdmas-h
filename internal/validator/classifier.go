package validator

import "strings"

func ClassifyMessage(
	message string,
) ErrorClass {

	msg := strings.ToLower(message)

	switch {

	case strings.Contains(
		msg,
		"unknown role",
	):
		return RetryLLM

	case strings.Contains(
		msg,
		"unknown required domain",
	):
		return RetryLLM

	case strings.Contains(
		msg,
		"invalid priority",
	):
		return RetryLLM

	case strings.Contains(
		msg,
		"missing from required_domains",
	):
		return Repairable

	case strings.Contains(
		msg,
		"coordinator domain",
	):
		return Repairable

	default:
		return Reject
	}
}
