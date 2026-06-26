package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Transaction struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FromAccount primitive.ObjectID `bson:"fromAccount" json:"from_account"`
	ToAccount   primitive.ObjectID `bson:"toAccount" json:"to_account"`
	Amount      float64            `bson:"amount" json:"amount"`
	Status      string             `bson:"status" json:"status"`
	CreatedAt   int64              `bson:"createdAt" json:"created_at"`
}
