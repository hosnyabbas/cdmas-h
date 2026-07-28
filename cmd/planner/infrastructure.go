package main

import (
	"github.com/hosny/CDHMAS/internal/blockchain"
	"github.com/hosny/CDHMAS/internal/events"
	"github.com/hosny/CDHMAS/internal/events/client"
	"github.com/hosny/CDHMAS/internal/gateway"
	"github.com/hosny/CDHMAS/internal/mission"
	"github.com/hosny/CDHMAS/internal/runtime"
)

type Infrastructure struct {
	Runtime *runtime.Runtime

	EventBus *events.Bus

	Ledger *blockchain.Ledger

	Contract *blockchain.OrganizationContract

	Governance *blockchain.Simulator

	MissionManager *mission.Manager
}

func BuildInfrastructure() (*Infrastructure, *gateway.Forwarder) {

	rt := runtime.New()

	ledger := blockchain.NewLedger()

	contract := blockchain.NewOrganizationContract(
		ledger,
	)

	governance := blockchain.NewSimulator()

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

		Ledger: ledger,

		Contract: contract,

		Governance: governance,

		MissionManager: missionManager,
	}, forwarder
}
