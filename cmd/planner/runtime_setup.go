package main

import (
	"github.com/hosnyabbas/cdmas-h/internal/hierarchy"
	"github.com/hosnyabbas/cdmas-h/internal/runtime"
)

func BuildPlannerRuntime(
	rt *runtime.Runtime,
	hier hierarchy.Hierarchy,
	missionID string,
) (*runtime.Manager, error) {

	manager := runtime.NewManager(rt.EventBus)

	if err := manager.Build(&hier, missionID); err != nil {
		return nil, err
	}

	rt.AttachDirectory(
		manager.Directory(),
	)

	return manager, nil
}
