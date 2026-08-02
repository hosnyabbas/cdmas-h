package metrics

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

func AnalyzeExperiments(path string) error {

	data, err := os.ReadFile(path)

	if err != nil {
		return err
	}

	var results []ExperimentResult

	err = json.Unmarshal(
		data,
		&results,
	)

	if err != nil {
		return err
	}

	if len(results) == 0 {
		fmt.Println("No experiments found")
		return nil
	}

	models := make(map[string][]ExperimentResult)

	for _, r := range results {

		model := r.LLMModel

		if model == "" {
			model = "unknown"
		}

		models[model] = append(
			models[model],
			r,
		)
	}

	var modelNames []string

	for model := range models {
		modelNames = append(modelNames, model)
	}

	sort.Strings(modelNames)

	for _, model := range modelNames {

		fmt.Println()
		fmt.Println("==============================")
		fmt.Println(" Model:", model)
		fmt.Println("==============================")

		analyzeModelResults(
			models[model],
		)
	}

	return nil
}

func analyzeModelResults(results []ExperimentResult) {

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

	fmt.Println()
	fmt.Println("==============================")
	fmt.Println(" CDHMAS Experiment Summary")
	fmt.Println("==============================")

	fmt.Println(
		"Experiments:",
		len(results),
	)

	fmt.Printf(
		"Success Rate: %.2f%%\n",
		float64(success)/n*100,
	)

	fmt.Printf(
		"First Pass Acceptance: %.2f%%\n",
		float64(firstPass)/n*100,
	)

	fmt.Printf(
		"Proposal Repair Rate: %.2f%%\n",
		float64(repairedExperiments)/n*100,
	)

	fmt.Printf(
		"Average Repairs per Repaired Proposal: %.2f\n",
		float64(totalRepairs)/float64(repairedExperiments),
	)

	fmt.Printf(
		"Average Retries: %.2f\n",
		float64(retries)/n,
	)

	fmt.Println()

	fmt.Println(
		"Average LLM Latency:",
		totalDuration(llmLatency, n),
	)

	fmt.Println(
		"Average Blockchain Latency:",
		totalDuration(blockchainLatency, n),
	)

	fmt.Println(
		"Average Hierarchy Latency:",
		totalDuration(hierarchyLatency, n),
	)

	fmt.Println(
		"Average Total Latency:",
		totalDuration(totalLatency, n),
	)

	fmt.Println()

	fmt.Println("==============================")
	fmt.Println(" Failure Distribution")
	fmt.Println("==============================")

	for stage, count := range failureStages {
		fmt.Println(
			stage,
			":",
			count,
		)
	}

	fmt.Println("==============================")
	fmt.Println()

	
}

func totalDuration(
	d time.Duration,
	n float64,
) time.Duration {

	return time.Duration(
		float64(d) / n,
	)
}
