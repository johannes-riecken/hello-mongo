package store

import "errors"

// Standard application errors.
var (
	ErrStorePetNotExist    = errors.New("store: pet does not exist")
	ErrQueryStorePetFailed = errors.New("store: failed to query pet")
)

// Pet is the domain model.
type Pet struct {
	ID   string `bson:"_id,omitempty"`
	Name string `bson:"name"`
	// ... other fields
}

// You can define constants for database field names here
// to avoid magic strings in the repository.
const (
    CollectionStorePet = "store_pets"
    ColumnStorePetId   = "_id"
)
