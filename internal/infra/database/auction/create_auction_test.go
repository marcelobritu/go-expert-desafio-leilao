package auction

import (
	"context"
	"fullcycle-auction_go/configuration/database/mongodb"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
)

func TestAutoCloseAuction(t *testing.T) {
	ctx := context.Background()

	_ = godotenv.Load("../../../../cmd/auction/.env")
	os.Setenv("AUCTION_DURATION", "3s")

	databaseConnection, err := mongodb.NewMongoDBConnection(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, databaseConnection)

	auctionRepository := NewAuctionRepository(databaseConnection)

	auction, internalErr := auction_entity.CreateAuction(
		"Test Product",
		"Electronics",
		"Test auction for automatic closing",
		auction_entity.New,
	)
	assert.Nil(t, internalErr)
	assert.NotNil(t, auction)

	internalErr = auctionRepository.CreateAuction(ctx, auction)
	assert.Nil(t, internalErr)

	auctionFromDB, internalErr := auctionRepository.FindAuctionById(ctx, auction.Id)
	assert.Nil(t, internalErr)
	assert.Equal(t, auction_entity.Active, auctionFromDB.Status)

	time.Sleep(4 * time.Second)

	auctionFromDB, internalErr = auctionRepository.FindAuctionById(ctx, auction.Id)
	assert.Nil(t, internalErr)
	assert.Equal(t, auction_entity.Completed, auctionFromDB.Status)

	filter := bson.M{"_id": auction.Id}
	_, _ = auctionRepository.Collection.DeleteOne(ctx, filter)
}

func TestAutoCloseMultipleAuctions(t *testing.T) {
	ctx := context.Background()

	_ = godotenv.Load("../../../../cmd/auction/.env")
	os.Setenv("AUCTION_DURATION", "2s")

	databaseConnection, err := mongodb.NewMongoDBConnection(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, databaseConnection)

	auctionRepository := NewAuctionRepository(databaseConnection)

	auctionIds := []string{}
	for i := 1; i <= 3; i++ {
		auction, internalErr := auction_entity.CreateAuction(
			"Test Product "+string(rune(i)),
			"Electronics",
			"Test auction for automatic closing",
			auction_entity.New,
		)
		assert.Nil(t, internalErr)
		assert.NotNil(t, auction)

		internalErr = auctionRepository.CreateAuction(ctx, auction)
		assert.Nil(t, internalErr)
		auctionIds = append(auctionIds, auction.Id)
	}

	for _, auctionId := range auctionIds {
		auctionFromDB, internalErr := auctionRepository.FindAuctionById(ctx, auctionId)
		assert.Nil(t, internalErr)
		assert.Equal(t, auction_entity.Active, auctionFromDB.Status)
	}

	time.Sleep(3 * time.Second)

	for _, auctionId := range auctionIds {
		auctionFromDB, internalErr := auctionRepository.FindAuctionById(ctx, auctionId)
		assert.Nil(t, internalErr)
		assert.Equal(t, auction_entity.Completed, auctionFromDB.Status)

		filter := bson.M{"_id": auctionId}
		_, _ = auctionRepository.Collection.DeleteOne(ctx, filter)
	}
}

func TestGetAuctionDuration(t *testing.T) {
	os.Setenv("AUCTION_DURATION", "10m")
	duration := getAuctionDuration()
	assert.Equal(t, 10*time.Minute, duration)

	os.Setenv("AUCTION_DURATION", "invalid")
	duration = getAuctionDuration()
	assert.Equal(t, 5*time.Minute, duration)

	os.Setenv("AUCTION_DURATION", "")
	duration = getAuctionDuration()
	assert.Equal(t, 5*time.Minute, duration)
}

