package repository

import (
	"raw-query/db"
	"raw-query/model"
)

func CreateAccount(name string, Balance float64) error {
	query := "INSERT INTO accounts (name, balance) VALUES (@p1, @p2)"
	_, err := db.DB.Query(query, name, Balance)
	return err
}

func GetAccount() ([]model.Account, error) {
	rows, err := db.DB.Query("SELECT id, name, balance FROM accounts")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var accounts []model.Account

	for rows.Next() {
		var acc model.Account
		err := rows.Scan(&acc.ID, &acc.Name, &acc.Balance)

		if err != nil {
			return nil, err

		}
		accounts = append(accounts, acc)
	}

	return accounts, nil
}
