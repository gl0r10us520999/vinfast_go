package main

import (
	"fmt"
	"vinfast_go/internal/database"
	"vinfast_go/internal/handlers"
	"vinfast_go/internal/middleware"
	"vinfast_go/internal/repository"
	"vinfast_go/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Failed to load .env file")
	}
	db, err := database.ConnectPostgreSQL()
	if err != nil {
		panic(err)
	}
	if err := database.RunMigrations(db); err != nil {
		fmt.Printf("MIGRATION ERROR: %+v\n", err)
		panic(err)
	}
	defer db.Close()
	fmt.Println("PostgreSQL Connected!")
	fmt.Println("Migrations Applied!")
	fmt.Println("JWT Secret loaded successfully!")
	// Admin
	adminRepo := repository.NewAdminRepository(db)
	adminService := services.NewAdminService(adminRepo)
	adminHandler := handlers.NewAdminHandler(adminService)
	// Leads
	leadRepo := repository.NewLeadRepository(db)
	leadService := services.NewLeadService(leadRepo)
	leadHandler := handlers.NewLeadHandler(leadService)
	// Site Settings
	settingsRepo := repository.NewSiteSettingsRepository(db)
	settingsService := services.NewSiteSettingsService(settingsRepo)
	settingsHandler := handlers.NewSiteSettingsHandler(settingsService)
	//Car
	carRepo := repository.NewCarRepository(db)
	carService := services.NewCarService(
		carRepo,
	)
	//Article
	articleRepo :=
		repository.NewArticleRepository(
			db,
		)
	articleService :=
		services.NewArticleService(
			articleRepo,
		)
	articleHandler :=
		handlers.NewArticleHandler(
			articleService,
			settingsService,
			carService,
		)
	// Site
	siteHandler := handlers.NewSiteHandler(
		settingsService,
		carService,
	)
	r := gin.Default()
	api := r.Group("/api")
	// Public API
	api.POST("/leads", leadHandler.CreateLead)
	authApi := api.Group("/auth")
	{
		authApi.POST("/login", adminHandler.Login)
		authApi.POST("/logout", adminHandler.Logout)
	}
	// Protected API
	adminApi := api.Group("")
	adminApi.Use(middleware.AuthMiddleware())
	{
		// Leads
		adminApi.GET("/leads", leadHandler.GetLeadsPaginated)
		adminApi.GET("/leads/:id", leadHandler.GetLeadByID)
		adminApi.PUT("/leads/:id", leadHandler.UpdateLead)
		adminApi.DELETE("/leads/:id", leadHandler.DeleteLeadByID)
		adminApi.GET("/dashboard/stats", leadHandler.GetDashboardStats)
		adminApi.GET("/leads/export", leadHandler.ExportExcel)
		// Site Settings
		adminApi.GET("/settings", settingsHandler.GetSettings)
		adminApi.PUT("/settings", settingsHandler.UpdateSettings)
	}
	r.GET(
		"/:slug",
		siteHandler.VehicleDetail,
	)
	r.GET(
		"/tin-tuc",
		articleHandler.NewsList,
	)
	r.GET(
		"/tin-tuc/:slug",
		articleHandler.NewsDetail,
	)
	r.GET(
		"/bang-gia",
		siteHandler.PriceList,
	)
	r.GET("/admin/login", func(c *gin.Context) {
		c.File("./web/admin/login.html")
	})
	admin := r.Group("/admin")
	admin.Use(middleware.AdminPageMiddleware())
	{
		admin.GET("", adminHandler.Dashboard)
		admin.GET(
			"/settings",
			func(c *gin.Context) {
				c.File("./web/admin/settings.html")
			},
		)
		admin.GET("/", adminHandler.Dashboard)
	}
	r.Static(
		"/assets",
		"./web/site/assets",
	)
	r.Static("/admin/assets", "./web/admin/assets")
	r.NoRoute(siteHandler.ServePage)
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}
