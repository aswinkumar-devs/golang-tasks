package model

type Account struct {
	ID       int     `json:"id" gorm:"primaryKey"`
	Name     string  `json:"name" validate:"required"`
	Email    string  `json:"email" gorm:"unique" validate:"required,email"`
	Balance  float64 `json:"balance" validate:"gte=0"`
	IsActive bool    `json:"is_active" gorm:"default:true"`
}
