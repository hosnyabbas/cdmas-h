package main

import (
	"fmt"

	"github.com/hosnyabbas/cdmas-h/internal/blockchain"
	"github.com/hosnyabbas/cdmas-h/internal/blockchain/fabric"
	"github.com/hosnyabbas/cdmas-h/internal/config"
)

func BuildGovernance() blockchain.Governance {

	cfg, err := config.LoadFabricConfig(
		"configs/fabric.yaml",
	)

	if err != nil {
		fmt.Println(
			"Fabric config unavailable, using simulator:",
			err,
		)

		return blockchain.NewSimulator()
	}

	if cfg.Enabled {

		client, err := fabric.Connect(cfg)

		if err != nil {
			panic(
				fmt.Errorf(
					"failed to connect to Fabric: %w",
					err,
				),
			)
		}

		if err != nil {
			panic(
				fmt.Errorf(
					"failed to connect to Fabric: %w",
					err,
				),
			)
		}

		fmt.Println(
			"Using Hyperledger Fabric governance",
		)

		return fabric.NewGovernance(client)
	}

	fmt.Println(
		"Using simulator governance",
	)

	return blockchain.NewSimulator()
}
