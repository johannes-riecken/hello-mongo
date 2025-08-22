package repository // <--- In the 'repository' package

import (
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"your_project/store" // <--- Correctly imports the 'store' package
)

// PetDAO holds the dependency for the pet data access layer.
type PetDAO struct {
	collection *mongo.Collection
}

// NewPetDAO is the constructor for our DAO.
func NewPetDAO(db *mongo.Database) *PetDAO {
	return &PetDAO{
		collection: db.Collection(store.CollectionStorePet),
	}
}

// GetPet retrieves a pet from MongoDB.
func (dao *PetDAO) GetPet(ctx context.Context, id string) (*store.Pet, error) {
	filter := bson.M{store.ColumnStorePetId: id}

	result := dao.collection.FindOne(ctx, filter)
	if err := result.Err(); err != nil {
		if err == mongo.ErrNoDocuments {
			// Return the domain-specific error
			return nil, store.ErrStorePetNotExist
		}
		msg := fmt.Sprintf("failed to query store pet, id %s", id)
		log.Printf("%s: %v", msg, err) // Use log.Printf or a structured logger
		return nil, store.ErrQueryStorePetFailed
	}

	var pet store.Pet // <--- Uses the imported store.Pet
	if err := result.Decode(&pet); err != nil {
		log.Printf("failed to decode store pet %s: %v", id, err)
		return nil, err
	}

	return &pet, nil
}
