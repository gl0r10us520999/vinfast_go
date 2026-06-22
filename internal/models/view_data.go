package models

type ViewData struct {
	Title string

	Settings *SiteSettings

	Cars          []Car
	PassengerCars []Car
	ServiceCars   []Car

	Car *Car
}
