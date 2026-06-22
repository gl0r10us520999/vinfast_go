package handlers

import (
	"net/http"
	"vinfast_go/internal/models"
	"vinfast_go/internal/services"

	"github.com/gin-gonic/gin"
)

type SiteSettingsHandler struct {
	service *services.SiteSettingsService
}

func NewSiteSettingsHandler(
	service *services.SiteSettingsService,
) *SiteSettingsHandler {
	return &SiteSettingsHandler{
		service: service,
	}
}
func (h *SiteSettingsHandler) GetSettings(
	c *gin.Context,
) {
	settings, err := h.service.GetSettings()
	if err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}
	c.JSON(
		http.StatusOK,
		settings,
	)
}
func (h *SiteSettingsHandler) UpdateSettings(
	c *gin.Context,
) {
	var settings models.SiteSettings
	if err := c.ShouldBindJSON(
		&settings,
	); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}
	if err := h.service.UpdateSettings(
		&settings,
	); err != nil {
		c.JSON(
			http.StatusInternalServerError,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}
	c.JSON(
		http.StatusOK,
		gin.H{
			"message": "updated successfully",
		},
	)
}
