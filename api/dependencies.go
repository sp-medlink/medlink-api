package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/pkg/jwthelper"
	"github.com/sp-medlink/medlink-api/pkg/livekit"
)

type dependencies struct {
	postgres *pgxpool.Pool
	livekit  *livekit.Client
	jwt      *jwthelper.Client
	logger   *slog.Logger
}

func (d *dependencies) Close() {
	if d == nil {
		return
	}

	if d.postgres != nil {
		d.postgres.Close()
	}
}

type option func(context.Context, *dependencies) error

func NewDependencies(ctx context.Context, opts ...option) (deps *dependencies, err error) {
	defer func() {
		if err != nil {
			deps.Close()
		}
	}()

	deps = &dependencies{}
	for _, opt := range opts {
		if err := opt(ctx, deps); err != nil {
			return nil, err
		}
	}

	return deps, nil
}

func WithPostgres(host, port, user, password, database string) option {
	return func(ctx context.Context, d *dependencies) error {
		connString := fmt.Sprintf("postgresql://%s:%s@%s:%s/%s", user, password, host, port, database)

		pool, err := pgxpool.New(ctx, connString)
		if err != nil {
			return err
		}

		d.postgres = pool
		return nil
	}
}

func WithLivekit(apiKey, apiSecret, url string) option {
	return func(ctx context.Context, d *dependencies) error {
		d.livekit = livekit.NewClient(apiKey, apiSecret, url)
		return nil
	}
}

func WithJWTClient(secret string) option {
	return func(_ context.Context, d *dependencies) error {
		d.jwt = jwthelper.NewClient(secret)
		return nil
	}
}

const (
	EnvLocal = "local"
	EnvDev   = "dev"
	EnvProd  = "prod"
)

func WithLogger(env string) option {
	return func(_ context.Context, d *dependencies) error {
		var logLvl slog.Level
		switch env {
		case EnvLocal:
			logLvl = slog.LevelDebug
		case EnvDev:
			logLvl = slog.LevelDebug
		case EnvProd:
			logLvl = slog.LevelInfo
		default:
			logLvl = slog.LevelInfo
		}

		logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: logLvl,
		}))
		slog.SetDefault(logger)
		d.logger = logger

		return nil
	}
}
