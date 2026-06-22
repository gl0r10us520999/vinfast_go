package models

import (
	"fmt"
	"strings"
	"time"
)

func (c Car) FormattedPrice() string {
	price := fmt.Sprintf("%d", c.PriceFrom)
	n := len(price)
	if n <= 3 {
		return price
	}
	var result []string
	for n > 3 {
		result = append(
			[]string{price[n-3:]},
			result...,
		)
		price = price[:n-3]
		n = len(price)
	}
	if len(price) > 0 {
		result = append(
			[]string{price},
			result...,
		)
	}
	return strings.Join(
		result,
		".",
	)
}

type Car struct {
	ID               int            `json:"id"`
	Name             string         `json:"name"`
	Slug             string         `json:"slug"`
	Category         string         `json:"category"`
	ShortDescription string         `json:"short_description"`
	Content          string         `json:"content"`
	HeroImage        string         `json:"hero_image"`
	PriceFrom        int64          `json:"price_from"`
	RangeKM          string         `json:"range_km"`
	PowerHP          string         `json:"power_hp"`
	Seats            int            `json:"seats"`
	BatteryType      string         `json:"battery_type"`
	IsActive         bool           `json:"is_active"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	Highlights       []CarHighlight `json:"-"`
}
type CarHighlight struct {
	Title       string
	Description string
	Icon        string
}
