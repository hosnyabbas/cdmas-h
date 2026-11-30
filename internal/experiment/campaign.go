package experiment

import (
	"fmt"
	"time"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/simulation"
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
	if c.Config == nil {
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

	maxTimeoutSeconds := int64((time.Duration(1<<63 - 1)) / time.Second)
	if int64(c.Config.TimeoutSeconds) > maxTimeoutSeconds {
		return fmt.Errorf("campaign timeout_seconds exceeds the maximum supported duration")
	}

	timeout := DefaultCampaignTimeout
	if c.Config.TimeoutSeconds > 0 {
		timeout = time.Duration(c.Config.TimeoutSeconds) * time.Second
	}

	fmt.Println("===== CAMPAIGN STARTED =====")
	fmt.Println("Campaign:", c.Config.Name)
	fmt.Println("Repetitions:", c.Config.Repetitions)
	fmt.Println("Terminal-event timeout:", timeout)

	for i := 1; i <= c.Config.Repetitions; i++ {
		missionID := fmt.Sprintf("EXP-%03d", i)

		fmt.Printf(
			"\n--- Experiment %d/%d (%s) ---\n",
			i,
			c.Config.Repetitions,
			missionID,
		)

		if err := c.runRepetition(missionID, timeout); err != nil {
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

func (c *Campaign) runRepetition(
	missionID string,
	timeout time.Duration,
) error {

	if c.Outcomes != nil {
		outcomeCh, cancel := c.Outcomes.Watch(missionID)
		defer cancel()
		defer c.Outcomes.Forget(missionID)

		scenario, err := c.Runner.RunOnce(missionID)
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
			fmt.Println(
				"Experiment finished:",
				missionID,
				outcome.Type,
			)
			return nil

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

	scenario, err := c.Runner.RunOnce(missionID)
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
		case event := <-subscription.C():
			if event.MissionID != missionID {
				continue
			}

			if event.Type != events.ReorganizationCompleted &&
				event.Type != events.ReorganizationRejected {
				continue
			}

			fmt.Println(
				"Experiment finished:",
				missionID,
				event.Type,
			)
			return nil

		case <-timer.C:
			return fmt.Errorf(
				"mission %s timed out after %s waiting for a matching terminal event",
				missionID,
				timeout,
			)
		}
	}
}
