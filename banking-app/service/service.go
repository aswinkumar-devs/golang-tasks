package service

import(
	"banking-app/model"
	"banking-app/repository"
	"errors"
)

func RegisterUser(user model.User) error {
	if user.Name=="" || user.Email=="" || user.Password=="" {
		return errors.New("All fields are required")
	}

	if len(user.Name)<3 {
		return errors.New("Enter valid name")
	}

	if len(user.Password)<6 {
		return errors.New("password must be atleast 6 characters")
	}
	err := repository.CreateUser(user)

	if err!= nil {
		return err
	}
	return nil
}