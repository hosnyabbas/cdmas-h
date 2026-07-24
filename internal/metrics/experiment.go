package metrics

import (
	"encoding/json"
	"os"
	"time"
)

type ExperimentResult struct {
	Timestamp string `json:"timestamp"`

	Mission string `json:"mission"`

	Success bool `json:"success"`

	FirstPassAccepted bool `json:"first_pass_accepted"`

	Repairs int `json:"repairs"`

	Retries int `json:"retries"`

	PlanningTime string `json:"planning_time"`
}

func SaveExperimentResult(
	path string,
	result ExperimentResult,
) error {

	var results []ExperimentResult

	data, err := os.ReadFile(path)

	if err == nil {

		json.Unmarshal(
			data,
			&results,
		)

	}

	results = append(
		results,
		result,
	)

	output, err :=
		json.MarshalIndent(
			results,
			"",
			"  ",
		)

	if err != nil {
		return err
	}

	return os.WriteFile(
		path,
		output,
		0644,
	)

}

func NewExperimentResult(
	mission string,
	success bool,
	firstPass bool,
	repairs int,
	retries int,
	duration time.Duration,
) ExperimentResult {

	return ExperimentResult{

		Timestamp: time.Now().
			Format(time.RFC3339),

		Mission: mission,

		Success: success,

		FirstPassAccepted: firstPass,

		Repairs: repairs,

		Retries: retries,

		PlanningTime: duration.String(),
	}
}
