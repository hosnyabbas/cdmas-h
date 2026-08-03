package main

import (
	"flag"
	"fmt"

	"github.com/hosny/CDHMAS/internal/metrics"
)

func main() {

	file := flag.String(
		"file",
		"experiments/results.json",
		"experiment results JSON file",
	)

	flag.Parse()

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