package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type SponsorshipMenuMasterRepository struct{}

func NewSponsorshipMenuMasterRepository() *SponsorshipMenuMasterRepository {
	return &SponsorshipMenuMasterRepository{}
}

func (r *SponsorshipMenuMasterRepository) List() ([]model.SponsorshipMenuMaster, error) {
	var list []model.SponsorshipMenuMaster
	if err := db.DB.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SponsorshipMenuMasterRepository) GetByID(id string) (*model.SponsorshipMenuMaster, error) {
	var m model.SponsorshipMenuMaster
	if err := db.DB.First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *SponsorshipMenuMasterRepository) Create(m *model.SponsorshipMenuMaster) error {
	return db.DB.Create(m).Error
}

func (r *SponsorshipMenuMasterRepository) Update(m *model.SponsorshipMenuMaster) error {
	var existing model.SponsorshipMenuMaster
	if err := db.DB.First(&existing, "id = ?", m.ID).Error; err != nil {
		return err
	}
	m.CreatedAt = existing.CreatedAt
	return db.DB.Model(m).Select(
		"Name",
		"DefaultPrice",
		"RequiresSubmission",
		"MaxQuantity",
	).Updates(m).Error
}

func (r *SponsorshipMenuMasterRepository) Delete(id string) error {
	return db.DB.Unscoped().Delete(&model.SponsorshipMenuMaster{}, "id = ?", id).Error
}
