package metrics

import (
	"encoding/json"
	"fmt"
	"os"
)

func NextExperimentID(path string) string {

	data, err := os.ReadFile(path)

	if err != nil {
		return "EXP-001"
	}

	var results []ExperimentResult

	err = json.Unmarshal(data, &results)

	if err != nil {
		return "EXP-001"
	}

	return fmt.Sprintf(
		"EXP-%03d",
		len(results)+1,
	)
}
