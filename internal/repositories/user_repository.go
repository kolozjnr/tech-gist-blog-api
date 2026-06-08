package repositories

import (
	"database/sql"
	"errors"

	"github.com/kolozjnr/techgistblog/internal/models"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUser(user *models.User) error {
	query := `INSERT INTO users (name, email, phone_number, password) VALUES (?, ?, ?, ?)`
	_, err := r.DB.Exec(query, user.Name, user.Email, user.Phone, user.Password)

	return err
}

//uniqueemailcheck
func (r *UserRepository) EmailExist(email string) (bool, error) {
	var exists bool
	checkQuery := `SELECT 1 FROM users WHERE email = ?`
	err := r.DB.QueryRow(checkQuery, email).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return exists, err
}
func (r *UserRepository) UpdateUser(user *models.User) error {
	query := `UPDATE users SET name = ?, email = ?, phone_number = ? WHERE id = ?`
	_, err := r.DB.Exec(query, user.Name, user.Email, user.Phone, user.ID)
	return err
}
