package simulation

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/events"
)

type Runner struct {
	Bus       *events.Bus
	Generator *Generator
}

func NewRunner(bus *events.Bus, generator *Generator) *Runner {
	return &Runner{
		Bus:       bus,
		Generator: generator,
	}
}

func (r *Runner) RunOnce(missionID string) (*Scenario, error) {
	if r == nil || r.Generator == nil || r.Generator.Config == nil {
		return nil, fmt.Errorf("simulation runner is not initialized")
	}
	if r.Bus == nil {
		return nil, fmt.Errorf("simulation event bus is nil")
	}
	if len(r.Generator.Config.Scenarios) == 0 {
		return nil, fmt.Errorf("no scenarios available in simulation configuration")
	}

	scenario := r.Generator.RandomScenario()
	if scenario == nil {
		return nil, fmt.Errorf("failed to select a scenario")
	}

	if err := r.publishScenario(missionID, scenario); err != nil {
		return nil, fmt.Errorf(
			"publish scenario for mission %s: %w",
			missionID,
			err,
		)
	}
	return scenario, nil
}

// RunScenario publishes the explicitly selected configured scenario.
func (r *Runner) RunScenario(missionID, scenarioID string) (*Scenario, error) {
	if r == nil || r.Generator == nil || r.Generator.Config == nil {
		return nil, fmt.Errorf("simulation runner is not initialized")
	}
	if r.Bus == nil {
		return nil, fmt.Errorf("simulation event bus is nil")
	}

	scenario, err := r.Generator.Config.Get(scenarioID)
	if err != nil {
		return nil, err
	}
	if scenario == nil {
		return nil, fmt.Errorf("scenario %q is nil", scenarioID)
	}

	if err := r.publishScenario(missionID, scenario); err != nil {
		return nil, fmt.Errorf("publish scenario event: %w", err)
	}
	return scenario, nil
}

func (r *Runner) RunExperiment(
	experiment *ExperimentConfig,
	scenarios *ScenarioConfig,
) {
	if r == nil || r.Bus == nil || experiment == nil || scenarios == nil {
		fmt.Println("Cannot run experiment: runner or configuration is nil")
		return
	}

	counter := 1
	for i := 0; i < experiment.Repetitions; i++ {
		for _, scenarioID := range experiment.Scenarios {
			scenario, err := scenarios.Get(scenarioID)
			if err != nil || scenario == nil {
				fmt.Println("Scenario not found:", scenarioID)
				continue
			}

			missionID := fmt.Sprintf("EXP-%03d", counter)
			counter++

			fmt.Println("Generated experiment:", missionID, scenario.Name)

			if err := r.publishScenario(missionID, scenario); err != nil {
				fmt.Println("Failed to publish scenario:", err)
				continue
			}
		}
	}
}

func (r *Runner) publishScenario(
	missionID string,
	scenario *Scenario,
) error {
	if r == nil || r.Bus == nil {
		return fmt.Errorf("simulation event bus is nil")
	}
	if scenario == nil {
		return fmt.Errorf("scenario is nil")
	}

	event := events.NewEvent(
		events.SituationCreated,
		missionID,
		"ScenarioSimulator",
		*scenario,
	)
	return r.Bus.Publish(event)
}
