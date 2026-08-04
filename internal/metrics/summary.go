package metrics

import (
	"fmt"
	"time"
)

type ExperimentSummary struct {
	Model string

	Experiments int

	SuccessRate float64

	FirstPassRate float64

	RepairRate float64

	AvgRepairs float64

	AvgRetries float64

	AvgLLM time.Duration

	AvgBlockchain time.Duration

	AvgHierarchy time.Duration

	AvgTotal time.Duration

	FailureStages map[string]int
}

func SummarizeExperiments(
	results []ExperimentResult,
) ExperimentSummary {

	var (
		success             int
		firstPass           int
		totalRepairs        int
		repairedExperiments int
		retries             int

		failureStages map[string]int

		totalLatency      time.Duration
		llmLatency        time.Duration
		blockchainLatency time.Duration
		hierarchyLatency  time.Duration
	)

	failureStages = make(map[string]int)

	for _, r := range results {

		if r.Success {
			success++
		} else {
			failureStages[r.Stage]++
		}

		if r.FirstPassAccepted {
			firstPass++
		}

		totalRepairs += r.Repairs

		if r.Repairs > 0 {
			repairedExperiments++
		}

		retries += r.Retries

		t, _ := time.ParseDuration(r.TotalLatency)
		totalLatency += t

		t, _ = time.ParseDuration(r.LLMLatency)
		llmLatency += t

		t, _ = time.ParseDuration(r.BlockchainLatency)
		blockchainLatency += t

		t, _ = time.ParseDuration(r.HierarchyLatency)
		hierarchyLatency += t
	}

	n := float64(len(results))

	avgRepairs := 0.0

	if repairedExperiments > 0 {

		avgRepairs =
			float64(totalRepairs) /
				float64(repairedExperiments)
	}

	summary := ExperimentSummary{

		Experiments: len(results),

		SuccessRate: float64(success) / n * 100,

		FirstPassRate: float64(firstPass) / n * 100,

		RepairRate: float64(repairedExperiments) / n * 100,

		AvgRepairs: avgRepairs,

		AvgRetries: float64(retries) / n,

		AvgLLM: totalDuration(
			llmLatency,
			n,
		),

		AvgBlockchain: totalDuration(
			blockchainLatency,
			n,
		),

		AvgHierarchy: totalDuration(
			hierarchyLatency,
			n,
		),

		AvgTotal: totalDuration(
			totalLatency,
			n,
		),

		FailureStages: failureStages,
	}

	return summary

}

func PrintSummary(
	summary ExperimentSummary,
) {

	fmt.Println("==============================")
	fmt.Println(" CDMAS-H Experiment Summary")
	fmt.Println("==============================")

	fmt.Println(
		"Experiments:",
		summary.Experiments,
	)

	fmt.Printf(
		"Success Rate: %.2f%%\n",
		summary.SuccessRate,
	)

	fmt.Printf(
		"First Pass Acceptance: %.2f%%\n",
		summary.FirstPassRate,
	)

	fmt.Printf(
		"Proposal Repair Rate: %.2f%%\n",
		summary.RepairRate,
	)

	fmt.Printf(
		"Average Repairs per Repaired Proposal: %.2f\n",
		summary.AvgRepairs,
	)

	fmt.Printf(
		"Average Retries: %.2f\n",
		summary.AvgRetries,
	)

	fmt.Println()

	fmt.Println(
		"Average LLM Latency:",
		summary.AvgLLM,
	)

	fmt.Println(
		"Average Blockchain Latency:",
		summary.AvgBlockchain,
	)

	fmt.Println(
		"Average Hierarchy Latency:",
		summary.AvgHierarchy,
	)

	fmt.Println(
		"Average Total Latency:",
		summary.AvgTotal,
	)

	fmt.Println()

	fmt.Println("==============================")
	fmt.Println(" Failure Distribution")
	fmt.Println("==============================")

	for stage, count := range summary.FailureStages {

		fmt.Println(
			stage,
			":",
			count,
		)
	}

	fmt.Println("==============================")
	fmt.Println()
}
