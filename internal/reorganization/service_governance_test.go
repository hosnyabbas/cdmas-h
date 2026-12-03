package reorganization

import (
	"errors"
	"fmt"
	"github.com/hosnyabbas/cdmas-h/internal/blockchain"
	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/llm"
	"github.com/hosnyabbas/cdmas-h/internal/policy"
	"os"
	"strings"
	"testing"
)

type governanceTestClient struct {
	response string
}

func (c *governanceTestClient) Generate(string) (string, error) {
	return c.response, nil
}

func (c *governanceTestClient) ModelName() string {
	return "governance-test-model"
}

type governanceTestDouble struct {
	decision blockchain.GovernanceDecision
	err      error
	calls    int
}

func (g *governanceTestDouble) RegisterMission(
	blockchain.MissionRecord,
) (blockchain.GovernanceDecision, error) {
	return blockchain.GovernanceDecision{}, nil
}

func (g *governanceTestDouble) ApproveOrganization(
	string,
	llm.OrganizationProposal,
) (blockchain.GovernanceDecision, error) {
	return blockchain.GovernanceDecision{}, nil
}

func (g *governanceTestDouble) ApproveReorganization(
	blockchain.GovernanceRequest,
	llm.ReorganizationIntent,
) (blockchain.GovernanceDecision, error) {
	g.calls++
	return g.decision, g.err
}

func (g *governanceTestDouble) PrintAudit() {}

func newGovernanceTestService(
	bus *events.Bus,
	governance *governanceTestDouble,
) *Service {
	return &Service{
		Client: &governanceTestClient{
			response: `{
				"reason": "test reorganization",
				"priority": "high",
				"coordinator": "EvacuationManagement",
				"activate_domains": [],
				"deactivate_domains": [],
				"required_roles": []
			}`,
		},
		FeedbackGenerator: &SemanticFeedbackGenerator{},
		Campaign:          "governance-regression-test",
		TREEnabled:        false,
		DomainRegistry: config.NewDomainRegistry(&config.DomainsConfig{
			Domains: []config.Domain{
				{ID: "EvacuationManagement"},
			},
		}),
		AgentRegistry: config.NewAgentRegistry(&config.AgentsConfig{}),
		Policies:      &policy.Policies{},
		PolicyEngine:  policy.NewEngine(&policy.Policies{}),
		Governance:    governance,
		EventBus:      bus,
		Outcomes:      events.NewOutcomeRegistry(),
	}
}

func runGovernanceTest(
	t *testing.T,
	governance *governanceTestDouble,
	bus *events.Bus,
	missionID string,
) error {
	t.Helper()

	// saveFailedExperiment writes to a relative path. Isolate that output.
	t.Chdir(t.TempDir())

	if err := os.MkdirAll("experiments", 0755); err != nil {
		t.Fatalf("create temporary experiments directory: %v", err)
	}

	service := newGovernanceTestService(bus, governance)

	return service.HandleSituationUpdate(
		events.NewEvent(
			events.SituationUpdated,
			missionID,
			"governance-test",
			nil,
		),
	)
}

func TestGovernanceApprovalErrorPublishesRejection(t *testing.T) {
	bus := events.NewBus()
	sub := bus.SubscribeWithCancel()
	defer sub.Unsubscribe()

	governance := &governanceTestDouble{
		err: errors.New("ledger unavailable"),
	}

	err := runGovernanceTest(
		t,
		governance,
		bus,
		"mission-approval-error",
	)
	if err != nil {
		t.Fatalf("expected handled governance failure, got: %v", err)
	}

	if governance.calls != 1 {
		t.Fatalf("expected one governance call, got %d", governance.calls)
	}

	select {
	case event := <-sub.C():
		if event.Type != events.ReorganizationRejected {
			t.Fatalf("expected ReorganizationRejected, got %s", event.Type)
		}
		if event.MissionID != "mission-approval-error" {
			t.Fatalf("unexpected mission ID: %s", event.MissionID)
		}
		reason, ok := event.Payload.(string)
		if !ok || !strings.Contains(reason, "blockchain approval failed: ledger unavailable") {
			t.Fatalf("unexpected rejection payload: %#v", event.Payload)
		}
	default:
		t.Fatal("expected one rejection event, received none")
	}

	select {
	case event := <-sub.C():
		t.Fatalf("unexpected duplicate or additional event: %s", event.Type)
	default:
	}
}

func TestGovernanceDenialPublishesRejection(t *testing.T) {
	bus := events.NewBus()
	sub := bus.SubscribeWithCancel()
	defer sub.Unsubscribe()

	governance := &governanceTestDouble{
		decision: blockchain.GovernanceDecision{
			Approved: false,
			Reason:   "not approved",
		},
	}

	err := runGovernanceTest(
		t,
		governance,
		bus,
		"mission-governance-denial",
	)
	if err != nil {
		t.Fatalf("expected handled governance denial, got: %v", err)
	}

	if governance.calls != 1 {
		t.Fatalf("expected one governance call, got %d", governance.calls)
	}

	select {
	case event := <-sub.C():
		if event.Type != events.ReorganizationRejected {
			t.Fatalf("expected ReorganizationRejected, got %s", event.Type)
		}
		if event.MissionID != "mission-governance-denial" {
			t.Fatalf("unexpected mission ID: %s", event.MissionID)
		}
		if reason, ok := event.Payload.(string); !ok ||
			reason != "blockchain rejected reorganization" {
			t.Fatalf("unexpected rejection payload: %#v", event.Payload)
		}
	default:
		t.Fatal("expected one rejection event, received none")
	}

	select {
	case event := <-sub.C():
		t.Fatalf("unexpected duplicate or additional event: %s", event.Type)
	default:
	}
}

func TestGovernanceRejectionPublicationFailureIsReturned(t *testing.T) {
	bus := events.NewBus()
	sub := bus.SubscribeWithCancel()
	defer sub.Unsubscribe()

	// Fill the subscriber's bounded queue before the service publishes
	// its critical terminal rejection.
	for i := 0; i < 200; i++ {
		if err := bus.Publish(events.NewEvent(
			events.MissionReceived,
			fmt.Sprintf("filler-%d", i),
			"test",
			nil,
		)); err != nil {
			t.Fatalf("failed filling subscriber queue at event %d: %v", i, err)
		}
	}

	governance := &governanceTestDouble{
		decision: blockchain.GovernanceDecision{
			Approved: false,
		},
	}

	err := runGovernanceTest(
		t,
		governance,
		bus,
		"mission-rejection-overflow",
	)
	if !errors.Is(err, events.ErrSubscriberQueueFull) {
		t.Fatalf("expected queue-full error to be returned, got: %v", err)
	}

	if governance.calls != 1 {
		t.Fatalf("expected one governance call, got %d", governance.calls)
	}

	if len(sub.C()) != 200 {
		t.Fatalf("expected the original 200 queued events to remain, got %d", len(sub.C()))
	}
}
