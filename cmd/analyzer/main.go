package main

import (
	"flag"
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/metrics"
)

func main() {

	compare := flag.Bool(
		"compare",
		false,
		"compare LLM-only and LLM+TRE experiments",
	)

	llmFile := flag.String(
		"llm-only",
		"",
		"LLM-only experiment results",
	)

	treFile := flag.String(
		"tre",
		"",
		"LLM+TRE experiment results",
	)

	file := flag.String(
		"file",
		"experiments/results.json",
		"experiment results JSON file",
	)

	exportFile := flag.String(
		"export",
		"",
		"export comparison CSV file",
	)

	flag.Parse()

	if *compare {

		if *llmFile == "" || *treFile == "" {

			fmt.Println(
				"comparison requires --llm-only and --tre files",
			)

			return
		}

		err := metrics.AnalyzeComparison(
			*llmFile,
			*treFile,
		)

		if err != nil {

			fmt.Println(
				"Analyzer error:",
				err,
			)

			return
		}

		if *exportFile != "" {

			llmResults, err :=
				metrics.LoadForExport(
					*llmFile,
				)

			if err != nil {
				fmt.Println(err)
				return
			}

			treResults, err :=
				metrics.LoadForExport(
					*treFile,
				)

			if err != nil {
				fmt.Println(err)
				return
			}

			err = metrics.ExportComparisonCSV(
				*exportFile,
				metrics.SummarizeExperiments(llmResults),
				metrics.SummarizeExperiments(treResults),
			)

			if err != nil {
				fmt.Println(err)
				return
			}

			fmt.Println(
				"CSV exported:",
				*exportFile,
			)
		}

		return
	}

	err := metrics.AnalyzeExperiments(
		*file,
	)

	if err != nil {

		fmt.Println(
			"Analyzer error:",
			err,
		)

		return
	}
}
