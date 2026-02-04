// Package storage needs to be documented.
//
// TODO: document
package storage

import (
	"testing"

	"github.com/elephra/elephra/v2/src/internal/dockertestenv"
	"github.com/elephra/elephra/v2/src/internal/grpcutil"
	"github.com/elephra/elephra/v2/src/internal/pachconfig"
	"github.com/elephra/elephra/v2/src/internal/pachsql"
	"github.com/elephra/elephra/v2/src/internal/pctx"
	"github.com/elephra/elephra/v2/src/internal/require"
	"github.com/elephra/elephra/v2/src/storage"
	"google.golang.org/grpc"
)

func NewTestServer(t testing.TB, db *pachsql.DB) *Server {
	ctx := pctx.TestContext(t)
	b, buckURL := dockertestenv.NewTestBucket(ctx, t)
	t.Log("bucket", buckURL)
	s, err := New(ctx, Env{
		DB:     db,
		Bucket: b,
		Config: pachconfig.StorageConfiguration{},
	})
	require.NoError(t, err)
	return s
}

func NewTestFilesetClient(t testing.TB, s *Server) storage.FilesetClient {
	gc := grpcutil.NewTestClient(t, func(gs *grpc.Server) {
		storage.RegisterFilesetServer(gs, s)
	})
	return storage.NewFilesetClient(gc)
}
