package config

import (
	"os"
	"gopkg.in/yaml.v3"
	"yaml-runner/internal/models"
)

func LoadConfig(path string) models.Config {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var c models.Config
	yaml.Unmarshal(data, &c)
	return c
}