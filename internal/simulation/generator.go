package simulation

import (
	"math/rand"
	"time"
)

type Generator struct {
	Config *ScenarioConfig

	random *rand.Rand
}

func NewGenerator(
	config *ScenarioConfig,
) *Generator {

	return &Generator{

		Config: config,

		random: rand.New(
			rand.NewSource(
				time.Now().UnixNano(),
			),
		),
	}
}

func (g *Generator) RandomScenario() *Scenario {

	if len(g.Config.Scenarios) == 0 {
		return nil
	}

	index := g.random.Intn(
		len(g.Config.Scenarios),
	)

	return &g.Config.Scenarios[index]
}
