package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)


func ParseOrganizationProposal(
	response string,
) (*OrganizationProposal, error) {


	response = strings.TrimSpace(response)


	// Remove markdown fences if the LLM adds them.
	response = strings.TrimPrefix(
		response,
		"```json",
	)

	response = strings.TrimPrefix(
		response,
		"```",
	)

	response = strings.TrimSuffix(
		response,
		"```",
	)


	response = strings.TrimSpace(response)


	var proposal OrganizationProposal


	err := json.Unmarshal(
		[]byte(response),
		&proposal,
	)


	if err != nil {

		return nil, fmt.Errorf(
			"invalid organization proposal JSON: %w",
			err,
		)
	}


	return &proposal, nil
}