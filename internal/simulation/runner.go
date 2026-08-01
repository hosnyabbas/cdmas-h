package simulation

import (
	"fmt"

	"github.com/hosny/CDHMAS/internal/events"
)

type Runner struct {
	Bus *events.Bus

	Generator *Generator
}

func NewRunner(
	bus *events.Bus,
	generator *Generator,
) *Runner {

	return &Runner{

		Bus: bus,

		Generator: generator,
	}
}

func (r *Runner) RunOnce(
	missionID string,
) *Scenario {

	scenario := r.Generator.RandomScenario()

	if scenario == nil {

		return nil
	}

	r.publishScenario(
		missionID,
		scenario,
	)

	return scenario
}

func (r *Runner) RunExperiment(
	experiment *ExperimentConfig,
	scenarios *ScenarioConfig,
) {

	counter := 1

	for i := 0; i < experiment.Repetitions; i++ {

		for _, scenarioID := range experiment.Scenarios {

			scenario, err := scenarios.Get(
				scenarioID,
			)

			if err != nil || scenario == nil {

				fmt.Println(
					"Scenario not found:",
					scenarioID,
				)

				continue
			}

			missionID :=
				fmt.Sprintf(
					"EXP-%03d",
					counter,
				)

			fmt.Println(
				"Generated experiment:",
				missionID,
				scenario.Name,
			)

			r.publishScenario(
				missionID,
				scenario,
			)

			counter++
		}
	}
}

func (r *Runner) publishScenario(
	missionID string,
	scenario *Scenario,
) {

	event := events.NewEvent(
		events.SituationCreated,
		missionID,
		"ScenarioSimulator",
		*scenario,
	)

	r.Bus.Publish(event)
}
