package main

import (
	"fmt"

	"github.com/hosny/CDHMAS/internal/metrics"
)

func main() {

	err := metrics.AnalyzeExperiments(
		"results/experiments.json",
	)

	if err != nil {

		fmt.Println(
			"Analyzer error:",
			err,
		)

		return
	}
}
