package validator

import (
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
)

// ProposalProcessingResult represents the result
// of the Trusted Organization Intelligence pipeline.
type ProposalProcessingResult struct {

	// Final proposal after normalization and repair
	Proposal llm.OrganizationProposal

	// List of deterministic repairs applied
	Repairs []string
}

// ProcessProposal executes the Milestone 5 pipeline:
//
// LLM Proposal
//
//	|
//	v
//
// Normalize
//
//	|
//	v
//
// # Repair
//
// Validation is intentionally NOT performed here.
// Validation remains a separate step.
func ProcessProposal(
	proposal llm.OrganizationProposal,
	agentRegistry *config.AgentRegistry,
) ProposalProcessingResult {

	// -------------------------------
	// Step 1: Normalize
	// -------------------------------

	NormalizeRoles(
		&proposal,
		agentRegistry,
	)

	// -------------------------------
	// Step 2: Repair
	// -------------------------------

	repairs :=
		RepairProposal(
			&proposal,
		)

	return ProposalProcessingResult{

		Proposal: proposal,

		Repairs: repairs,
	}
}
