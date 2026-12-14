package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"gorm.io/gorm"
)

type CompanyRepository struct{}

func NewCompanyRepository() *CompanyRepository { return &CompanyRepository{} }

func companySelect() string {
	return "companies.*, company_masters.company_name, company_masters.company_name_kana, company_assignments.user_id as assigned_member_id, users.name as assigned_member_name, confirmed_sponsorships.total_amount as confirmed_total_amount"
}

func (r *CompanyRepository) ListByYear(yearId string, filters model.CompanyFilters) ([]model.CompanyResponse, error) {
	var list []model.CompanyResponse
	query := db.DB.Table("companies").
		Select(companySelect()).
		Joins("JOIN company_masters ON company_masters.id = companies.company_master_id AND company_masters.deleted_at IS NULL").
		Joins("LEFT JOIN company_assignments ON company_assignments.company_id = companies.id AND company_assignments.deleted_at IS NULL").
		Joins("LEFT JOIN users ON users.id = company_assignments.user_id AND users.deleted_at IS NULL").
		Joins("LEFT JOIN confirmed_sponsorships ON confirmed_sponsorships.company_id = companies.id AND confirmed_sponsorships.deleted_at IS NULL").
		Where("companies.year_id = ? AND companies.deleted_at IS NULL", yearId)

	if filters.Keyword != "" {
		query = query.Where("(company_masters.company_name LIKE ? OR company_masters.company_name_kana LIKE ?)", "%"+filters.Keyword+"%", "%"+filters.Keyword+"%")
	}
	if filters.CompanyStatus != "" {
		query = query.Where("companies.company_status = ?", filters.CompanyStatus)
	}
	if filters.Phase != "" {
		query = query.Where("companies.phase = ?", filters.Phase)
	}
	if filters.AssigneeUserID != "" {
		query = query.Where("company_assignments.user_id = ?", filters.AssigneeUserID)
	}
	if filters.AdvisorUserID != "" {
		query = query.Where("company_assignments.user_id IN (SELECT member_id FROM advisor_assignments WHERE advisor_id = ? AND year_id = ? AND deleted_at IS NULL)", filters.AdvisorUserID, yearId)
	}
	if filters.Progress != "" {
		query = query.Where("companies.progress = ?", filters.Progress)
	}
	if filters.HasContract != nil {
		if *filters.HasContract {
			query = query.Where("confirmed_sponsorships.id IS NOT NULL")
		} else {
			query = query.Where("confirmed_sponsorships.id IS NULL")
		}
	}

	err := query.Scan(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *CompanyRepository) Create(yc *model.Company) error {
	return db.DB.Create(yc).Error
}

func (r *CompanyRepository) GetByIDRaw(id string) (*model.Company, error) {
	var yc model.Company
	if err := db.DB.First(&yc, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &yc, nil
}

func (r *CompanyRepository) GetByID(id string) (*model.CompanyResponse, error) {
	var yc model.CompanyResponse
	err := db.DB.Table("companies").
		Select(companySelect()).
		Joins("JOIN company_masters ON company_masters.id = companies.company_master_id").
		Joins("LEFT JOIN company_assignments ON company_assignments.company_id = companies.id").
		Joins("LEFT JOIN users ON users.id = company_assignments.user_id").
		Joins("LEFT JOIN confirmed_sponsorships ON confirmed_sponsorships.company_id = companies.id AND confirmed_sponsorships.deleted_at IS NULL").
		Where("companies.id = ? AND companies.deleted_at IS NULL", id).
		Scan(&yc).Error
	if err != nil {
		return nil, err
	}
	if yc.ID == "" {
		return nil, gorm.ErrRecordNotFound
	}
	return &yc, nil
}

// UpdateColumnWithLog writes one column and its Activity Log in one
// transaction. Only that column is written, so a concurrent change to another
// column (e.g. progress set to CONFIRMED by contract creation while the phase
// changes) is kept (spec/database.md#Concurrent Updates).
func (r *CompanyRepository) UpdateColumnWithLog(id, column string, value interface{}, log *model.ActivityLog) error {
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Company{}).Where("id = ?", id).Update(column, value).Error; err != nil {
			return err
		}
		return tx.Create(log).Error
	})
}
