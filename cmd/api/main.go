package main

import (
	"context"
	"fmt"
	"log"

	"team-manager-leagues/internal/config"
	"team-manager-leagues/internal/repository"
	"team-manager-leagues/internal/server"
	"team-manager-leagues/internal/service"
	transporthttp "team-manager-leagues/internal/transport/http"
	"team-manager-leagues/migrations"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run returns instead of exiting, so deferred cleanup (the pool) always runs.
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	ctx := context.Background()
	pool, err := repository.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connecting to the database: %w", err)
	}
	defer pool.Close()

	if err := repository.Migrate(ctx, pool, "leagues", migrations.FS); err != nil {
		return fmt.Errorf("migrating: %w", err)
	}

	svc := service.NewLeaguesService(repository.NewStore(pool))
	r := transporthttp.NewRouter(cfg, svc)

	log.Printf("Leagues service starting on port %s", cfg.Port)
	return server.Run(":"+cfg.Port, r)
}
