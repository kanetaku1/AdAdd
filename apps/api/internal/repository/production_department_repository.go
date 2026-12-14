package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type ProductionDepartmentRepository struct{}

func NewProductionDepartmentRepository() *ProductionDepartmentRepository {
	return &ProductionDepartmentRepository{}
}

func (r *ProductionDepartmentRepository) ListByYear(yearID string) ([]model.ProductionDepartment, error) {
	var list []model.ProductionDepartment
	if err := db.DB.Where("year_id = ?", yearID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ProductionDepartmentRepository) GetByID(id string) (*model.ProductionDepartment, error) {
	var m model.ProductionDepartment
	if err := db.DB.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *ProductionDepartmentRepository) Create(m *model.ProductionDepartment) error {
	return db.DB.Create(m).Error
}

func (r *ProductionDepartmentRepository) Update(m *model.ProductionDepartment) error {
	var existing model.ProductionDepartment
	if err := db.DB.First(&existing, "id = ?", m.ID).Error; err != nil {
		return err
	}
	m.CreatedAt = existing.CreatedAt
	return db.DB.Model(m).Select("Name", "IsActive").Updates(m).Error
}

func (r *ProductionDepartmentRepository) Delete(id string) error {
	return db.DB.Unscoped().Delete(&model.ProductionDepartment{}, "id = ?", id).Error
}
