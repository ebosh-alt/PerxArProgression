package config

type Config struct {
	Server ServerConfig `yaml:"Server"`
}

type ServerConfig struct {
	Host           string `yaml:"host"`
	Port           string `yaml:"port"`
	MaxConcurrency int    `yaml:"max_concurrency"`
}
