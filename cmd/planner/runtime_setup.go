package main

import (
	"github.com/hosny/CDHMAS/internal/hierarchy"
	"github.com/hosny/CDHMAS/internal/runtime"
)

func BuildPlannerRuntime(
	hier hierarchy.Hierarchy,
) (*runtime.Runtime, *runtime.Manager, error) {

	appRuntime := runtime.New()

	manager := runtime.NewManager(appRuntime.EventBus)

	err := manager.Build(&hier)
	if err != nil {
		return nil, nil, err
	}

	appRuntime.AttachDirectory(
		manager.Directory(),
	)

	return appRuntime, manager, nil
}