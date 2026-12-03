package main

import (
	"github.com/hosnyabbas/cdmas-h/internal/blockchain"
	"github.com/hosnyabbas/cdmas-h/internal/events"
	"github.com/hosnyabbas/cdmas-h/internal/events/client"
	"github.com/hosnyabbas/cdmas-h/internal/gateway"
	"github.com/hosnyabbas/cdmas-h/internal/mission"
	"github.com/hosnyabbas/cdmas-h/internal/runtime"
)

type Infrastructure struct {
        Runtime *runtime.Runtime

        EventBus *events.Bus

        Governance blockchain.Governance

        MissionManager *mission.Manager
}

func BuildInfrastructure() (*Infrastructure, *gateway.Forwarder) {

	rt := runtime.New()

	

	// governance := blockchain.NewSimulator()

    governance := BuildGovernance()
	missionManager := mission.NewManager()

	publisher := client.NewHTTPPublisher(
		"http://localhost:8080/publish",
	)

	forwarder := gateway.StartForwarder(
		rt.EventBus,
		publisher,
	)

	return &Infrastructure{

        Runtime: rt,

        EventBus: rt.EventBus,

        Governance: governance,

        MissionManager: missionManager,
}, forwarder
}
