package simulation

import (
	"fmt"
	"math/rand"
	"time"
)

type Generator struct {
	Config *ScenarioConfig
	random *rand.Rand
	seed   int64
}

func NewGenerator(config *ScenarioConfig) *Generator {
	seed := time.Now().UnixNano()
	return &Generator{
		Config: config,
		seed:   seed,
		random: rand.New(rand.NewSource(seed)),
	}
}

// SetSeed resets the generator's random source.
func (g *Generator) SetSeed(seed int64) {
	if g == nil {
		return
	}
	g.seed = seed
	g.random = rand.New(rand.NewSource(seed))
}

// Seed returns the seed currently used by the generator.
func (g *Generator) Seed() int64 {
	if g == nil {
		return 0
	}
	return g.seed
}

// RandomScenarioID selects an ID only from the supplied campaign scenarios.
func (g *Generator) RandomScenarioID(ids []string) (string, error) {
	if g == nil || g.random == nil {
		return "", fmt.Errorf("scenario generator is not initialized")
	}
	if len(ids) == 0 {
		return "", fmt.Errorf("campaign scenario list is empty")
	}
	return ids[g.random.Intn(len(ids))], nil
}

func (g *Generator) RandomScenario() *Scenario {
	if g == nil || g.Config == nil || g.random == nil ||
		len(g.Config.Scenarios) == 0 {
		return nil
	}

	index := g.random.Intn(len(g.Config.Scenarios))
	return &g.Config.Scenarios[index]
}
