package service

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
)

type ProductionDepartmentService struct {
	repo *repository.ProductionDepartmentRepository
}

func NewProductionDepartmentService() *ProductionDepartmentService {
	return &ProductionDepartmentService{repo: repository.NewProductionDepartmentRepository()}
}

func (s *ProductionDepartmentService) ListByYear(yearID string) ([]model.ProductionDepartment, error) {
	return s.repo.ListByYear(yearID)
}

func (s *ProductionDepartmentService) GetByID(id string) (*model.ProductionDepartment, error) {
	return s.repo.GetByID(id)
}

func (s *ProductionDepartmentService) Create(m *model.ProductionDepartment) error {
	return s.repo.Create(m)
}

func (s *ProductionDepartmentService) Update(m *model.ProductionDepartment) error {
	return s.repo.Update(m)
}

func (s *ProductionDepartmentService) Delete(id string) error {
	return s.repo.Delete(id)
}
