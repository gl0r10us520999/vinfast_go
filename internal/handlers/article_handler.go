package handlers

import (
	"html/template"
	"net/http"
	"vinfast_go/internal/services"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	articleService  *services.ArticleService
	settingsService *services.SiteSettingsService
	carService      *services.CarService
}

func NewArticleHandler(
	articleService *services.ArticleService,
	settingsService *services.SiteSettingsService,
	carService *services.CarService,
) *ArticleHandler {
	return &ArticleHandler{
		articleService:  articleService,
		settingsService: settingsService,
		carService:      carService,
	}
}
func (h *ArticleHandler) NewsList(
	c *gin.Context,
) {
	settings, err :=
		h.settingsService.GetSettings()
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}
	cars, err :=
		h.carService.GetActiveCars()
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}
	articles, err :=
		h.articleService.GetPublishedArticles()
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}
	tmpl, err := template.ParseFiles(
		"./web/templates/layout.html",
		"./web/templates/news.html",
		"./web/templates/partials/header.html",
		"./web/templates/partials/footer.html",
		"./web/templates/partials/popup.html",
	)
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}
	data := gin.H{
		"Title":    "Tin tức",
		"Settings": settings,
		"Cars":     cars,
		"Articles": articles,
	}
	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(
		c.Writer,
		"base",
		data,
	)
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}
}
func (h *ArticleHandler) NewsDetail(
	c *gin.Context,
) {
	slug := c.Param("slug")
	settings, _ :=
		h.settingsService.GetSettings()
	cars, _ :=
		h.carService.GetActiveCars()
	article, err :=
		h.articleService.GetBySlug(slug)
	if err != nil {
		c.String(
			http.StatusNotFound,
			"Article not found",
		)
		return
	}
	latestArticles, _ :=
		h.articleService.GetLatestArticles(3)
	tmpl, err := template.ParseFiles(
		"./web/templates/layout.html",
		"./web/templates/article-detail.html",
		"./web/templates/partials/header.html",
		"./web/templates/partials/footer.html",
		"./web/templates/partials/popup.html",
	)
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}
	data := gin.H{
		"Title":          article.Title,
		"Settings":       settings,
		"Cars":           cars,
		"Article":        article,
		"LatestArticles": latestArticles,
	}
	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(
		c.Writer,
		"base",
		data,
	)
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}
}
