// Command acme-imports is the single binary deployed for every consumer
// runtime. cfg.Runtime selects which service to start; each runtime is a
// separately-scaled pod so we can independently throttle hot import types
// without affecting the rest. See README.md for the full architecture.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bekatediashvili/acme-bulk-imports/domain"
)

type service interface {
	start(ctx context.Context) error
}

func main() {
	logger := log.New(os.Stdout, "[acme-imports] ", log.LstdFlags|log.Lshortfile)

	cfg, err := loadConfig()
	if err != nil {
		logger.Fatalf("load config: %v", err)
	}

	deps := newDeps(logger, cfg)

	services := map[string]service{
		"acme-imports-janitor":                       newJanitorService(cfg, deps),
		"acme-imports-file-breaker":                  newFileBreakerService(cfg, deps),
		"acme-imports-book-consumer":                 newBookConsumerService(cfg, deps),
		"acme-imports-customer-consumer":             newCustomerConsumerService(cfg, deps),
		"acme-imports-order-consumer":                newOrderConsumerService(cfg, deps),
		"acme-imports-customer-transfer-consumer":    newCustomerTransferConsumerService(cfg, deps),
		"acme-imports-outputs-consumer":              newOutputsConsumerService(cfg, deps),
	}

	srv, ok := services[cfg.Runtime]
	if !ok {
		logger.Fatal(fmt.Sprintf("unknown runtime [%s]", cfg.Runtime))
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	logger.Printf("starting runtime=%s env=%s region=%s", cfg.Runtime, cfg.Environment, cfg.AWSRegion)
	if err := srv.start(ctx); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			logger.Printf("runtime=%s shutdown: %v", cfg.Runtime, ctxErr)
			return
		}
		logger.Fatalf("runtime=%s exited: %v", cfg.Runtime, err)
	}
}

// loadConfig is a placeholder that returns a dev-friendly default config.
// Production wires this to a real loader (yaml + envsubst).
func loadConfig() (*domain.Config, error) {
	return &domain.Config{
		Runtime:     envOr("ACME_IMPORTS_RUNTIME", "acme-imports-janitor"),
		Environment: envOr("ACME_IMPORTS_ENVIRONMENT", "local"),
		AWSRegion:   envOr("ACME_IMPORTS_AWS_REGION", "eu-west-1"),
	}, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
