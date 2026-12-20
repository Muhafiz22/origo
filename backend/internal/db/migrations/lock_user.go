package migrations

import (
	"backend/internal/db/collections"

	m "github.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(collections.ConfigureUserCollection, nil)
}
