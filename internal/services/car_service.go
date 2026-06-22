package services

import (
	"vinfast_go/internal/models"
	"vinfast_go/internal/repository"
)

type CarService struct {
	repo *repository.CarRepository
}

func NewCarService(
	repo *repository.CarRepository,
) *CarService {
	return &CarService{
		repo: repo,
	}
}
func (s *CarService) GetActiveCars() (
	[]models.Car,
	error,
) {
	return s.repo.GetActiveCars()
}
func (s *CarService) GetBySlug(
	slug string,
) (
	*models.Car,
	error,
) {
	return s.repo.GetBySlug(slug)
}
func DefaultHighlights() []models.CarHighlight {
	return []models.CarHighlight{
		{
			Icon:        "⚡",
			Title:       "Tiết kiệm chi phí",
			Description: "Chi phí vận hành thấp hơn xe xăng truyền thống.",
		},
		{
			Icon:        "🔋",
			Title:       "Công nghệ pin hiện đại",
			Description: "Hiệu suất cao và an toàn trong quá trình sử dụng.",
		},
		{
			Icon:        "🛡",
			Title:       "Bảo hành chính hãng",
			Description: "Chính sách bảo hành dài hạn từ VinFast.",
		},
		{
			Icon:        "🌎",
			Title:       "Hệ sinh thái sạc",
			Description: "Mạng lưới trạm sạc rộng khắp toàn quốc.",
		},
	}
}
