package services

import (
	"vinfast_go/internal/models"
	"vinfast_go/internal/repository"
)

type LeadService struct {
	repo *repository.LeadRepository
}

func NewLeadService(repo *repository.LeadRepository) *LeadService {
	return &LeadService{repo: repo}
}
func (s *LeadService) CreateLead(lead *models.Lead) error {
	return s.repo.CreateLead(lead)
}
func (s *LeadService) GetAllLeads() ([]*models.Lead, error) {
	return s.repo.GetAllLeads()
}
func (s *LeadService) GetLeadByID(id int) (*models.Lead, error) {
	return s.repo.GetLeadByID(id)
}
func (s *LeadService) DeleteLeadByID(id int) error {
	return s.repo.DeleteLeadByID(id)
}
func (s *LeadService) SearchLeads(keyword string) ([]*models.Lead, error) {
	return s.repo.SearchLeads(keyword)
}
func (s *LeadService) UpdateLead(lead *models.Lead) error {
	return s.repo.UpdateLead(lead)
}
func (s *LeadService) GetLeadsPaginated(
	page int,
	limit int,
	keyword string,
) ([]*models.Lead, int, error) {
	return s.repo.GetLeadsPaginated(
		page,
		limit,
		keyword,
	)
}
func (s *LeadService) CountLeads() (int, error) {
	return s.repo.CountLeads()
}
func (s *LeadService) GetDashboardStats() (
	*models.DashboardStats,
	error,
) {
	return s.repo.GetDashboardStats()
}
func (s *LeadService) GetAllLeadsForExport() (
	[]*models.Lead,
	error,
) {
	return s.repo.GetAllLeadsForExport()
}
