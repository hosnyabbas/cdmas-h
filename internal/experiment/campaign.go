package experiment

import (
	"fmt"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/simulation"
)

type Campaign struct {
	Config *CampaignConfig

	Runner *simulation.Runner

	Bus *events.Bus
}

func NewCampaign(
	config *CampaignConfig,
	runner *simulation.Runner,
	bus *events.Bus,
) *Campaign {

	return &Campaign{
		Config: config,
		Runner: runner,
		Bus:    bus,
	}
}

func (c *Campaign) Run() {

	fmt.Println(
		"===== CAMPAIGN STARTED =====",
	)

	fmt.Println(
		"Campaign:",
		c.Config.Name,
	)

	fmt.Println(
		"Repetitions:",
		c.Config.Repetitions,
	)

	for i := 1; i <= c.Config.Repetitions; i++ {

		missionID :=
			fmt.Sprintf(
				"EXP-%03d",
				i,
			)

		fmt.Printf(
			"\n--- Experiment %d/%d (%s) ---\n",
			i,
			c.Config.Repetitions,
			missionID,
		)

		// Subscribe before publishing the scenario
		eventsChannel := c.Bus.Subscribe()

		scenario :=
			c.Runner.RunOnce(
				missionID,
			)

		if scenario != nil {

			fmt.Println(
				"Scenario:",
				scenario.Name,
			)

		}

		// Wait until this experiment completes
		for event := range eventsChannel {

			if event.Type == events.ReorganizationCompleted ||
				event.Type == events.ReorganizationRejected {

				fmt.Println(
					"Experiment finished:",
					missionID,
					event.Type,
				)

				break
			}
		}
	}

	fmt.Println(
		"===== CAMPAIGN FINISHED =====",
	)
}
