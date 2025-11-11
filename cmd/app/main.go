package main

import (
	"app/cmd/app/commands"
	"app/common"
	"log"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
)

func init() {
	common.NewConfig()
}

func main() {
	time.Local = time.UTC

	appEnv := os.Getenv("APP_ENV")
	// Set SENTRY_ENVIRONMENT to APP_ENV if SENTRY_ENVIRONMENT is not set
	if os.Getenv("SENTRY_ENVIRONMENT") == "" && appEnv != "" {
		os.Setenv("SENTRY_ENVIRONMENT", appEnv)
	}

	// https://docs.sentry.io/platforms/go/
	err := sentry.Init(sentry.ClientOptions{
		// Adds request headers and IP for users,
		// visit: https://docs.sentry.io/platforms/go/data-management/data-collected/ for more info
		SendDefaultPII: true,
		EnableTracing:  true,
		// Set TracesSampleRate to 1.0 to capture 100%
		// of transactions for tracing.
		TracesSampleRate: 1.0, // TODO: change to 0.1 in production
		EnableLogs:       true,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
	// Flush buffered events before the program terminates.
	// Set the timeout to the maximum duration the program can afford to wait.
	defer sentry.Flush(2 * time.Second)

	if err := commands.Execute(); err != nil {
		log.Fatalln(err)
	}
}
