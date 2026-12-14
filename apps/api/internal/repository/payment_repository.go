package repository

import (
	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

type PaymentRepository struct{}

func NewPaymentRepository() *PaymentRepository { return &PaymentRepository{} }

func (r *PaymentRepository) GetByContractID(contractId string) (*model.PaymentDetailResponse, error) {
	var p model.PaymentDetailResponse
	err := db.DB.Table("payments").
		Select("payments.*, users.name as confirmed_by_name").
		Joins("LEFT JOIN users ON users.id = payments.confirmed_by_id").
		Where("payments.deleted_at IS NULL").
		Where("payments.confirmed_sponsorship_id = ?", contractId).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PaymentRepository) GetByID(id string) (*model.Payment, error) {
	var p model.Payment
	if err := db.DB.First(&p, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// ListAcrossYear returns every Payment for a Year's Contracts, joined with
// Company / Yearly Company / confirming User (spec/api.md#List Payments
// Across a Year). Mirrors SponsorshipContentRepository.ListAcrossYear's join style.
func (r *PaymentRepository) ListAcrossYear(yearID string, filters map[string]interface{}) ([]model.PaymentResponse, error) {
	var list []model.PaymentResponse
	query := db.DB.Table("payments").
		Select("payments.*, company_masters.company_name, company_masters.company_name_kana, companies.id as company_id, assigned_users.name as assigned_member_name, users.name as confirmed_by_name").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.id = payments.confirmed_sponsorship_id AND confirmed_sponsorships.deleted_at IS NULL").
		Joins("JOIN companies ON companies.id = confirmed_sponsorships.company_id AND companies.deleted_at IS NULL").
		Joins("JOIN company_masters ON company_masters.id = companies.company_master_id AND company_masters.deleted_at IS NULL").
		Joins("LEFT JOIN company_assignments ON company_assignments.company_id = companies.id").
		Joins("LEFT JOIN users AS assigned_users ON assigned_users.id = company_assignments.user_id").
		Joins("LEFT JOIN users ON users.id = payments.confirmed_by_id").
		Where("payments.deleted_at IS NULL").
		Where("companies.year_id = ?", yearID)

	if status, ok := filters["status"]; ok && status != "" {
		query = query.Where("payments.status = ?", status)
	}

	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PaymentRepository) Create(p *model.Payment) error { return db.DB.Create(p).Error }
