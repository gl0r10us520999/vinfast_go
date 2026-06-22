package repository

import (
	"database/sql"
	"vinfast_go/internal/models"
)

type SiteSettingsRepository struct {
	db *sql.DB
}

func NewSiteSettingsRepository(
	db *sql.DB,
) *SiteSettingsRepository {
	return &SiteSettingsRepository{
		db: db,
	}
}
func (r *SiteSettingsRepository) GetSettings() (
	*models.SiteSettings,
	error,
) {
	var settings models.SiteSettings
	err := r.db.QueryRow(`
		SELECT
			id,
			site_name,
			phone,
			email,
			address,
			COALESCE(facebook, ''),
			COALESCE(zalo, ''),
			COALESCE(logo_url, ''),
			updated_at
		FROM site_settings
		WHERE id = 1
	`).Scan(
		&settings.ID,
		&settings.SiteName,
		&settings.Phone,
		&settings.Email,
		&settings.Address,
		&settings.Facebook,
		&settings.Zalo,
		&settings.LogoURL,
		&settings.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &settings, nil
}
func (r *SiteSettingsRepository) UpdateSettings(
	settings *models.SiteSettings,
) error {
	_, err := r.db.Exec(`
		UPDATE site_settings
		SET
			site_name = $1,
			phone = $2,
			email = $3,
			address = $4,
			facebook = $5,
			zalo = $6,
			logo_url = $7,
			updated_at = NOW()
		WHERE id = 1
	`,
		settings.SiteName,
		settings.Phone,
		settings.Email,
		settings.Address,
		settings.Facebook,
		settings.Zalo,
		settings.LogoURL,
	)
	return err
}
