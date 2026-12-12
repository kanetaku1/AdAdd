package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type CompanyMasterRepository struct{}

func NewCompanyMasterRepository() *CompanyMasterRepository {
	return &CompanyMasterRepository{}
}

func (r *CompanyMasterRepository) ListAll(keyword string) ([]model.CompanyMaster, error) {
	var companies []model.CompanyMaster
	query := db.DB.Model(&model.CompanyMaster{})
	if keyword != "" {
		query = query.Where("company_name LIKE ? OR company_name_kana LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := query.Find(&companies).Error; err != nil {
		return nil, err
	}
	return companies, nil
}

func (r *CompanyMasterRepository) Create(c *model.CompanyMaster) error {
	return db.DB.Create(c).Error
}

func (r *CompanyMasterRepository) GetByID(id string) (*model.CompanyMaster, error) {
	var c model.CompanyMaster
	if err := db.DB.First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CompanyMasterRepository) FindByCompanyName(name string) (*model.CompanyMaster, error) {
	var c model.CompanyMaster
	if err := db.DB.First(&c, "company_name = ?", name).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// UpdateColumns writes only the given columns (spec/database.md#Concurrent Updates).
func (r *CompanyMasterRepository) UpdateColumns(id string, changes map[string]interface{}) error {
	return db.DB.Model(&model.CompanyMaster{}).Where("id = ?", id).Updates(changes).Error
}

// HasYearlyCompanies reports whether the Company has a Yearly Company in any Year.
func (r *CompanyMasterRepository) HasYearlyCompanies(id string) (bool, error) {
	var count int64
	if err := db.DB.Model(&model.Company{}).Where("company_master_id = ?", id).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CompanyMasterRepository) Delete(id string) error {
	return db.DB.Unscoped().Delete(&model.CompanyMaster{}, "id = ?", id).Error
}
