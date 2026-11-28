package experiment

import (
	"strings"
	"testing"
	"time"

	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/simulation"
)

func newTestCampaign(bus *events.Bus, scenarios []simulation.Scenario) *Campaign {
	generator := simulation.NewGenerator(&simulation.ScenarioConfig{
		Scenarios: scenarios,
	})

	runner := simulation.NewRunner(bus, generator)

	return NewCampaign(
		&CampaignConfig{
			Name:        "campaign-test",
			Repetitions: 1,
		},
		runner,
		bus,
	)
}

func TestCampaignAcceptsOnlyMatchingTerminalEvent(t *testing.T) {
	for _, terminalType := range []events.EventType{
		events.ReorganizationCompleted,
		events.ReorganizationRejected,
	} {
		t.Run(string(terminalType), func(t *testing.T) {
			bus := events.NewBus()
			observer := bus.SubscribeWithCancel()
			defer observer.UnsubscribeAndWait()

			campaign := newTestCampaign(bus, []simulation.Scenario{
				{Name: "test-scenario"},
			})

			observerDone := make(chan struct{})

			go func() {
				defer close(observerDone)

				for event := range observer.C() {
					if event.Type != events.SituationCreated ||
						event.MissionID != "EXP-001" {
						continue
					}

					_ = bus.Publish(events.NewEvent(
						events.ReorganizationCompleted,
						"EXP-OTHER",
						"test",
						nil,
					))

					_ = bus.Publish(events.NewEvent(
						terminalType,
						"EXP-001",
						"test",
						nil,
					))

					return
				}
			}()

			err := campaign.runRepetition("EXP-001", time.Second)
			if err != nil {
				t.Fatalf("runRepetition returned unexpected error: %v", err)
			}

			<-observerDone
		})
	}
}

func TestCampaignTimesOutWithoutMatchingTerminalEvent(t *testing.T) {
	bus := events.NewBus()
	campaign := newTestCampaign(bus, []simulation.Scenario{
		{Name: "test-scenario"},
	})

	err := campaign.runRepetition("EXP-TIMEOUT", 25*time.Millisecond)
	if err == nil {
		t.Fatal("expected timeout error")
	}

	if !strings.Contains(err.Error(), "EXP-TIMEOUT") {
		t.Fatalf("timeout error does not identify mission: %v", err)
	}

	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout error, got: %v", err)
	}
}

func TestCampaignRejectsMissingScenario(t *testing.T) {
	bus := events.NewBus()
	campaign := newTestCampaign(bus, nil)

	err := campaign.runRepetition("EXP-EMPTY", time.Second)
	if err == nil {
		t.Fatal("expected missing-scenario error")
	}

	if !strings.Contains(err.Error(), "no scenario") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCampaignPropagatesScenarioPublicationErrorAndUnsubscribes(t *testing.T) {
	bus := events.NewBus()

	// Fill an existing subscriber queue so the runner's publication
	// is rejected for that subscriber.
	fullSubscriber := bus.SubscribeWithCancel()

	for i := 0; i < 200; i++ {
		if err := bus.Publish(events.NewEvent(
			events.SituationUpdated,
			"EXP-FILL",
			"test",
			nil,
		)); err != nil {
			t.Fatalf("unexpected error while filling queue at %d: %v", i, err)
		}
	}

	campaign := newTestCampaign(bus, []simulation.Scenario{
		{Name: "test-scenario"},
	})

	err := campaign.runRepetition("EXP-PUBLISH-ERROR", time.Second)
	if err == nil {
		t.Fatal("expected scenario publication error")
	}

	if !strings.Contains(err.Error(), "publish scenario") {
		t.Fatalf("unexpected publication error: %v", err)
	}

	fullSubscriber.UnsubscribeAndWait()

	assertNoLeakedCampaignSubscription(t, bus)
}

func assertNoLeakedCampaignSubscription(t *testing.T, bus *events.Bus) {
	t.Helper()

	probe := bus.SubscribeWithCancel()
	defer probe.UnsubscribeAndWait()

	for i := 0; i < 201; i++ {
		if err := bus.Publish(events.NewEvent(
			events.SituationUpdated,
			"EXP-CLEANUP",
			"test",
			nil,
		)); err != nil {
			t.Fatalf("unexpected publication error at event %d: %v", i+1, err)
		}

		select {
		case <-probe.C():
			// Probe received the event.
		default:
			t.Fatalf("probe did not receive event %d", i+1)
		}
	}
}

func TestCampaignUnsubscribesAfterTimeout(t *testing.T) {
	bus := events.NewBus()
	campaign := newTestCampaign(bus, []simulation.Scenario{
		{Name: "test-scenario"},
	})

	if err := campaign.runRepetition("EXP-TIMEOUT-CLEANUP", 10*time.Millisecond); err == nil {
		t.Fatal("expected timeout")
	}

	assertNoLeakedCampaignSubscription(t, bus)
}

func TestCampaignUnsubscribesWhenScenarioIsMissing(t *testing.T) {
	bus := events.NewBus()
	campaign := newTestCampaign(bus, nil)

	if err := campaign.runRepetition("EXP-MISSING-CLEANUP", time.Second); err == nil {
		t.Fatal("expected missing-scenario error")
	}

	assertNoLeakedCampaignSubscription(t, bus)
}

func TestCampaignUnsubscribesAfterMatchingTerminalEvent(t *testing.T) {
	bus := events.NewBus()
	observer := bus.SubscribeWithCancel()
	defer observer.UnsubscribeAndWait()

	campaign := newTestCampaign(bus, []simulation.Scenario{
		{Name: "test-scenario"},
	})

	go func() {
		for event := range observer.C() {
			if event.Type == events.SituationCreated &&
				event.MissionID == "EXP-SUCCESS-CLEANUP" {
				_ = bus.Publish(events.NewEvent(
					events.ReorganizationCompleted,
					"EXP-SUCCESS-CLEANUP",
					"test",
					nil,
				))
				return
			}
		}
	}()

	if err := campaign.runRepetition("EXP-SUCCESS-CLEANUP", time.Second); err != nil {
		t.Fatalf("unexpected campaign error: %v", err)
	}

	observer.UnsubscribeAndWait()
	assertNoLeakedCampaignSubscription(t, bus)
}

func TestCampaignRunValidatesDependenciesAndTimeout(t *testing.T) {
	validBus := events.NewBus()
	validCampaign := newTestCampaign(validBus, []simulation.Scenario{
		{Name: "test-scenario"},
	})

	tests := []struct {
		name     string
		campaign *Campaign
		want     string
	}{
		{
			name: "nil runner bus",
			campaign: func() *Campaign {
				c := *validCampaign
				runner := *validCampaign.Runner
				runner.Bus = nil
				c.Runner = &runner
				return &c
			}(),
			want: "runner event bus is nil",
		},
		{
			name: "nil generator",
			campaign: func() *Campaign {
				c := *validCampaign
				runner := *validCampaign.Runner
				runner.Generator = nil
				c.Runner = &runner
				return &c
			}(),
			want: "scenario generator is nil",
		},
		{
			name: "different event buses",
			campaign: func() *Campaign {
				c := *validCampaign
				c.Bus = events.NewBus()
				return &c
			}(),
			want: "same event bus",
		},
		{
			name: "negative timeout",
			campaign: func() *Campaign {
				c := *validCampaign
				config := *validCampaign.Config
				config.TimeoutSeconds = -1
				c.Config = &config
				return &c
			}(),
			want: "must not be negative",
		},
		{
			name: "timeout exceeds duration",
			campaign: func() *Campaign {
				c := *validCampaign
				config := *validCampaign.Config
				config.TimeoutSeconds = int(^uint(0) >> 1)
				c.Config = &config
				return &c
			}(),
			want: "maximum supported duration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.campaign.Run()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Run() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}
