package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"

	"your_project/repository"
	"your_project/store"
)

func TestPetDAO_Integration(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("GetPet", func(mt *mtest.T) {

		mt.Run("Success", func(mt *mtest.T) {
			// Arrange: Prime the mock server with a response for the find command
			expectedPet := &store.Pet{ID: "pet123", Name: "Fido"}

			findResponse := mtest.CreateCursorResponse(1, "test.store_pets", mtest.FirstBatch, bson.D{
				{Key: "_id", Value: "pet123"},
				{Key: "name", Value: "Fido"},
			})
			mt.AddMockResponses(findResponse)

			dao := repository.NewPetDAO(mt.DB)

			// Act
			pet, err := dao.GetPet(context.Background(), "pet123")

			// Assert
			assert.NoError(t, err)
			assert.Equal(t, expectedPet, pet)
		})

		mt.Run("Not Found", func(mt *mtest.T) {
			// Arrange: Prime the mock server to return no documents
			emptyCursorResponse := mtest.CreateCursorResponse(0, "test.store_pets", mtest.FirstBatch)
			mt.AddMockResponses(emptyCursorResponse)

			dao := repository.NewPetDAO(mt.DB)

			// Act
			pet, err := dao.GetPet(context.Background(), "nonexistent")

			// Assert
			assert.Error(t, err)
			assert.Equal(t, store.ErrStorePetNotExist, err)
			assert.Nil(t, pet)
		})
	})
}
