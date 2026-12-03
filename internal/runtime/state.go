package runtime

import "github.com/hosnyabbas/cdmas-h/internal/situation"

// State represents the current execution state of the runtime.
type State struct {
	ActiveMissionID string

	CurrentSituation *situation.Situation
}
