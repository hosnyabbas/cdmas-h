package config

type Agent struct {
	ID           string   `yaml:"id" json:"id"`
	Name         string   `yaml:"name" json:"name"`
	Domain       string   `yaml:"domain" json:"domain"`
	Role         string   `yaml:"role" json:"role"`
	Capabilities []string `yaml:"capabilities" json:"capabilities"`
}

type AgentsConfig struct {
	Agents []Agent `yaml:"agents"`
}
