package services

import (
	"context"
	"errors"
	"time"

	"Login-Module/config"
	"Login-Module/models"
	"Login-Module/repositories"

	"go.mongodb.org/mongo-driver/bson"
	// "go.mongodb.org/mongo-driver/mongo"
)

type TransactionService struct {
	UserRepo repositories.UserRepository
	TxRepo   repositories.TransactionRepository
}

func (s *TransactionService) Transfer(fromEmail, toEmail string, amount float64) error {

	// Fetch sender
	fromUser, err := s.UserRepo.FindByEmail(fromEmail)
	if err != nil {
		return errors.New("sender not found")
	}

	// Fetch receiver
	toUser, err := s.UserRepo.FindByEmail(toEmail)
	if err != nil {
		return errors.New("receiver not found")
	}

	// ===== VALIDATIONS =====

	if fromUser.Email == toEmail {
		return errors.New("cannot transfer to same account")
	}

	if !fromUser.IsActive || fromUser.IsDeleted {
		return errors.New("sender inactive")
	}

	if !toUser.IsActive || toUser.IsDeleted {
		return errors.New("receiver inactive")
	}

	if fromUser.Balance < amount {
		return errors.New("insufficient balance")
	}

	collection := config.DB.Collection("users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ===== DEBIT =====
	_, err = collection.UpdateOne(ctx,
		bson.M{"email": fromEmail},
		bson.M{"$inc": bson.M{"balance": -amount}},
	)
	if err != nil {
		return err
	}

	// ===== CREDIT =====
	_, err = collection.UpdateOne(ctx,
		bson.M{"email": toEmail},
		bson.M{"$inc": bson.M{"balance": amount}},
	)
	if err != nil {
		return err
	}

	// ===== SAVE TRANSACTION =====
	tx := models.Transaction{
		FromAccount: fromUser.ID,
		ToAccount:   toUser.ID,
		Amount:      amount,
		Status:      "success",
		CreatedAt:   time.Now().Unix(),
	}

	err = s.TxRepo.Create(tx)
	if err != nil {
		return err
	}

	return nil
}
