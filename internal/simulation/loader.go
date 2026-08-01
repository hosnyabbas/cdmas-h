package simulation

import (
	"os"

	"gopkg.in/yaml.v3"
)

func LoadScenarios(
	path string,
) (*ScenarioConfig, error) {

	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var config ScenarioConfig

	err = yaml.Unmarshal(
		data,
		&config,
	)

	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *ScenarioConfig) Get(
	id string,
) (*Scenario, error) {

	for _, scenario := range c.Scenarios {

		if scenario.ID == id {

			return &scenario, nil
		}
	}

	return nil, nil
}
