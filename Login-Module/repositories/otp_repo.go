package repositories

import (
	"context"
	"time"

	"Login-Module/config"
	"Login-Module/models"

	"go.mongodb.org/mongo-driver/bson"
)

type OTPRepository struct{}

func (r *OTPRepository) SaveOTP(otp models.OTP) error {

	collection := config.DB.Collection("otp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// delete old OTP
	collection.DeleteMany(ctx, bson.M{"email": otp.Email})

	_, err := collection.InsertOne(ctx, otp)
	return err
}

func (r *OTPRepository) FindByEmail(email string) (*models.OTP, error) {

	collection := config.DB.Collection("otp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var otp models.OTP

	err := collection.FindOne(ctx, bson.M{"email": email}).Decode(&otp)
	if err != nil {
		return nil, err
	}

	return &otp, nil
}

func (r *OTPRepository) MarkVerified(email string) {
	collection := config.DB.Collection("otp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection.UpdateOne(ctx,
		bson.M{"email": email},
		bson.M{"$set": bson.M{"verified": true}},
	)
}
