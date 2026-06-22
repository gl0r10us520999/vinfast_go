package handlers

import (
	"html/template"
	"net/http"

	"vinfast_go/internal/models"
	"vinfast_go/internal/services"

	"github.com/gin-gonic/gin"
)

type SiteHandler struct {
	settingsService *services.SiteSettingsService
	carService      *services.CarService
}

func NewSiteHandler(
	settingsService *services.SiteSettingsService,
	carService *services.CarService,
) *SiteHandler {
	return &SiteHandler{
		settingsService: settingsService,
		carService:      carService,
	}
}

func (h *SiteHandler) BaseData() (
	*models.ViewData,
	error,
) {

	settings, err := h.settingsService.GetSettings()
	if err != nil {
		return nil, err
	}

	cars, err := h.carService.GetActiveCars()
	if err != nil {
		return nil, err
	}

	var passengerCars []models.Car
	var serviceCars []models.Car

	for _, car := range cars {

		switch car.Category {

		case "passenger":
			passengerCars = append(
				passengerCars,
				car,
			)

		case "service":
			serviceCars = append(
				serviceCars,
				car,
			)
		}
	}

	return &models.ViewData{
		Settings:      settings,
		Cars:          cars,
		PassengerCars: passengerCars,
		ServiceCars:   serviceCars,
	}, nil

}

func (h *SiteHandler) ServePage(
	c *gin.Context,
) {

	data, err := h.BaseData()
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	data.Title = data.Settings.SiteName

	tmpl, err := template.ParseFiles(
		"./web/templates/layout.html",
		"./web/templates/home.html",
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
	}

}

func (h *SiteHandler) VehicleDetail(
	c *gin.Context,
) {

	slug := c.Param("slug")

	data, err := h.BaseData()
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	car, err := h.carService.GetBySlug(
		slug,
	)

	if err != nil {
		c.String(
			http.StatusNotFound,
			"Vehicle not found",
		)
		return
	}

	car.Highlights =
		services.DefaultHighlights()

	data.Title = car.Name
	data.Car = car

	tmpl, err := template.ParseFiles(
		"./web/templates/layout.html",
		"./web/templates/vehicle.html",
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
	}

}

func (h *SiteHandler) PriceList(
	c *gin.Context,
) {

	data, err := h.BaseData()
	if err != nil {
		c.String(
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	data.Title = "Bảng giá xe VinFast"

	tmpl, err := template.ParseFiles(
		"./web/templates/layout.html",
		"./web/templates/price-list.html",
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
	}

}
