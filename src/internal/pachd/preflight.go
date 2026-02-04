package pachd

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/elephra/elephra/v2/src/internal/log"
	"github.com/elephra/elephra/v2/src/internal/pachconfig"
	"github.com/elephra/elephra/v2/src/internal/preflight"
	"github.com/elephra/elephra/v2/src/version"
)

type PreFlightEnv struct {
	// DB should be a direct database connection.
	DB *sqlx.DB
}

// PreFlight is a minimal pachd for running preflight checks.
type PreFlight struct {
	base
	env    PreFlightEnv
	config pachconfig.PachdPreflightConfiguration
}

func NewPreflight(env PreFlightEnv, config pachconfig.PachdPreflightConfiguration) *PreFlight {
	pf := &PreFlight{env: env, config: config}
	pf.addSetup(
		printVersion(),
		awaitDB(env.DB),
		setupStep{
			Name: "testMigrations",
			Fn: func(ctx context.Context) error {
				return preflight.TestMigrations(ctx, pf.env.DB)
			},
		},
		setupStep{
			Name: "OK",
			Fn: func(ctx context.Context) error {
				log.Info(ctx, "all preflight checks OK; it is safe to upgrade this environment to Elephra "+version.Version.Canonical())
				return nil
			},
		},
	)
	return pf
}
