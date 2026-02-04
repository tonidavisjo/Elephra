package server

import (
	"context"

	"github.com/dexidp/dex/storage"
	"github.com/elephra/elephra/v2/src/internal/pachconfig"
	"github.com/elephra/elephra/v2/src/internal/pachsql"
	"github.com/elephra/elephra/v2/src/internal/pctx"
	"github.com/elephra/elephra/v2/src/internal/serviceenv"
)

// Env is the set of dependencies required by the API server
type Env struct {
	DB                *pachsql.DB
	DexStorage        storage.Storage
	Config            *pachconfig.Configuration
	BackgroundContext context.Context
}

func EnvFromServiceEnv(senv serviceenv.ServiceEnv) Env {
	return Env{
		DB:                senv.GetDBClient(),
		DexStorage:        senv.GetDexDB(),
		Config:            senv.Config(),
		BackgroundContext: pctx.Child(senv.Context(), "identity"),
	}
}
