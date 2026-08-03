package validator

// ErrorCode identifies the category of a validation failure.
type ErrorCode string

const (
	ErrorNone ErrorCode = "NONE"

	ErrorJSONSyntax ErrorCode = "JSON_SYNTAX"
	ErrorJSONSchema ErrorCode = "JSON_SCHEMA"

	ErrorMissingCoordinator ErrorCode = "MISSING_COORDINATOR"
	ErrorUnknownCoordinator ErrorCode = "UNKNOWN_COORDINATOR"

	ErrorUnknownDomain ErrorCode = "UNKNOWN_DOMAIN"
	ErrorUnknownRole   ErrorCode = "UNKNOWN_ROLE"

	ErrorRoleDomainMismatch      ErrorCode = "ROLE_DOMAIN_MISMATCH"
	ErrorMissingOperationalRole  ErrorCode = "MISSING_OPERATIONAL_ROLE"

	ErrorActivationPolicy   ErrorCode = "ACTIVATION_POLICY"
	ErrorOrganizationPolicy ErrorCode = "ORGANIZATION_POLICY"

	ErrorInternal ErrorCode = "INTERNAL"
)

// ValidationFeedback is the semantic output produced by validators.
// It is consumed by the Semantic Feedback Generator (SFG).
type ValidationFeedback struct {

	Success bool

	Code ErrorCode

	Message string

	Hints []string

	MissingField string

	InvalidRole string
	InvalidDomain string

	ActivatedDomains []string

	AllowedDomains []string

	AllowedCoordinators []string

	Cause error
}

func SuccessFeedback() ValidationFeedback {

	return ValidationFeedback{

		Success: true,

		Code: ErrorNone,
	}
}