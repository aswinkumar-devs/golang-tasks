package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name            string             `bson:"name" json:"name"`
	Email           string             `bson:"email" json:"email"`
	Password        string             `bson:"password" json:"-"`
	AccountType     string             `bson:"account_type" json:"account_type"`
	Balance         float64            `bson:"balance" json:"balance"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at" json:"updated_at"`
	IsActive        bool               `bson:"is_active" json:"is_active"`
	IsDeleted       bool               `bson:"is_deleted" json:"is_deleted"`
	IsMaster        bool               `bson:"is_master" json:"is_master"`
	PasswordHistory []PasswordEntry    `bson:"password_history" json:"-"`
	DocumentPath    string             `bson:"document_path" json:"document_path"`
}

type PasswordEntry struct {
	Password  string    `bson:"password"`
	IsActive  bool      `bson:"is_active"`
	CreatedAt time.Time `bson:"created_at"`
}
