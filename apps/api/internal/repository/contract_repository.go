package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"gorm.io/gorm"
)

type ConfirmedSponsorshipRepository struct{}

func NewConfirmedSponsorshipRepository() *ConfirmedSponsorshipRepository { return &ConfirmedSponsorshipRepository{} }

func (r *ConfirmedSponsorshipRepository) GetByID(id string) (*model.ConfirmedSponsorship, error) {
	var c model.ConfirmedSponsorship
	if db.DB == nil {
		return nil, gorm.ErrRecordNotFound
	}
	if err := db.DB.First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ConfirmedSponsorshipRepository) GetByCompanyID(companyId string) (*model.ConfirmedSponsorship, error) {
	var c model.ConfirmedSponsorship
	// If DB is not initialized (unit tests), return record not found to let caller proceed safely
	if db.DB == nil {
		return nil, gorm.ErrRecordNotFound
	}
	if err := db.DB.First(&c, "company_id = ?", companyId).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *ConfirmedSponsorshipRepository) Create(c *model.ConfirmedSponsorship) error { return db.DB.Create(c).Error }
