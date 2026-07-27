package runtime

import "github.com/hosny/CDHMAS/internal/situation"

// State represents the current execution state of the runtime.
type State struct {
	ActiveMissionID string

	CurrentSituation *situation.Situation
}
