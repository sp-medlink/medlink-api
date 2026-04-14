package main

import (
	"context"

	"github.com/sethvargo/go-envconfig"
)

type config struct {
	ENV       string `env:"ENV, default=prod"`
	Port      string `env:"PORT, default=8888"`
	APIHost   string `env:"API_HOST"`
	JWTSecret string `env:"JWT_SECRET"`
	Postgres  struct {
		Host string `env:"HOST, default=postgres"`
		Port string `env:"PORT, default=5432"`
		User string `env:"USER, default=postgres"`
		Pass string `env:"PASS, default=postgres"`
		DB   string `env:"DB, default=prod"`
	} `env:", prefix=PG_"`
	Livekit struct {
		APIKey    string `env:"API_KEY"`
		APISecret string `env:"API_SECRET"`
		URL       string `env:"URL"`
	} `env:", prefix=LIVEKIT_"`
}

func newConfig(ctx context.Context) (*config, error) {
	var c config
	if err := envconfig.Process(ctx, &c); err != nil {
		return nil, err
	}

	return &c, nil
}
