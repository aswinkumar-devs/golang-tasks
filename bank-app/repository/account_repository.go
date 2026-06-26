package repository

import (
	"bank-app/db"
	"bank-app/model"
	"fmt"
)

// Create \
func CreateAccount(acc *model.Account) error {
	return db.DB.Create(acc).Error
}

// Read all
func GetAllAcounts() ([]model.Account, error) {
	var accounts []model.Account
	err := db.DB.Where("is_active = ?", true).Find(&accounts).Error
	return accounts, err
}

// Read one
func GetAccountByID(id uint) (model.Account, error) {
	var acc model.Account
	err := db.DB.Where("id = ?", id).First(&acc).Error
	return acc, err
}

// Update
func UpdateAccount(id uint, acc model.Account) error {
	result := db.DB.Model(&model.Account{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"name":    acc.Name,
			"email":   acc.Email,
			"balance": acc.Balance,
		})

	fmt.Println("Rows affected:", result.RowsAffected)

	return result.Error
}

// Deactivate
func DeactivateAccount(id uint) error {
	return db.DB.Model(&model.Account{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}
