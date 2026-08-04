package metrics

import (
	"encoding/csv"
	"os"
	"strconv"
)

func ExportComparisonCSV(
	path string,
	llm ExperimentSummary,
	tre ExperimentSummary,
) error {

	file, err := os.Create(path)

	if err != nil {
		return err
	}

	defer file.Close()

	writer := csv.NewWriter(file)

	defer writer.Flush()

	writer.Write([]string{
		"Metric",
		"LLM-only",
		"LLM+TRE",
	})

	writer.Write([]string{
		"Success Rate",
		strconv.FormatFloat(
			llm.SuccessRate,
			'f',
			2,
			64,
		),
		strconv.FormatFloat(
			tre.SuccessRate,
			'f',
			2,
			64,
		),
	})

	writer.Write([]string{
		"Repair Rate",
		strconv.FormatFloat(
			llm.RepairRate,
			'f',
			2,
			64,
		),
		strconv.FormatFloat(
			tre.RepairRate,
			'f',
			2,
			64,
		),
	})

	writer.Write([]string{
		"First Pass Acceptance",
		strconv.FormatFloat(
			llm.FirstPassRate,
			'f',
			2,
			64,
		),
		strconv.FormatFloat(
			tre.FirstPassRate,
			'f',
			2,
			64,
		),
	})

	writer.Write([]string{
		"Average Repairs",
		strconv.FormatFloat(
			llm.AvgRepairs,
			'f',
			2,
			64,
		),
		strconv.FormatFloat(
			tre.AvgRepairs,
			'f',
			2,
			64,
		),
	})

	writer.Write([]string{
		"LLM Latency",
		llm.AvgLLM.String(),
		tre.AvgLLM.String(),
	})

	writer.Write([]string{
		"Blockchain Latency",
		llm.AvgBlockchain.String(),
		tre.AvgBlockchain.String(),
	})

	writer.Write([]string{
		"Hierarchy Latency",
		llm.AvgHierarchy.String(),
		tre.AvgHierarchy.String(),
	})

	writer.Write([]string{
		"IntentValidation Failures",
		strconv.Itoa(
			llm.FailureStages["IntentValidation"],
		),
		strconv.Itoa(
			tre.FailureStages["IntentValidation"],
		),
	})

	writer.Write([]string{
		"ActivationPolicy Failures",
		strconv.Itoa(
			llm.FailureStages["ActivationPolicy"],
		),
		strconv.Itoa(
			tre.FailureStages["ActivationPolicy"],
		),
	})

	writer.Write([]string{
		"Average Retries",
		strconv.FormatFloat(
			llm.AvgRetries,
			'f',
			2,
			64,
		),
		strconv.FormatFloat(
			tre.AvgRetries,
			'f',
			2,
			64,
		),
	})

	writer.Write([]string{
		"Total Latency",
		llm.AvgTotal.String(),
		tre.AvgTotal.String(),
	})

	return nil
}
