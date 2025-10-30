package auction

import (
	"context"
	"fullcycle-auction_go/configuration/logger"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/internal_error"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}
type AuctionRepository struct {
	Collection *mongo.Collection
}

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection: database.Collection("auctions"),
	}
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {
	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}
	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	go ar.autoCloseAuction(auctionEntity.Id, auctionEntity.Timestamp)

	return nil
}

func (ar *AuctionRepository) UpdateAuction(
	ctx context.Context,
	id string,
	status auction_entity.AuctionStatus) *internal_error.InternalError {
	filter := bson.M{"_id": id}
	update := bson.M{"$set": bson.M{"status": status}}

	_, err := ar.Collection.UpdateOne(ctx, filter, update)
	if err != nil {
		logger.Error("Error trying to update auction", err)
		return internal_error.NewInternalServerError("Error trying to update auction")
	}

	return nil
}

func (ar *AuctionRepository) autoCloseAuction(auctionId string, timestamp time.Time) {
	duration := getAuctionDuration()
	endTime := timestamp.Add(duration)
	waitDuration := time.Until(endTime)

	if waitDuration > 0 {
		logger.Info("Auction " + auctionId + " will be automatically closed in " + waitDuration.String())
		time.Sleep(waitDuration)
	}

	ctx := context.Background()
	err := ar.UpdateAuction(ctx, auctionId, auction_entity.Completed)
	if err != nil {
		logger.Error("Error trying to auto-close auction "+auctionId, err)
		return
	}

	logger.Info("Auction " + auctionId + " was automatically closed")
}

func getAuctionDuration() time.Duration {
	auctionDuration := os.Getenv("AUCTION_DURATION")
	duration, err := time.ParseDuration(auctionDuration)
	if err != nil {
		logger.Info("AUCTION_DURATION not set or invalid, using default: 5 minutes")
		return time.Minute * 5
	}

	return duration
}
