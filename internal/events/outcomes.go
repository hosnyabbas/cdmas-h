package events

import (
	"fmt"
	"sync"
)

type TerminalOutcome struct {
	MissionID string
	Type      EventType
	Reason    string
}

type OutcomeRegistry struct {
	mu       sync.Mutex
	outcomes map[string]TerminalOutcome
	watchers map[string]map[uint64]chan TerminalOutcome
	retired  map[string]struct{}
	nextID   uint64
}

func NewOutcomeRegistry() *OutcomeRegistry {
	return &OutcomeRegistry{
		outcomes: make(map[string]TerminalOutcome),
		watchers: make(map[string]map[uint64]chan TerminalOutcome),
		retired:  make(map[string]struct{}),
	}
}

func (r *OutcomeRegistry) Record(outcome TerminalOutcome) error {
	if r == nil {
		return fmt.Errorf("outcome registry is nil")
	}
	if outcome.MissionID == "" {
		return fmt.Errorf("terminal outcome has an empty mission ID")
	}
	if outcome.Type != ReorganizationCompleted &&
		outcome.Type != ReorganizationRejected {
		return fmt.Errorf("invalid terminal outcome type: %s", outcome.Type)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, retired := r.retired[outcome.MissionID]; retired {
		return fmt.Errorf("mission %s outcome registry is retired", outcome.MissionID)
	}

	if existing, ok := r.outcomes[outcome.MissionID]; ok {
		if existing.Type != outcome.Type {
			return fmt.Errorf(
				"conflicting terminal outcomes for mission %s: %s already recorded, cannot record %s",
				outcome.MissionID,
				existing.Type,
				outcome.Type,
			)
		}
		return nil
	}

	r.outcomes[outcome.MissionID] = outcome

	for _, watcher := range r.watchers[outcome.MissionID] {
		watcher <- outcome
	}

	return nil
}

func (r *OutcomeRegistry) Watch(
	missionID string,
) (<-chan TerminalOutcome, func()) {
	ch := make(chan TerminalOutcome, 1)

	if r == nil {
		close(ch)
		return ch, func() {}
	}

	r.mu.Lock()

	if _, retired := r.retired[missionID]; retired {
		r.mu.Unlock()
		close(ch)
		return ch, func() {}
	}

	r.nextID++
	id := r.nextID

	if r.watchers[missionID] == nil {
		r.watchers[missionID] = make(map[uint64]chan TerminalOutcome)
	}
	r.watchers[missionID][id] = ch

	if outcome, ok := r.outcomes[missionID]; ok {
		ch <- outcome
	}
	r.mu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			r.mu.Lock()
			defer r.mu.Unlock()

			delete(r.watchers[missionID], id)
			if len(r.watchers[missionID]) == 0 {
				delete(r.watchers, missionID)
			}
		})
	}

	return ch, cancel
}

func (r *OutcomeRegistry) Forget(missionID string) {
	if r == nil {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, watcher := range r.watchers[missionID] {
		close(watcher)
	}

	delete(r.outcomes, missionID)
	delete(r.watchers, missionID)
	r.retired[missionID] = struct{}{}
}
