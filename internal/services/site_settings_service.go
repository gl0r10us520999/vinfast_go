package services

import (
	"vinfast_go/internal/models"
	"vinfast_go/internal/repository"
)

type SiteSettingsService struct {
	repo *repository.SiteSettingsRepository
}

func NewSiteSettingsService(
	repo *repository.SiteSettingsRepository,
) *SiteSettingsService {
	return &SiteSettingsService{
		repo: repo,
	}
}
func (s *SiteSettingsService) GetSettings() (
	*models.SiteSettings,
	error,
) {
	return s.repo.GetSettings()
}
func (s *SiteSettingsService) UpdateSettings(
	settings *models.SiteSettings,
) error {
	return s.repo.UpdateSettings(settings)
}
