package models

type API struct {
	Name   string `yaml:"name"`
	URL    string `yaml:"url"`
	Method string `yaml:"method"`
}

type Config struct {
	APIs []API `yaml:"apis"`
}
