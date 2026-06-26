package repository

import (
	"bank-task/config"
	"bank-task/model"
)

func CreateAccount(acc *model.Data) error {
	return config.DB.Create(acc).Error
}

func GetAccounts(filterType string, limit int, offset int, sort string) ([]model.Data, int64, error) {

	var data []model.Data
	var total int64

	query := "SELECT * FROM data WHERE 1=1"
	countQuery := "SELECT COUNT(*) FROM data WHERE 1=1"

	args := []interface{}{}

	// Filter
	if filterType != "" {
		query += " AND type = ?"
		countQuery += " AND type = ?"
		args = append(args, filterType)
	}

	// Safe Sorting
	allowedSorts := map[string]bool{
		"id asc":       true,
		"id desc":      true,
		"balance asc":  true,
		"balance desc": true,
	}

	if !allowedSorts[sort] {
		sort = "id DESC"
	}

	query += " ORDER BY " + sort

	// Pagination
	query += " OFFSET ? ROWS FETCH NEXT ? ROWS ONLY"
	args = append(args, offset, limit)

	// Execute main query
	err := config.DB.Raw(query, args...).Scan(&data).Error
	if err != nil {
		return nil, 0, err
	}

	// Safe args for count
	countArgs := args
	if len(args) >= 2 {
		countArgs = args[:len(args)-2]
	}

	// Execute count query
	countErr := config.DB.Raw(countQuery, countArgs...).Scan(&total).Error
	if countErr != nil {
		return nil, 0, countErr
	}

	return data, total, nil
}


