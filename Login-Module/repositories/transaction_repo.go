package repositories

import (
	"context"
	"time"

	"Login-Module/config"

	"Login-Module/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type TransactionRepository struct{}

func (r *TransactionRepository) Create(tx models.Transaction) error {

	collection := config.DB.Collection("transactions")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, tx)
	return err
}

func (r *TransactionRepository) CreateWithSession(ctx mongo.SessionContext, tx models.Transaction) error {

	collection := config.DB.Collection("transactions")

	_, err := collection.InsertOne(ctx, tx)
	return err
}

func (r *TransactionRepository) GetByUser(userID primitive.ObjectID, limit, skip int64) ([]models.Transaction, error) {

	collection := config.DB.Collection("transactions")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{
		"$or": []bson.M{
			{"fromAccount": userID},
			{"toAccount": userID},
		},
	}

	opts := options.Find().
		SetLimit(limit).
		SetSkip(skip).
		SetSort(bson.M{"createdAt": -1})

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	var transactions []models.Transaction
	err = cursor.All(ctx, &transactions)

	return transactions, err
}

func (r *TransactionRepository) GetPaginated(email string, limit, skip int) ([]models.Transaction, error) {

	var transactions []models.Transaction

	userRepo := UserRepository{}
	user, err := userRepo.FindByEmail(email)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"$or": []bson.M{
			{"fromAccount": user.ID},
			{"toAccount": user.ID},
		},
	}

	cursor, err := config.DB.Collection("transactions").Find(
		context.Background(),
		filter,
		options.Find().
			SetLimit(int64(limit)).
			SetSkip(int64(skip)).
			SetSort(bson.M{"createdAt": -1}),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	for cursor.Next(context.Background()) {
		var tx models.Transaction
		if err := cursor.Decode(&tx); err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}
