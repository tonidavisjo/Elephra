package dbutil_test

import (
	"context"
	"testing"

	"github.com/elephra/elephra/v2/src/internal/dbutil"
	"github.com/elephra/elephra/v2/src/internal/dockertestenv"
	"github.com/elephra/elephra/v2/src/internal/errors"
	"github.com/elephra/elephra/v2/src/internal/pachsql"
	"github.com/elephra/elephra/v2/src/internal/pctx"
	"github.com/elephra/elephra/v2/src/internal/require"
)

func TestNestingTransactionsPanics(t *testing.T) {
	ctx := pctx.TestContext(t)
	db := dockertestenv.NewTestDB(t)
	var withTxErr error
	require.YesPanic(t, func() {
		withTxErr = dbutil.WithTx(ctx, db, func(ctx context.Context, _ *pachsql.Tx) error {
			err := dbutil.WithTx(ctx, db, func(_ context.Context, _ *pachsql.Tx) error {
				return nil
			})
			return errors.Wrap(err, "nested WithTx")
		})
	}, "nesting transactions should panic")
	require.NoError(t, withTxErr, "WithTx should not have errored")
}
