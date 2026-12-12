package service

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
	"gorm.io/gorm"
)

type CompanyService struct {
	repo *repository.CompanyRepository
}

func NewCompanyService() *CompanyService {
	return &CompanyService{repo: repository.NewCompanyRepository()}
}

func (s *CompanyService) ListByYear(yearId string, filters model.CompanyFilters) ([]model.CompanyResponse, error) {
	return s.repo.ListByYear(yearId, filters)
}

func (s *CompanyService) Create(yc *model.Company) error {
	company, err := repository.NewCompanyMasterRepository().GetByID(yc.CompanyMasterID)
	if err != nil {
		return err
	}
	model.CopyContactFromCompany(yc, company)
	yc.CompanyStatus = computeCompanyStatus(yc.YearID, yc.CompanyMasterID)
	yc.Phase = "PHASE_3"
	yc.Progress = "NOT_CONTACTED"
	return s.repo.Create(yc)
}

func (s *CompanyService) GetByID(id string) (*model.CompanyResponse, error) {
	return s.repo.GetByID(id)
}

// UpdateColumnWithLog changes one column (phase, progress, or companyStatus)
// and writes its Activity Log.
func (s *CompanyService) UpdateColumnWithLog(id, column string, value interface{}, log *model.ActivityLog) error {
	return s.repo.UpdateColumnWithLog(id, column, value, log)
}

func (s *CompanyService) UpdateContact(id string, in model.CompanyContactInput) (*model.CompanyResponse, error) {
	err := db.WithTx(func(tx *gorm.DB) error {
		var yc model.Company
		if err := tx.First(&yc, "id = ?", id).Error; err != nil {
			return err
		}
		// Only changed contact columns are written; phase, progress and the
		// company name are never touched (spec/database.md#Concurrent Updates).
		if changes := model.ContactColumnChanges(model.ContactOfCompany(&yc), in); len(changes) > 0 {
			if err := tx.Model(&model.Company{}).Where("id = ?", yc.ID).Updates(changes).Error; err != nil {
				return err
			}
		}
		var company model.CompanyMaster
		if err := tx.First(&company, "id = ?", yc.CompanyMasterID).Error; err != nil {
			return err
		}
		if changes := model.ContactColumnChanges(model.ContactOfCompanyMaster(&company), in); len(changes) > 0 {
			return tx.Model(&model.CompanyMaster{}).Where("id = ?", company.ID).Updates(changes).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

// computeCompanyStatus returns CONTINUING only when the company had a ConfirmedSponsorship
// in the immediately preceding Year; otherwise NEW. DO_NOT_CONTACT is never auto-assigned.
func computeCompanyStatus(yearID, companyID string) string {
	if db.DB == nil {
		return "NEW"
	}
	precedingID, err := findPrecedingYearID(db.DB, yearID)
	if err != nil || precedingID == "" {
		return "NEW"
	}
	var count int64
	db.DB.Table("companies").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.company_id = companies.id").
		Where("companies.company_master_id = ? AND companies.year_id = ?", companyID, precedingID).
		Count(&count)
	if count > 0 {
		return "CONTINUING"
	}
	return "NEW"
}

func findPrecedingYearID(tx *gorm.DB, yearID string) (string, error) {
	var current model.Year
	if err := tx.First(&current, "id = ?", yearID).Error; err != nil {
		return "", err
	}
	var preceding model.Year
	err := tx.Where("end_date < ?", current.StartDate).
		Order("end_date DESC").
		First(&preceding).Error
	if err != nil {
		return "", err
	}
	return preceding.ID, nil
}
