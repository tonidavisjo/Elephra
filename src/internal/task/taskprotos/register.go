// Package taskprotos needs to be documented.
//
// TODO: document
package taskprotos

import (
	// storage and compaction tasks
	_ "github.com/elephra/elephra/v2/src/server/pfs/server"
	// worker transform tasks
	_ "github.com/elephra/elephra/v2/src/server/worker/pipeline/transform"
	// worker datum tasks
	_ "github.com/elephra/elephra/v2/src/server/worker/datum"
)
