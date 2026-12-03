package main

import (
	"fmt"
	"github.com/hosnyabbas/cdmas-h/internal/simulation"
)

func main() {

	config, err := simulation.LoadScenarios(
		"configs/scenarios.yaml",
	)

	if err != nil {

		fmt.Println(
			"Scenario loading failed:",
			err,
		)

		return
	}

	fmt.Println(
		"Loaded scenarios:",
		len(config.Scenarios),
	)

	generator := simulation.NewGenerator(config)

for i := 0; i < 5; i++ {

	scenario := generator.RandomScenario()

	fmt.Println(
		"Generated:",
		scenario.ID,
		scenario.Name,
	)
}
}
