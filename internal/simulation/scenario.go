package simulation

type Scenario struct {
	ID string `yaml:"id"`

	Name string `yaml:"name"`

	Severity string `yaml:"severity"`

	EventType string `yaml:"event_type"`

	Description string `yaml:"description"`
}

type ScenarioConfig struct {
	Scenarios []Scenario `yaml:"scenarios"`
}
