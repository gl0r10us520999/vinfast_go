package models

import "time"

type SiteSettings struct {
	ID        int       `json:"id"`
	SiteName  string    `json:"site_name"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Address   string    `json:"address"`
	Facebook  string    `json:"facebook"`
	Zalo      string    `json:"zalo"`
	LogoURL   string    `json:"logo_url"`
	UpdatedAt time.Time `json:"updated_at"`
}
