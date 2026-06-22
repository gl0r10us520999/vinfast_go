package models

import (
	"html/template"
	"time"
)

type Article struct {
	ID          int
	Title       string
	Slug        string
	Excerpt     string
	Content     string
	ContentHTML template.HTML
	Thumbnail   string
	Published   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
