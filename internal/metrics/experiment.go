package metrics

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const DefaultExperimentCampaign = "baseline-qwen2.5-3b"

type ExperimentResult struct {
	ExperimentID string `json:"experiment_id"`

	Campaign string `json:"campaign"`

	ScenarioID string `json:"scenario_id"`

	ScenarioName string `json:"scenario_name"`

	Timestamp string `json:"timestamp"`

	Mission string `json:"mission"`

	LLMModel string `json:"llm_model"`

	Success bool `json:"success"`

	FailureReason string `json:"failure_reason,omitempty"`

	Stage string `json:"stage,omitempty"`

	FirstPassAccepted bool `json:"first_pass_accepted"`

	Repairs int `json:"repairs"`

	Retries int `json:"retries"`

	PlanningTime string `json:"planning_time"`

	LLMLatency string `json:"llm_latency"`

	BlockchainLatency string `json:"blockchain_latency"`

	HierarchyLatency string `json:"hierarchy_latency"`

	TotalLatency string `json:"total_latency"`

	TransactionID string `json:"transaction_id"`

	BlockNumber uint64 `json:"block_number"`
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

	err = os.WriteFile(
		path,
		output,
		0644,
	)

	if err != nil {
		fmt.Println("WRITE ERROR:", err)
	} else {
		fmt.Println("Experiment result saved:", path)
	}

	return err

}

func NewExperimentResult(
	mission string,
	llmModel string,
	campaign string,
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

		LLMModel: llmModel,

		Campaign: campaign,

		Success: success,

		FirstPassAccepted: firstPass,

		Repairs: repairs,

		Retries: retries,

		PlanningTime: duration.String(),
	}
}

func NewTREExperimentResult(
	experimentID string,
	scenarioID string,
	scenarioName string,
	mission string,
	llmModel string,
	campaign string,
	success bool,
	firstPass bool,
	repairs int,
	retries int,
	total time.Duration,
	llm time.Duration,
	blockchain time.Duration,
	hierarchy time.Duration,
	transactionID string,
	blockNumber uint64,
) ExperimentResult {

	return ExperimentResult{

		Timestamp: time.Now().
			Format(time.RFC3339),

		ExperimentID: experimentID,

		ScenarioID: scenarioID,

		ScenarioName: scenarioName,

		Mission: mission,

		LLMModel: llmModel,

		Campaign: campaign,

		Success: success,

		FirstPassAccepted: firstPass,

		Repairs: repairs,

		Retries: retries,

		PlanningTime: total.String(),

		LLMLatency: llm.String(),

		BlockchainLatency: blockchain.String(),

		HierarchyLatency: hierarchy.String(),

		TotalLatency: total.String(),

		TransactionID: transactionID,

		BlockNumber: blockNumber,
	}
}
