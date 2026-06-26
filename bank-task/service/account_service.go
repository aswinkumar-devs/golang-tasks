package service

import (
	"bank-task/model"
	"bank-task/repository"
	"errors"
	"log"
	"regexp"
	"strings"
)

func CreateAccount(acc *model.Data) error {

	acc.Name = strings.TrimSpace(acc.Name)

	// Correct validation
	if acc.Name == "" || len(acc.Name) < 3 {
		return errors.New("name must be at least 3 characters")
	}

	nameRegex := regexp.MustCompile(`^[a-zA-Z ]+$`)
	if !nameRegex.MatchString(acc.Name) {
		return errors.New("name must contain only letters")
	}

	if acc.Type != "savings" && acc.Type != "current" {
		return errors.New("invalid account type")
	}

	if acc.Balance <= 0 {
		return errors.New("balance must be greater than 0")
	}

	return repository.CreateAccount(acc)
}

func GetAccounts(filterType string, limit int, offset int, sort string) ([]model.Data, int64, error) {

	log.Printf(" Service: Fetching accounts | Offset=%d | Limit=%d | Filter=%s | Sort=%s",
		offset, limit, filterType, sort)

	return repository.GetAccounts(filterType, limit, offset, sort)
}
