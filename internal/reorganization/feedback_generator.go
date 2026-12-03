package reorganization

import (
	"strings"

	"github.com/hosnyabbas/cdmas-h/internal/validator"
)

type FeedbackGenerator interface {
	RetryPrompt(
		originalPrompt string,
		feedback validator.ValidationFeedback,
	) string
}

type SemanticFeedbackGenerator struct{}

func (g *SemanticFeedbackGenerator) RetryPrompt(
	originalPrompt string,
	feedback validator.ValidationFeedback,
) string {

	if feedback.Success {
		return originalPrompt
	}

	var b strings.Builder

	b.WriteString(originalPrompt)
	b.WriteString("\n\n")
	b.WriteString("The previous response could not be accepted.\n\n")

	if feedback.Message != "" {
		b.WriteString("Reason:\n")
		b.WriteString(feedback.Message)
		b.WriteString("\n\n")
	}

	if len(feedback.Hints) > 0 {
		b.WriteString("Corrections:\n")
		for _, h := range feedback.Hints {
			b.WriteString("- ")
			b.WriteString(h)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString("Generate a corrected response.\n")
	b.WriteString("Return ONLY the JSON object.\n")

	return b.String()
}