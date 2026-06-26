package repository

import(
	"banking-app/database"
	"banking-app/model"
)

func CreateUser(user model.User) error {
	result := database.DB.Create(&user)
	return result.Error
}