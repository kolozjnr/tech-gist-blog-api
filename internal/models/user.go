package models

type User struct {
	ID       int64  `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	Email    string `json:"email" db:"email"`
	Phone    string `json:"phone_number" db:"phone_number"`
	Password string `json:"password" db:"password"`
}
