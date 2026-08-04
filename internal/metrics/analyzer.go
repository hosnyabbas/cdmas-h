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

func analyzeModelResults(
        results []ExperimentResult,
) {

        summary :=
                SummarizeExperiments(
                        results,
                )

        PrintSummary(
                summary,
        )
}

func totalDuration(
	d time.Duration,
	n float64,
) time.Duration {

	return time.Duration(
		float64(d) / n,
	)
}
