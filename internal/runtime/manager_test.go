package runtime

import (
	"sync"
	"testing"

	"github.com/hosnyabbas/cdmas-h/internal/config"
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
)

func managerTestHierarchy() *hierarchy.Hierarchy {
	return &hierarchy.Hierarchy{
		Mission:    "test-mission",
		RootDomain: "EmergencyManagement",
		Nodes: []hierarchy.Node{
			{
				Domain: "Fire",
				Agents: []hierarchy.AgentNode{
					{
						Agent: config.Agent{
							ID:   "agent-1",
							Name: "Fire Agent",
							Role: "WildfireDetectionAgent",
						},
					},
				},
			},
		},
	}
}

func TestManagerStopIsIdempotent(t *testing.T) {
	manager := NewManager(nil)

	if err := manager.Build(managerTestHierarchy(), "mission-1"); err != nil {
		t.Fatalf("Build() failed: %v", err)
	}

	if manager.Directory().Count() != 1 {
		t.Fatalf("expected one registered agent, got %d", manager.Directory().Count())
	}

	manager.Stop()
	manager.Stop()
	manager.Stop()

	if err := manager.Build(managerTestHierarchy(), "mission-2"); err == nil {
		t.Fatal("expected Build() after Stop() to return an error")
	}

	if manager.Directory().Count() != 1 {
		t.Fatal("Build() after Stop() unexpectedly changed the directory")
	}
}

func TestManagerStopBeforeBuild(t *testing.T) {
	manager := NewManager(nil)

	manager.Stop()
	manager.Stop()

	if err := manager.Build(managerTestHierarchy(), "mission-1"); err == nil {
		t.Fatal("expected Build() after Stop() to fail")
	}

	if manager.Directory().Count() != 0 {
		t.Fatal("unexpected agents registered after shutdown")
	}
}

func TestManagerBuildAndStopAreSerialized(t *testing.T) {
	manager := NewManager(nil)

	start := make(chan struct{})
	var wg sync.WaitGroup

	var buildErr error

	wg.Add(2)

	go func() {
		defer wg.Done()
		<-start
		buildErr = manager.Build(managerTestHierarchy(), "mission-1")
	}()

	go func() {
		defer wg.Done()
		<-start
		manager.Stop()
	}()

	close(start)
	wg.Wait()

	// Either Build acquired the lock first and completed, or Stop did.
	// In both cases, subsequent builds must be rejected.
	if err := manager.Build(managerTestHierarchy(), "mission-2"); err == nil {
		t.Fatal("Build() after concurrent shutdown should fail")
	}

	if buildErr == nil && manager.Directory().Count() != 1 {
		t.Fatalf(
			"successful Build() should register one agent, got %d",
			manager.Directory().Count(),
		)
	}

	if buildErr != nil && manager.Directory().Count() != 0 {
		t.Fatalf(
			"Build() should not register agents when shutdown wins, got %d",
			manager.Directory().Count(),
		)
	}
}

func TestManagerBuildRejectsNilHierarchy(t *testing.T) {
	manager := NewManager(nil)

	if err := manager.Build(nil, "mission-1"); err == nil {
		t.Fatal("expected Build() with nil hierarchy to fail")
	}

	manager.Stop()
}
