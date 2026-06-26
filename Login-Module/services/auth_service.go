package services

import (
	"context"
	"errors"
	"time"

	"Login-Module/config"
	"Login-Module/models"
	"Login-Module/repositories"
	"Login-Module/utils"

	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo repositories.UserRepository
}

func (s *AuthService) Register(name, email, password, accType string, balance float64) error {

	// Check existing user
	existing, err := s.UserRepo.FindByEmail(email)
	if err == nil && existing != nil {
		return errors.New("user already exists")
	}

	// Count users → for master account
	count, err := config.DB.Collection("users").CountDocuments(context.Background(), bson.M{})
	if err != nil {
		return err
	}

	isMaster := false
	if count == 0 {
		isMaster = true // first user becomes master
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}

	// Create user
	user := models.User{
		Name:        name,
		Email:       email,
		Password:    string(hashedPassword),
		AccountType: accType,
		Balance:     balance,

		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),

		IsActive:  true,
		IsDeleted: false,
		IsMaster:  isMaster,

		PasswordHistory: []models.PasswordEntry{
			{
				Password:  string(hashedPassword),
				IsActive:  true,
				CreatedAt: time.Now(),
			},
		},
	}

	return s.UserRepo.CreateUser(user)
}

func (s *AuthService) Login(email, password string) (string, error) {

	user, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Check only deleted
	if user.IsDeleted {
		return "", errors.New("account deleted")
	}

	// Compare password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Generate JWT
	token, err := utils.GenerateJWT(user.Email)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *AuthService) ResetPassword(email, newPassword string) error {

	// Check OTP verified
	otpRepo := repositories.OTPRepository{}
	record, err := otpRepo.FindByEmail(email)
	if err != nil || !record.Verified {
		return errors.New("OTP not verified")
	}

	// Get user
	user, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return err
	}

	//  Prevent reuse of old passwords
	for _, p := range user.PasswordHistory {
		err := bcrypt.CompareHashAndPassword([]byte(p.Password), []byte(newPassword))
		if err == nil {
			return errors.New("cannot reuse old password")
		}
	}

	// Hash new password
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), 12)
	if err != nil {
		return err
	}

	//  Deactivate all old passwords
	for i := range user.PasswordHistory {
		user.PasswordHistory[i].IsActive = false
	}

	//  Add new active password
	newEntry := models.PasswordEntry{
		Password:  string(hashed),
		IsActive:  true,
		CreatedAt: time.Now(),
	}

	user.PasswordHistory = append(user.PasswordHistory, newEntry)

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = collection.UpdateOne(ctx,
		bson.M{"email": email},
		bson.M{
			"$set": bson.M{
				"password":         string(hashed),
				"password_history": user.PasswordHistory,
				"updated_at":       time.Now(),
			},
		},
	)

	return err
}
