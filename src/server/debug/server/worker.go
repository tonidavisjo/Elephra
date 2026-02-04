package server

import (
	"context"

	"github.com/elephra/elephra/v2/src/internal/pctx"
	"github.com/elephra/elephra/v2/src/internal/pfsload"
	"github.com/elephra/elephra/v2/src/internal/task"
	"github.com/elephra/elephra/v2/src/pfs"
)

type WorkerEnv struct {
	PFS         pfs.APIClient
	TaskService task.Service
}

type Worker struct {
	env WorkerEnv
}

func NewWorker(env WorkerEnv) *Worker {
	return &Worker{
		env: env,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	return pfsload.Worker(pctx.Child(ctx, "pfsload"), w.env.PFS, w.env.TaskService)
}
