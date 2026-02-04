package fileset

import (
	"testing"

	"github.com/elephra/elephra/v2/src/internal/dockertestenv"
	"github.com/elephra/elephra/v2/src/internal/pctx"
)

func TestPostgresStore(t *testing.T) {
	StoreTestSuite(t, func(t testing.TB) MetadataStore {
		ctx := pctx.TestContext(t)
		db := dockertestenv.NewTestDB(t)
		return NewTestStore(ctx, t, db)
	})
}
