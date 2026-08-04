package metrics

import (
	"encoding/json"
	"fmt"
	"os"
)

func AnalyzeComparison(
	llmOnlyPath string,
	trePath string,
) error {

	llmResults, err := LoadForExport(
		llmOnlyPath,
	)

	if err != nil {
		return err
	}

	treResults, err := LoadForExport(
		trePath,
	)

	if err != nil {
		return err
	}

	llmSummary :=
		SummarizeExperiments(
			llmResults,
		)

	treSummary :=
		SummarizeExperiments(
			treResults,
		)

	PrintComparison(
		llmSummary,
		treSummary,
	)

	return nil
}

func LoadForExport(
	path string,
) ([]ExperimentResult, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var results []ExperimentResult

	err = json.Unmarshal(
		data,
		&results,
	)

	if err != nil {
		return nil, err
	}

	return results, nil
}

func PrintComparison(
	llm ExperimentSummary,
	tre ExperimentSummary,
) {

	fmt.Println()
	fmt.Println("==================================================")
	fmt.Println(" CDMAS-H ABLATION STUDY")
	fmt.Println("==================================================")

	fmt.Println()

	fmt.Printf(
		"%-30s %-12s %-12s\n",
		"Metric",
		"LLM-only",
		"LLM+TRE",
	)

	fmt.Println("--------------------------------------------------")

	fmt.Printf(
		"%-30s %-12d %-12d\n",
		"Experiments",
		llm.Experiments,
		tre.Experiments,
	)

	fmt.Printf(
		"%-30s %8.2f%% %8.2f%%\n",
		"Success Rate",
		llm.SuccessRate,
		tre.SuccessRate,
	)

	fmt.Printf(
		"%-30s %8.2f%% %8.2f%%\n",
		"First Pass Acceptance",
		llm.FirstPassRate,
		tre.FirstPassRate,
	)

	fmt.Printf(
		"%-30s %8.2f%% %8.2f%%\n",
		"Repair Rate",
		llm.RepairRate,
		tre.RepairRate,
	)

	fmt.Printf(
		"%-30s %-12.2f %-12.2f\n",
		"Average Repairs",
		llm.AvgRepairs,
		tre.AvgRepairs,
	)

	fmt.Printf(
		"%-30s %-12.2f %-12.2f\n",
		"Average Retries",
		llm.AvgRetries,
		tre.AvgRetries,
	)

	fmt.Println()

	fmt.Println("Latency")
	fmt.Println("--------------------------------------------------")

	fmt.Printf(
		"%-30s %-12s %-12s\n",
		"LLM",
		llm.AvgLLM,
		tre.AvgLLM,
	)

	fmt.Printf(
		"%-30s %-12s %-12s\n",
		"Blockchain",
		llm.AvgBlockchain,
		tre.AvgBlockchain,
	)

	fmt.Printf(
		"%-30s %-12s %-12s\n",
		"Hierarchy",
		llm.AvgHierarchy,
		tre.AvgHierarchy,
	)

	fmt.Printf(
		"%-30s %-12s %-12s\n",
		"Total",
		llm.AvgTotal,
		tre.AvgTotal,
	)

	fmt.Println()

	fmt.Println("Failure Distribution")
	fmt.Println("--------------------------------------------------")

	fmt.Println("LLM-only:")

	for stage, count := range llm.FailureStages {

		fmt.Println(
			" ",
			stage,
			":",
			count,
		)
	}

	fmt.Println()

	fmt.Println("LLM+TRE:")

	for stage, count := range tre.FailureStages {

		fmt.Println(
			" ",
			stage,
			":",
			count,
		)
	}

	fmt.Println()

	fmt.Println("Improvement")
	fmt.Println("--------------------------------------------------")

	fmt.Printf(
		"Success Rate Change: %.2f percentage points\n",
		tre.SuccessRate-llm.SuccessRate,
	)

	fmt.Println()

	fmt.Println("Failure Reduction:")

	for stage, llmCount := range llm.FailureStages {

		treCount := tre.FailureStages[stage]

		fmt.Printf(
			" %s: %d -> %d\n",
			stage,
			llmCount,
			treCount,
		)
	}

	fmt.Println()

	fmt.Printf(
		"Repair Capability: %.2f%% -> %.2f%%\n",
		llm.RepairRate,
		tre.RepairRate,
	)

	latencyIncrease :=
		tre.AvgTotal -
			llm.AvgTotal

	fmt.Printf(
		"Latency Overhead: %s\n",
		latencyIncrease,
	)

	fmt.Println("==================================================")
}
