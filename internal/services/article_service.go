package services

import (
	"vinfast_go/internal/models"
	"vinfast_go/internal/repository"
)

type ArticleService struct {
	repo *repository.ArticleRepository
}

func NewArticleService(
	repo *repository.ArticleRepository,
) *ArticleService {
	return &ArticleService{
		repo: repo,
	}
}
func (s *ArticleService) GetPublishedArticles() (
	[]models.Article,
	error,
) {
	return s.repo.GetPublishedArticles()
}
func (s *ArticleService) GetBySlug(
	slug string,
) (
	*models.Article,
	error,
) {
	return s.repo.GetBySlug(slug)
}
func (s *ArticleService) GetLatestArticles(
	limit int,
) (
	[]models.Article,
	error,
) {
	return s.repo.GetLatestArticles(limit)
}
