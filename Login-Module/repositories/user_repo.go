package repositories

import (
	"context"
	"time"

	"Login-Module/config"
	"Login-Module/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserRepository struct{}

func (r *UserRepository) CreateUser(user models.User) error {

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, user)
	return err
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User

	err := collection.FindOne(ctx, bson.M{
		"email":      email,
		"is_deleted": false,
	}).Decode(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) SoftDelete(email string) error {
	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.UpdateOne(ctx,
		bson.M{"email": email},
		bson.M{"$set": bson.M{
			"is_deleted": true,
			"is_active":  false,
			"updated_at": time.Now(),
		}},
	)

	return err
}

func (r *UserRepository) SoftDeleteByEmail(email string) error {

	collection := config.DB.Collection("users")

	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"email": email},
		bson.M{
			"$set": bson.M{
				"is_deleted": true,
				"is_active":  false,
				"updated_at": time.Now(),
			},
		},
	)

	return err
}

func (r *UserRepository) Deactivate(email string) error {
	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.UpdateOne(ctx,
		bson.M{"email": email},
		bson.M{"$set": bson.M{
			"is_active":  false,
			"updated_at": time.Now(),
		}},
	)

	return err
}

func (r *UserRepository) IsMaster(email string) (bool, error) {

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User

	err := collection.FindOne(ctx, bson.M{
		"email":      email,
		"is_deleted": false,
	}).Decode(&user)

	if err != nil {
		return false, err
	}

	return user.IsMaster, nil
}

func (r *UserRepository) GetAllUsers(limit, skip int64, active *bool) ([]models.User, error) {

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{
		"is_deleted": false,
	}

	// Optional filter
	if active != nil {
		filter["is_active"] = *active
	}

	opts := options.Find().
		SetLimit(limit).
		SetSkip(skip).
		SetSort(bson.M{"created_at": -1}) // Ensure lowercase matches model BSON tag

	cursor, err := collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	var users []models.User
	err = cursor.All(ctx, &users)

	return users, err
}

func (r *UserRepository) UpdateAccountType(email, accountType string) error {

	_, err := config.DB.Collection("users").UpdateOne(
		context.Background(),
		bson.M{"email": email},
		bson.M{"$set": bson.M{"account_type": accountType}},
	)

	return err
}

func (r *UserRepository) UpdatePassword(email, password string) error {

	_, err := config.DB.Collection("users").UpdateOne(
		context.Background(),
		bson.M{"email": email},
		bson.M{"$set": bson.M{"password": password}},
	)

	return err
}

func (r *UserRepository) UpdateDocumentPath(email, path string) error {

	_, err := config.DB.Collection("users").UpdateOne(
		context.Background(),
		bson.M{"email": email},
		bson.M{
			"$set": bson.M{
				"document_path": path,
			},
		},
	)

	return err
}