package service

import (
	"bank-app/model"
	"bank-app/repository"
)

// Create
func CreateAccount(acc *model.Account) error {
	return repository.CreateAccount(acc)
}

// Read all
func GetAccounts() ([]model.Account, error) {
	return repository.GetAllAcounts()
}

// Read one
func GetAccountByID(id uint) (model.Account, error) {
	return repository.GetAccountByID(id)
}

// Update
func UpdateAccount(id uint, acc model.Account) error {
	return repository.UpdateAccount(id, acc)
}

// Deactivate
func DeactivateAccount(id uint) error {
	return repository.DeactivateAccount(id)
}
