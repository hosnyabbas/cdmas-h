package llm

import (
	"strings"
)

func BuildRetryPrompt(
	originalPrompt string,
	errors []string,
) string {

	var feedback strings.Builder

	feedback.WriteString(
		"\n\nPrevious proposal was rejected.\n",
	)

	feedback.WriteString(
		"The following problems must be corrected:\n",
	)

	for _, issue := range errors {

		feedback.WriteString(
			"- ",
		)

		feedback.WriteString(
			issue,
		)

		feedback.WriteString(
			"\n",
		)
	}

	feedback.WriteString(
		`
Generate a new valid organization proposal.

Requirements:
- Use only available domains.
- Use only available roles.
- Respect organizational policies.
- Return ONLY valid JSON.
`,
	)

	return originalPrompt + feedback.String()
}
