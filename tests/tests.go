package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New builds the application for a test with its own copy of the test
// database (fma_fixmeappvn_test_N, created from DATABASE_URL).
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "false",
			"CACHE_STORE":       "memory",
			"LOG_LEVEL":         "warning",
			"OTEL_SDK_DISABLED": "true",
			"QUEUE_CONNECTION":  "sync",
		}),
		withCleanSchemas,
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
