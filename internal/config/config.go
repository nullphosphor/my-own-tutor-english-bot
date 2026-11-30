package config

import (
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Token           string        `envconfig:"BOT_TOKEN" required:"true"`
	AdminTelegramID int64         `envconfig:"ADMIN_TELEGRAM_ID" required:"true"`
	DatabaseURL     string        `envconfig:"DATABASE_URL" required:"true"`
	Timezone        time.Location `envconfig:"TIMEZONE" default:"UTC"`
}

func NewConfigMust() Config {
	var config Config
	envconfig.MustProcess("", &config)
	return config
}
