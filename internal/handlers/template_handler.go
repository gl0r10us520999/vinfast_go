package handlers

import (
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TemplateHandler struct {
	templates *template.Template
}

func NewTemplateHandler() *TemplateHandler {
	tmpl := template.Must(
		template.ParseGlob(
			"./web/templates/**/*.html",
		),
	)
	return &TemplateHandler{
		templates: tmpl,
	}
}
func (h *TemplateHandler) Home(
	c *gin.Context,
) {
	data := gin.H{
		"Title": "VinFast Hà Nội",
	}
	c.Status(http.StatusOK)
	h.templates.ExecuteTemplate(
		c.Writer,
		"base",
		data,
	)
}
