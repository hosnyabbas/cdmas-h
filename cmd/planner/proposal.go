package main

import (
	"encoding/json"
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/metrics"
	"github.com/hosnyabbas/cdmas-h/internal/validator"
)

func GenerateOrganizationProposal(
	client llm.Client,
	plannerMetrics *metrics.PlannerMetrics,
	domainRegistry *config.DomainRegistry,
	agentRegistry *config.AgentRegistry,
) (
	llm.OrganizationProposal,
	int,
	int,
	bool,
	error,
) {

	missionPrompt := llm.BuildMissionPrompt(
		domainRegistry.IDs(),
		agentRegistry.Roles(),
	)

	var proposal llm.OrganizationProposal

	accepted := false
	currentPrompt := missionPrompt

	repairCount := 0
	retryCount := 0
	firstPass := false

	for attempt := 1; attempt <= MaxProposalRetries; attempt++ {

		fmt.Printf(
			"\nLLM Proposal Attempt %d/%d\n",
			attempt,
			MaxProposalRetries,
		)

		answer, err := client.Generate(currentPrompt)
		if err != nil {
			return proposal, 0, 0, false, err
		}

		err = json.Unmarshal(
			[]byte(answer),
			&proposal,
		)

		if err != nil {

			fmt.Println("Invalid JSON returned by LLM")

			continue
		}

		validator.NormalizeRoles(
			&proposal,
			agentRegistry,
		)

		repairs :=
			validator.RepairProposal(
				&proposal,
			)

		if len(repairs) > 0 {

			plannerMetrics.RecordRepair()

			repairCount += len(repairs)

		}

		for _, r := range repairs {

			fmt.Println(
				"Repair:",
				r,
			)

		}

		err = validator.ValidateProposal(
			proposal,
			domainRegistry,
			agentRegistry,
		)

		if err == nil {

			accepted = true

			if attempt == 1 {

				plannerMetrics.RecordFirstPassAcceptance()

				firstPass = true

			}

			break
		}

		validationErr, ok :=
			err.(*validator.ValidationError)

		if !ok {

			return proposal,
				repairCount,
				retryCount,
				firstPass,
				err
		}

		if validationErr.HasClass(
			validator.RetryLLM,
		) {

			fmt.Println(
				"Proposal requires LLM retry",
			)

			plannerMetrics.RecordRetry()

			retryCount++

			var messages []string

			for _, issue := range validationErr.Issues {

				messages = append(
					messages,
					issue.Message,
				)

			}

			currentPrompt =
				llm.BuildRetryPrompt(
					currentPrompt,
					messages,
				)

			continue
		}

		return proposal,
			repairCount,
			retryCount,
			firstPass,
			err
	}

	if !accepted {

		return proposal,
			repairCount,
			retryCount,
			firstPass,
			fmt.Errorf(
				"maximum LLM proposal retries exceeded",
			)
	}

	fmt.Println("✓ Organization proposal validated")

	return proposal,
		repairCount,
		retryCount,
		firstPass,
		nil
}
