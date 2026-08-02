package config

type Domain struct {
	ID          string `yaml:"id"`
	Description string `yaml:"description"`
}

type DomainsConfig struct {
	Domains []Domain `yaml:"domains"`
}

type ExperimentConfig struct {
	Campaign string `yaml:"campaign"`
	LLMModel string `yaml:"llm_model"`
}
