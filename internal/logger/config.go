package logger

import "github.com/kelseyhightower/envconfig"

type Config struct {
	Level  string `envconfig:"LEVEL" default:"DEBUG"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

func NewConfigMust() Config {
	var config Config
	envconfig.MustProcess("LOGGER", &config)
	return config
}
