package experiment

import (
	"fmt"
	"time"

	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/simulation"
)

const DefaultCampaignTimeout = 10 * time.Minute

type Campaign struct {
	Config   *CampaignConfig
	Runner   *simulation.Runner
	Bus      *events.Bus
	Outcomes *events.OutcomeRegistry
}

func NewCampaign(
	config *CampaignConfig,
	runner *simulation.Runner,
	bus *events.Bus,
	outcomes ...*events.OutcomeRegistry,
) *Campaign {
	campaign := &Campaign{
		Config: config,
		Runner: runner,
		Bus:    bus,
	}
	if len(outcomes) > 0 {
		campaign.Outcomes = outcomes[0]
	}
	return campaign
}

func (c *Campaign) Run() error {
	if c == nil || c.Config == nil {
		return fmt.Errorf("campaign configuration is nil")
	}
	if c.Runner == nil {
		return fmt.Errorf("campaign runner is nil")
	}
	if c.Bus == nil {
		return fmt.Errorf("campaign event bus is nil")
	}
	if c.Runner.Bus == nil {
		return fmt.Errorf("campaign runner event bus is nil")
	}
	if c.Runner.Generator == nil {
		return fmt.Errorf("campaign scenario generator is nil")
	}
	if c.Runner.Bus != c.Bus {
		return fmt.Errorf("campaign and runner must use the same event bus")
	}
	if c.Config.TimeoutSeconds < 0 {
		return fmt.Errorf("campaign timeout_seconds must not be negative")
	}
	if c.Config.Repetitions <= 0 {
		return fmt.Errorf("campaign repetitions must be greater than zero")
	}

	maxTimeoutSeconds := int64((time.Duration(1<<63 - 1)) / time.Second)
	if int64(c.Config.TimeoutSeconds) > maxTimeoutSeconds {
		return fmt.Errorf("campaign timeout_seconds exceeds the maximum supported duration")
	}

	timeout := DefaultCampaignTimeout
	if c.Config.TimeoutSeconds > 0 {
		timeout = time.Duration(c.Config.TimeoutSeconds) * time.Second
	}

	if c.Config.Seed != nil {
		c.Runner.Generator.SetSeed(*c.Config.Seed)
	}

	if len(c.Config.Scenarios) > 0 {
		for _, id := range c.Config.Scenarios {
			if id == "" {
				return fmt.Errorf("campaign scenario IDs must not be empty")
			}
		}
	}

	fmt.Println("===== CAMPAIGN STARTED =====")
	fmt.Println("Campaign:", c.Config.Name)
	fmt.Println("Repetitions:", c.Config.Repetitions)
	fmt.Println("Terminal-event timeout:", timeout)

	if c.Config.Seed != nil {
		fmt.Println("Scenario-selection seed:", *c.Config.Seed)
	}

	for i := 1; i <= c.Config.Repetitions; i++ {
		missionID := fmt.Sprintf("EXP-%03d", i)

		fmt.Printf(
			"\n--- Experiment %d/%d (%s) ---\n",
			i,
			c.Config.Repetitions,
			missionID,
		)

		if err := c.runRepetitionAt(missionID, timeout, i); err != nil {
			return fmt.Errorf(
				"campaign %q stopped: %w",
				c.Config.Name,
				err,
			)
		}
	}

	fmt.Println("===== CAMPAIGN FINISHED =====")
	return nil
}

// runRepetition retains the existing test and caller interface.
func (c *Campaign) runRepetition(
	missionID string,
	timeout time.Duration,
) error {
	return c.runRepetitionAt(missionID, timeout, 1)
}

func (c *Campaign) runRepetitionAt(
	missionID string,
	timeout time.Duration,
	repetition int,
) error {
	launch := func() (*simulation.Scenario, error) {
		if len(c.Config.Scenarios) == 0 {
			return c.Runner.RunOnce(missionID)
		}

		var scenarioID string
		if c.Config.RandomScenarios {
			selected, err := c.Runner.Generator.RandomScenarioID(c.Config.Scenarios)
			if err != nil {
				return nil, err
			}
			scenarioID = selected
		} else {
			index := (repetition - 1) % len(c.Config.Scenarios)
			scenarioID = c.Config.Scenarios[index]
		}

		return c.Runner.RunScenario(missionID, scenarioID)
	}

	if c.Outcomes != nil {
		outcomeCh, cancel := c.Outcomes.Watch(missionID)
		defer cancel()
		defer c.Outcomes.Forget(missionID)

		scenario, err := launch()
		if err != nil {
			return err
		}
		if scenario == nil {
			return fmt.Errorf(
				"mission %s: scenario generator returned no scenario",
				missionID,
			)
		}

		fmt.Println("Scenario:", scenario.Name)

		timer := time.NewTimer(timeout)
		defer timer.Stop()

		select {
		case outcome, ok := <-outcomeCh:
			if !ok {
				return fmt.Errorf(
					"mission %s: terminal outcome watcher closed unexpectedly",
					missionID,
				)
			}
			return evaluateOutcome(missionID, outcome)

		case <-timer.C:
			return fmt.Errorf(
				"mission %s timed out after %s waiting for a terminal outcome",
				missionID,
				timeout,
			)
		}
	}

	subscription := c.Bus.SubscribeWithCancel()
	defer subscription.UnsubscribeAndWait()

	scenario, err := launch()
	if err != nil {
		return err
	}
	if scenario == nil {
		return fmt.Errorf(
			"mission %s: scenario generator returned no scenario",
			missionID,
		)
	}

	fmt.Println("Scenario:", scenario.Name)

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case event, ok := <-subscription.C():
			if !ok {
				return fmt.Errorf(
					"mission %s: event subscription closed unexpectedly",
					missionID,
				)
			}
			if event.MissionID != missionID {
				continue
			}

			switch event.Type {
			case events.ReorganizationCompleted:
				fmt.Println("Experiment completed:", missionID)
				return nil

			case events.ReorganizationRejected:
				return fmt.Errorf(
					"mission %s: reorganization rejected",
					missionID,
				)
			}

		case <-timer.C:
			return fmt.Errorf(
				"mission %s timed out after %s waiting for a matching terminal event",
				missionID,
				timeout,
			)
		}
	}
}

func evaluateOutcome(
	missionID string,
	outcome events.TerminalOutcome,
) error {
	switch outcome.Type {
	case events.ReorganizationCompleted:
		fmt.Println("Experiment completed:", missionID)
		return nil

	case events.ReorganizationRejected:
		if outcome.Reason != "" {
			return fmt.Errorf(
				"mission %s: reorganization rejected: %s",
				missionID,
				outcome.Reason,
			)
		}
		return fmt.Errorf(
			"mission %s: reorganization rejected",
			missionID,
		)

	default:
		return fmt.Errorf(
			"mission %s: unexpected terminal outcome %q",
			missionID,
			outcome.Type,
		)
	}
}
