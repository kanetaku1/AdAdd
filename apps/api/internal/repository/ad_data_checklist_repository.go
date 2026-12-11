package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type AdDataChecklistRepository struct{}

func NewAdDataChecklistRepository() *AdDataChecklistRepository {
	return &AdDataChecklistRepository{}
}

func (r *AdDataChecklistRepository) ListByYear(yearID string) ([]model.AdDataChecklist, error) {
	var list []model.AdDataChecklist
	if err := db.DB.Where("year_id = ?", yearID).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *AdDataChecklistRepository) GetByID(id string) (*model.AdDataChecklist, error) {
	var m model.AdDataChecklist
	if err := db.DB.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *AdDataChecklistRepository) Create(m *model.AdDataChecklist) error {
	return db.DB.Create(m).Error
}

func (r *AdDataChecklistRepository) Update(m *model.AdDataChecklist) error {
	var existing model.AdDataChecklist
	if err := db.DB.First(&existing, "id = ?", m.ID).Error; err != nil {
		return err
	}
	m.CreatedAt = existing.CreatedAt
	return db.DB.Model(m).Select("Code", "Label", "Description", "IsActive").Updates(m).Error
}

func (r *AdDataChecklistRepository) Delete(id string) error {
	return db.DB.Unscoped().Delete(&model.AdDataChecklist{}, "id = ?", id).Error
}
