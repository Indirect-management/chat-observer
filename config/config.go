package config

import (
	"github.com/caarlos0/env/v11"
)

const PREFIX = "CHAT_OBSERVER_"

type Config struct {
	Port     string `env:"PORT" envDefault:"8080"`
	Postgres DB     `envPrefix:"POSTGRES_"`
}

type DB struct {
	User     string `env:"USER,required"`
	Password string `env:"PASSWORD,required"`
	Host     string `env:"HOST,required"`
	Database string `env:"DATABASE,required"`
}

func NewFromEnv() (*Config, error) {
	cfg, err := env.ParseAsWithOptions[Config](env.Options{
		Prefix: PREFIX,
	})

	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
