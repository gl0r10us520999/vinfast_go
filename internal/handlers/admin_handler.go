package handlers

import (
	"vinfast_go/internal/models"
	"vinfast_go/internal/services"
	"vinfast_go/internal/utils"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	service *services.AdminService
}

func NewAdminHandler(service *services.AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}
func (h *AdminHandler) Dashboard(c *gin.Context) {
	c.File("./web/admin/index.html")
}
func (h *AdminHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": err.Error(),
		})
		return
	}
	admin, err := h.service.Login(
		req.Username,
		req.Password,
	)
	if err != nil {
		c.JSON(401, gin.H{
			"error": "invalid credentials",
		})
		return
	}
	token, err := utils.GenerateJWTToken(
		admin.ID,
		admin.Username,
	)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "failed to generate token",
		})
		return
	}
	c.SetCookie(
		"admin_token",
		token,
		86400, // 24h
		"/",
		"",
		false,
		true, // HttpOnly
	)
	c.JSON(200, gin.H{
		"message": "login successful",
	})
}
func (h *AdminHandler) Logout(c *gin.Context) {
	c.SetCookie(
		"admin_token",
		"",
		-1, // Expire immediately
		"/",
		"",
		false,
		true, // HttpOnly
	)
	c.JSON(200, gin.H{
		"message": "logout successful",
	})
}
