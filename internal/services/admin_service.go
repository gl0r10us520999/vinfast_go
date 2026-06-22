package services

import (
	"errors"
	"vinfast_go/internal/models"
	"vinfast_go/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	repo *repository.AdminRepository
}

func NewAdminService(repo *repository.AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}
func (s *AdminService) Login(username, password string) (*models.Admin, error) {
	admin, err := s.repo.GetAdminByUsername(username)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	err = bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid credentials")
	}
	return admin, nil
}
