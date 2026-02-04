package randutil

import "github.com/elephra/elephra/v2/src/internal/uuid"

// UniqueString adds a UUID suffix to 'prefix'. This helps avoid name conflicts
// between tests that share the same Elephra cluster
func UniqueString(prefix string) string {
	return prefix + uuid.NewWithoutDashes()[0:12]
}
