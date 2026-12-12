package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"gorm.io/gorm"
)

type AssignmentRepository struct{}

func NewAssignmentRepository() *AssignmentRepository { return &AssignmentRepository{} }

func (r *AssignmentRepository) Create(a *model.CompanyAssignment) error {
	return db.DB.Create(a).Error
}

func (r *AssignmentRepository) GetByCompany(companyId string) (*model.CompanyAssignment, error) {
	var a model.CompanyAssignment
	if err := db.DB.Where("company_id = ?", companyId).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AssignmentRepository) DeleteByCompany(tx *gorm.DB, companyId string) error {
	return tx.Unscoped().Where("company_id = ?", companyId).Delete(&model.CompanyAssignment{}).Error
}
