package repository

import (
	"database/sql"
	"vinfast_go/internal/models"
)

type CarRepository struct {
	db *sql.DB
}

func NewCarRepository(
	db *sql.DB,
) *CarRepository {
	return &CarRepository{
		db: db,
	}
}
func (r *CarRepository) GetActiveCars() (
	[]models.Car,
	error,
) {
	rows, err := r.db.Query(`
SELECT
id,
name,
slug,
category,
COALESCE(short_description, ''),
COALESCE(content, ''),
COALESCE(hero_image, ''),
price_from,
COALESCE(range_km, ''),
COALESCE(power_hp, ''),
COALESCE(seats, 0),
COALESCE(battery_type, ''),
is_active,
created_at,
updated_at
FROM cars
WHERE is_active = true
ORDER BY id
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cars []models.Car
	for rows.Next() {
		var car models.Car
		err := rows.Scan(
			&car.ID,
			&car.Name,
			&car.Slug,
			&car.Category,
			&car.ShortDescription,
			&car.Content,
			&car.HeroImage,
			&car.PriceFrom,
			&car.RangeKM,
			&car.PowerHP,
			&car.Seats,
			&car.BatteryType,
			&car.IsActive,
			&car.CreatedAt,
			&car.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		cars = append(
			cars,
			car,
		)
	}
	return cars, nil
}
func (r *CarRepository) GetBySlug(
	slug string,
) (
	*models.Car,
	error,
) {
	var car models.Car
	err := r.db.QueryRow(`
SELECT
id,
name,
slug,
category,
COALESCE(short_description, ''),
COALESCE(content, ''),
COALESCE(hero_image, ''),
price_from,
COALESCE(range_km, ''),
COALESCE(power_hp, ''),
COALESCE(seats, 0),
COALESCE(battery_type, ''),
is_active,
created_at,
updated_at
FROM cars
WHERE slug = $1
LIMIT 1
`, slug).Scan(
		&car.ID,
		&car.Name,
		&car.Slug,
		&car.Category,
		&car.ShortDescription,
		&car.Content,
		&car.HeroImage,
		&car.PriceFrom,
		&car.RangeKM,
		&car.PowerHP,
		&car.Seats,
		&car.BatteryType,
		&car.IsActive,
		&car.CreatedAt,
		&car.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &car, nil
}
