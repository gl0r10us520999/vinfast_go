package repository

import (
	"database/sql"
	"html/template"
	"vinfast_go/internal/models"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(
	db *sql.DB,
) *ArticleRepository {
	return &ArticleRepository{
		db: db,
	}
}
func (r *ArticleRepository) GetPublishedArticles() (
	[]models.Article,
	error,
) {
	rows, err := r.db.Query(`
SELECT
	id,
	title,
	slug,
	COALESCE(excerpt,''),
	COALESCE(content,''),
	COALESCE(thumbnail,''),
	published,
	created_at,
	updated_at
FROM articles
WHERE published = true
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var articles []models.Article
	for rows.Next() {
		var article models.Article
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Slug,
			&article.Excerpt,
			&article.Content,
			&article.Thumbnail,
			&article.Published,
			&article.CreatedAt,
			&article.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		article.ContentHTML =
			template.HTML(article.Content)
		articles = append(
			articles,
			article,
		)
	}
	return articles, nil
}
func (r *ArticleRepository) GetBySlug(
	slug string,
) (
	*models.Article,
	error,
) {
	var article models.Article
	err := r.db.QueryRow(`
SELECT
	id,
	title,
	slug,
	COALESCE(excerpt,''),
	COALESCE(content,''),
	COALESCE(thumbnail,''),
	published,
	created_at,
	updated_at
FROM articles
WHERE slug = $1
AND published = true
LIMIT 1
`, slug).Scan(
		&article.ID,
		&article.Title,
		&article.Slug,
		&article.Excerpt,
		&article.Content,
		&article.Thumbnail,
		&article.Published,
		&article.CreatedAt,
		&article.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	article.ContentHTML =
		template.HTML(article.Content)
	return &article, nil
}
func (r *ArticleRepository) GetLatestArticles(
	limit int,
) (
	[]models.Article,
	error,
) {
	rows, err := r.db.Query(`
SELECT
	id,
	title,
	slug,
	COALESCE(excerpt,''),
	COALESCE(content,''),
	COALESCE(thumbnail,''),
	published,
	created_at,
	updated_at
FROM articles
WHERE published = true
ORDER BY created_at DESC
LIMIT $1
`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var articles []models.Article
	for rows.Next() {
		var article models.Article
		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Slug,
			&article.Excerpt,
			&article.Content,
			&article.Thumbnail,
			&article.Published,
			&article.CreatedAt,
			&article.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		article.ContentHTML =
			template.HTML(article.Content)
		articles = append(
			articles,
			article,
		)
	}
	return articles, nil
}
