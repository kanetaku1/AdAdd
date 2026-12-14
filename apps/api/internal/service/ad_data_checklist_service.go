package service

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
)

type AdDataChecklistService struct {
	repo *repository.AdDataChecklistRepository
}

func NewAdDataChecklistService() *AdDataChecklistService {
	return &AdDataChecklistService{repo: repository.NewAdDataChecklistRepository()}
}

func (s *AdDataChecklistService) ListByYear(yearID string) ([]model.AdDataChecklist, error) {
	return s.repo.ListByYear(yearID)
}

func (s *AdDataChecklistService) GetByID(id string) (*model.AdDataChecklist, error) {
	return s.repo.GetByID(id)
}

func (s *AdDataChecklistService) Create(m *model.AdDataChecklist) error {
	return s.repo.Create(m)
}

func (s *AdDataChecklistService) Update(m *model.AdDataChecklist) error {
	return s.repo.Update(m)
}

func (s *AdDataChecklistService) Delete(id string) error {
	return s.repo.Delete(id)
}
