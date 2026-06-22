package repository

import (
	"database/sql"
	"vinfast_go/internal/models"
)

type AdminRepository struct {
	db *sql.DB
}

func NewAdminRepository(db *sql.DB) *AdminRepository {
	return &AdminRepository{db: db}
}
func (r *AdminRepository) GetAdminByUsername(username string) (*models.Admin, error) {
	var admin models.Admin
	err := r.db.QueryRow(`SELECT id, username, password_hash, created_at FROM admins WHERE username = $1`, username).
		Scan(&admin.ID, &admin.Username, &admin.PasswordHash, &admin.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &admin, nil
}
