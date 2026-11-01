package util

import (
	"os"

	"go.yaml.in/yaml/v4"
)

type BotConfig struct {
	Token  string `yaml:"token"`
	Id     string `yaml:"id"`
	Secret string `yaml:"secret"`
	Pubkey string `yaml:"pubkey"`
}

// LoadConfig reads the bot config from a YAML file.
func LoadConfig(path string) (BotConfig, error) {
	var cfg BotConfig
	file, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	return cfg, yaml.Unmarshal(file, &cfg)
}
