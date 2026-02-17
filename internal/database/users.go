package database

import (
	"database/sql"
	"forum/internal/models"
)

func GetUserByID(id int) (*models.User, error) {
	var user models.User
	err := DB.QueryRow("SELECT id, email, username FROM users WHERE id = ?", id).Scan(&user.ID, &user.Email, &user.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
