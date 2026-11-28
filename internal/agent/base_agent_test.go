package agent

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func assertAgentDone(t *testing.T, a *BaseAgent) {
	t.Helper()

	select {
	case <-a.done:
	case <-time.After(5 * time.Second):
		t.Fatal("agent worker did not terminate")
	}
}

func TestBaseAgentStartIsIdempotent(t *testing.T) {
	a := NewBaseAgent("agent-1", "Agent 1", "worker", "test")

	a.Start()
	a.Start()
	a.Start()

	if !a.started {
		t.Fatal("agent should be marked as started")
	}

	for i := 0; i < 3; i++ {
		a.Assign(Task{
			ID:   fmt.Sprintf("task-%d", i),
			Name: fmt.Sprintf("Task %d", i),
		})
	}

	a.Stop()

	assertAgentDone(t, a)

	if got := len(a.tasks); got != 0 {
		t.Fatalf("expected empty task queue after Stop, got %d queued tasks", got)
	}
}

func TestBaseAgentStopBeforeStart(t *testing.T) {
	a := NewBaseAgent("agent-2", "Agent 2", "worker", "test")

	a.Stop()
	a.Stop()
	a.Start()
	a.Assign(Task{ID: "late", Name: "Late task"})

	assertAgentDone(t, a)

	if !a.started {
		t.Fatal("Stop should launch the worker to complete shutdown safely")
	}
	if got := len(a.tasks); got != 0 {
		t.Fatalf("assignment after Stop should be ignored, got %d queued tasks", got)
	}
}

func TestBaseAgentStopDrainsAcceptedTasks(t *testing.T) {
	a := NewBaseAgent("agent-3", "Agent 3", "worker", "test")

	// Queue tasks before starting the worker. They have been accepted
	// before shutdown and should be processed before the worker exits.
	for i := 0; i < cap(a.tasks); i++ {
		a.Assign(Task{
			ID:   fmt.Sprintf("task-%d", i),
			Name: fmt.Sprintf("Task %d", i),
		})
	}

	a.Start()
	a.Stop()

	assertAgentDone(t, a)

	if got := len(a.tasks); got != 0 {
		t.Fatalf("expected accepted tasks to be drained, got %d remaining", got)
	}
	if got := a.State(); got != Completed {
		t.Fatalf("expected final state %q, got %q", Completed, got)
	}
}

func TestBaseAgentConcurrentAssignAndStop(t *testing.T) {
	a := NewBaseAgent("agent-4", "Agent 4", "worker", "test")
	a.Start()

	const assignments = 100
	const stopCallers = 4

	start := make(chan struct{})
	var assignWG sync.WaitGroup

	for i := 0; i < assignments; i++ {
		assignWG.Add(1)
		go func(i int) {
			defer assignWG.Done()
			<-start
			a.Assign(Task{
				ID:   fmt.Sprintf("task-%d", i),
				Name: fmt.Sprintf("Task %d", i),
			})
		}(i)
	}

	var stopWG sync.WaitGroup
	for i := 0; i < stopCallers; i++ {
		stopWG.Add(1)
		go func() {
			defer stopWG.Done()
			<-start
			a.Stop()
		}()
	}

	close(start)

	assignDone := make(chan struct{})
	go func() {
		assignWG.Wait()
		close(assignDone)
	}()

	select {
	case <-assignDone:
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent assignments did not finish")
	}

	stopDone := make(chan struct{})
	go func() {
		stopWG.Wait()
		close(stopDone)
	}()

	select {
	case <-stopDone:
	case <-time.After(5 * time.Second):
		t.Fatal("concurrent Stop calls did not finish")
	}

	assertAgentDone(t, a)

	if got := len(a.tasks); got != 0 {
		t.Fatalf("expected no stranded tasks after concurrent shutdown, got %d", got)
	}

	// Calls made after shutdown must not enqueue new tasks.
	a.Assign(Task{ID: "after-stop", Name: "After stop"})
	if got := len(a.tasks); got != 0 {
		t.Fatalf("assignment after shutdown was accepted: %d queued tasks", got)
	}
}

func TestBaseAgentStopBeforeStartDrainsAcceptedTasks(t *testing.T) {
	a := NewBaseAgent("agent-5", "Agent 5", "worker", "test")

	a.Assign(Task{
		ID:   "queued-before-start",
		Name: "Queued before start",
	})

	if got := len(a.tasks); got != 1 {
		t.Fatalf("expected one accepted task before shutdown, got %d", got)
	}

	a.Stop()

	assertAgentDone(t, a)

	if got := len(a.tasks); got != 0 {
		t.Fatalf("expected pre-start task to be drained, got %d remaining", got)
	}

	if got := a.State(); got != Completed {
		t.Fatalf("expected final state %q, got %q", Completed, got)
	}
}
