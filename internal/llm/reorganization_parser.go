package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseReorganizationIntent(
	response string,
) (*ReorganizationIntent, error) {

	response = strings.TrimSpace(response)

	response = strings.TrimPrefix(response, "```json")
	response = strings.TrimPrefix(response, "```")
	response = strings.TrimSuffix(response, "```")
	response = strings.TrimSpace(response)

	// Keep only the JSON object if extra text exists.
	start := strings.Index(response, "{")
	end := strings.LastIndex(response, "}")

	if start >= 0 && end > start {
		response = response[start : end+1]
	}

	var intent ReorganizationIntent

	if err := json.Unmarshal([]byte(response), &intent); err != nil {
		return nil, fmt.Errorf(
			"invalid reorganization intent JSON: %w",
			err,
		)
	}

	return &intent, nil
}