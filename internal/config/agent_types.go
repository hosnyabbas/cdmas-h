package config

type Agent struct {
	ID           string   `yaml:"id"`
	Name         string   `yaml:"name"`
	Domain       string   `yaml:"domain"`
	Role         string   `yaml:"role"`
	Capabilities []string `yaml:"capabilities"`
}

type AgentsConfig struct {
	Agents []Agent `yaml:"agents"`
}
