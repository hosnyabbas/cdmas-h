package reorganization

import (
    "strings"

    "github.com/hosnyabbas/cdmas-h/internal/validator"
)

func FeedbackFromError(err error) validator.ValidationFeedback {

    if err == nil {
        return validator.SuccessFeedback()
    }

    msg := err.Error()

    switch {

    case strings.Contains(msg, "invalid character"),
        strings.Contains(msg, "unexpected end of JSON"):

        return validator.ValidationFeedback{
            Success: false,
            Code:    validator.ErrorJSONSyntax,
            Message: "The generated JSON is syntactically invalid.",
            Hints: []string{
                "Return exactly one JSON object.",
                "Check quotation marks.",
                "Check commas and braces.",
                "Do not include Markdown or explanatory text.",
            },
            Cause: err,
        }

    case strings.Contains(msg, "unknown coordinator"):

        return validator.ValidationFeedback{
            Success: false,
            Code:    validator.ErrorUnknownCoordinator,
            Message: "The coordinator domain is invalid.",
            Hints: []string{
                "Choose the coordinator from the available domains.",
                "The coordinator should usually also be activated.",
            },
            Cause: err,
        }

    case strings.Contains(msg, "unknown activation domain"):

        return validator.ValidationFeedback{
            Success: false,
            Code:    validator.ErrorUnknownDomain,
            Message: "One or more activated domains are unknown.",
            Hints: []string{
                "Activate only domains from the available domain list.",
            },
            Cause: err,
        }

    case strings.Contains(msg, "belongs to domain"):

        return validator.ValidationFeedback{
            Success: false,
            Code:    validator.ErrorRoleDomainMismatch,
            Message: "A role is assigned to the wrong domain.",
            Hints: []string{
                "Assign every role to its correct domain.",
                "Verify the role-domain mapping.",
            },
            Cause: err,
        }

    case strings.Contains(msg, "has no required operational roles"):

        return validator.ValidationFeedback{
            Success: false,
            Code:    validator.ErrorActivationPolicy,
            Message: "An activated domain has no operational role.",
            Hints: []string{
                "Every activated domain must contribute at least one operational role.",
                "Remove unused activated domains.",
            },
            Cause: err,
        }

    default:

        return validator.ValidationFeedback{
            Success: false,
            Code:    validator.ErrorInternal,
            Message: msg,
            Cause:   err,
        }
    }
}