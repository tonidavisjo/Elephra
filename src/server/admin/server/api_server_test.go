package server

import (
	"testing"

	"github.com/elephra/elephra/v2/src/admin"
	"github.com/elephra/elephra/v2/src/pfs"
	"github.com/elephra/elephra/v2/src/version"

	"github.com/elephra/elephra/v2/src/internal/pctx"
	"github.com/elephra/elephra/v2/src/internal/require"
)

func TestInspectCluster(t *testing.T) {
	var a apiServer
	_, err := a.InspectCluster(pctx.TestContext(t), &admin.InspectClusterRequest{
		ClientVersion:  version.Version,
		CurrentProject: &pfs.Project{Name: "#<does-not-exist>"},
	})
	require.NoError(t, err, "InspectCluster must not err")
}
