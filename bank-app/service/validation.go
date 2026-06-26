package service

import "github.com/go-playground/validator/v10"

var validate = validator.New()

func ValidateAccount(acc interface{}) error {
	return validate.Struct(acc)
}
