package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/label"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	// ErrContractExists is returned when a Company already has a contract
	ErrContractExists = errors.New("contract already exists for this Company")
	// ErrCompanyNotFound is returned when the Yearly Company of a new contract does not exist.
	ErrCompanyNotFound = errors.New("yearly company not found")
	// ErrContractNotFound is returned when the target contract does not exist.
	ErrContractNotFound = errors.New("contract not found")
	// ErrSponsorshipContentsRequired is returned when a contract is created without
	// any Contract Menu (spec/api.md#Create Contract).
	ErrSponsorshipContentsRequired = errors.New("sponsorshipContents must contain at least one item")
	// ErrConfirmedPaymentAmountMismatch is returned when a Contract Menu change
	// would alter a Contract total after Finance has confirmed the Payment.
	ErrConfirmedPaymentAmountMismatch = errors.New("confirmed payment amount would no longer match contract total")
)

type ConfirmedSponsorshipService struct {
	repo *repository.ConfirmedSponsorshipRepository
}

func NewConfirmedSponsorshipService() *ConfirmedSponsorshipService {
	return &ConfirmedSponsorshipService{repo: repository.NewConfirmedSponsorshipRepository()}
}

func (s *ConfirmedSponsorshipService) GetByID(id string) (*model.ConfirmedSponsorship, error) {
	return s.repo.GetByID(id)
}

func (s *ConfirmedSponsorshipService) GetByCompanyID(companyId string) (*model.ConfirmedSponsorship, error) {
	return s.repo.GetByCompanyID(companyId)
}

// ContractCreationInput is one Create Contract request
// (spec/api.md#Create Contract). totalAmount is not part of it: the server
// calculates it from the Contract Menus.
type ContractCreationInput struct {
	CompanyID string
	ConfirmedDate    *model.Date
	Remarks         string
	SponsorshipContents []SponsorshipContentInput
	// ContractID fixes the new contract's ID (development seed only).
	ContractID string
}

// CreateWithMenus creates the contract and every Contract Menu in one
// transaction, calculates totalAmount, sets progress to CONFIRMED, and writes
// the Activity Logs. If any Contract Menu is rejected, nothing is created.
func (s *ConfirmedSponsorshipService) CreateWithMenus(input ContractCreationInput, actorUserID string) (*model.ConfirmedSponsorship, error) {
	if len(input.SponsorshipContents) == 0 {
		return nil, ErrSponsorshipContentsRequired
	}
	for i, menuInput := range input.SponsorshipContents {
		if err := menuInput.validate(); err != nil {
			return nil, fmt.Errorf("sponsorshipContents[%d]: %w", i, err)
		}
	}

	contract := &model.ConfirmedSponsorship{
		ID:              input.ContractID,
		CompanyID: input.CompanyID,
		ConfirmedDate:    input.ConfirmedDate,
		Remarks:         input.Remarks,
	}
	if contract.ConfirmedDate == nil {
		today := model.BusinessDateOf(time.Now())
		contract.ConfirmedDate = &today
	}

	previousProgress := ""
	err := db.WithTx(func(tx *gorm.DB) error {
		var company model.Company
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&company, "id = ?", input.CompanyID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCompanyNotFound
			}
			return err
		}
		var existingCount int64
		if err := tx.Model(&model.ConfirmedSponsorship{}).
			Where("company_id = ?", input.CompanyID).
			Count(&existingCount).Error; err != nil {
			return err
		}
		if existingCount > 0 {
			return ErrContractExists
		}
		previousProgress = company.Progress

		if err := tx.Create(contract).Error; err != nil {
			return err
		}

		lines := make([]string, 0, len(input.SponsorshipContents))
		for i, menuInput := range input.SponsorshipContents {
			sponsorshipContent, sponsorshipMenu, err := buildSponsorshipContent(tx, contract.ID, company.YearID, menuInput)
			if err != nil {
				return fmt.Errorf("sponsorshipContents[%d]: %w", i, err)
			}
			if err := tx.Omit("Files").Create(sponsorshipContent).Error; err != nil {
				return err
			}
			lines = append(lines, contractCreatedLine(sponsorshipMenu.Name, sponsorshipContent))
		}

		total, err := s.RecalculateTotalAmount(tx, contract.ID, actorUserID)
		if err != nil {
			return err
		}
		contract.TotalAmount = total

		if err := tx.Model(&model.Company{}).
			Where("id = ?", input.CompanyID).
			Update("progress", "CONFIRMED").Error; err != nil {
			return err
		}
		if err := writeActivityLog(tx, input.CompanyID, actorUserID, model.EventContractCreated,
			fmt.Sprintf("契約を作成（%s、合計 %s）", strings.Join(lines, "、"), label.Yen(total))); err != nil {
			return err
		}
		if previousProgress != "CONFIRMED" {
			return writeActivityLog(tx, input.CompanyID, actorUserID, model.EventProgressUpdated,
				label.StatusChange("進捗", label.Progress(previousProgress), label.Progress("CONFIRMED")))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	NotifyAssigneeOnConfirmedAsync(input.CompanyID, previousProgress, "CONFIRMED")
	return contract, nil
}

func contractCreatedLine(menuName string, sponsorshipContent *model.SponsorshipContent) string {
	line := fmt.Sprintf("%s ×%d", menuName, sponsorshipContent.Quantity)
	if sponsorshipContent.IsGoodsSponsorship {
		line += "（物品協賛）"
	}
	return line
}

// ContractUpdateInput is an Update Contract request. A nil field is not changed.
type ContractUpdateInput struct {
	ConfirmedDate *model.Date
	Remarks      *string
}

// Update changes confirmedDate and/or remarks and writes one CONTRACT_UPDATED
// Activity Log when a value actually changes (spec/api.md#Update Contract).
func (s *ConfirmedSponsorshipService) Update(contractID string, input ContractUpdateInput, actorUserID string) (*model.ConfirmedSponsorship, error) {
	var contract model.ConfirmedSponsorship
	err := db.WithTx(func(tx *gorm.DB) error {
		if err := tx.First(&contract, "id = ?", contractID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrContractNotFound
			}
			return err
		}

		changes := []string{}
		updates := map[string]interface{}{}
		if input.ConfirmedDate != nil && formatConfirmedDate(input.ConfirmedDate) != formatConfirmedDate(contract.ConfirmedDate) {
			changes = append(changes, label.StatusChange("契約日", formatConfirmedDate(contract.ConfirmedDate), formatConfirmedDate(input.ConfirmedDate)))
			updates["confirmed_date"] = input.ConfirmedDate
			contract.ConfirmedDate = input.ConfirmedDate
		}
		if input.Remarks != nil && *input.Remarks != contract.Remarks {
			changes = append(changes, "契約の備考を更新")
			updates["remarks"] = *input.Remarks
			contract.Remarks = *input.Remarks
		}
		if len(changes) == 0 {
			return nil
		}
		if err := tx.Model(&model.ConfirmedSponsorship{}).Where("id = ?", contractID).Updates(updates).Error; err != nil {
			return err
		}
		return writeActivityLog(tx, contract.CompanyID, actorUserID, model.EventContractUpdated, strings.Join(changes, "、"))
	})
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(contractID)
}

func formatConfirmedDate(date *model.Date) string {
	if date == nil {
		return "未設定"
	}
	return time.Time(*date).Format("2006-01-02")
}

// RecalculateTotalAmount sets totalAmount to sum(quantity * unitPrice) of the
// contract's Contract Menus and keeps the Payment consistent with it, in the
// caller's transaction (spec/api.md#Update Contract → Payment synchronization):
//
//   - WAITING Payment, total > 0: its amount follows the total.
//   - WAITING Payment, total = 0: the Payment is deleted, with a
//     PAYMENT_REMOVED Activity Log. The spec rejects this with 409 once
//     receivedAmount is set; AdAdd does not store receivedAmount yet
//     (Issue #171), so every WAITING Payment is in the "null" case.
//   - CONFIRMED Payment whose amount would differ: rejected.
func (s *ConfirmedSponsorshipService) RecalculateTotalAmount(tx *gorm.DB, contractID, actorUserID string) (decimal.Decimal, error) {
	var menus []model.SponsorshipContent
	if err := tx.Where("confirmed_sponsorship_id = ?", contractID).Find(&menus).Error; err != nil {
		return decimal.Zero, err
	}
	total := decimal.Zero
	for _, m := range menus {
		line := m.UnitPrice.Mul(decimal.NewFromInt(int64(m.Quantity)))
		total = total.Add(line)
	}

	var payment model.Payment
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("confirmed_sponsorship_id = ?", contractID).
		First(&payment).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return decimal.Zero, err
	}
	if err == nil {
		switch payment.Status {
		case "WAITING":
			if total.IsZero() {
				if err := removeWaitingPayment(tx, contractID, payment, actorUserID); err != nil {
					return decimal.Zero, err
				}
			} else if err := tx.Model(&model.Payment{}).
				Where("id = ?", payment.ID).
				Updates(map[string]interface{}{
					"amount":     total,
					"updated_at": time.Now(),
				}).Error; err != nil {
				return decimal.Zero, err
			}
		case "CONFIRMED":
			if !payment.Amount.Equal(total) {
				return decimal.Zero, ErrConfirmedPaymentAmountMismatch
			}
		}
	}

	if err := tx.Model(&model.ConfirmedSponsorship{}).
		Where("id = ?", contractID).
		Update("total_amount", total).Error; err != nil {
		return decimal.Zero, err
	}
	return total, nil
}

// removeWaitingPayment deletes the row itself (not a soft delete):
// confirmed_sponsorship_id is unique on payments, and a Payment must be
// creatable again if a paid Sponsorship Content is added later.
func removeWaitingPayment(tx *gorm.DB, contractID string, payment model.Payment, actorUserID string) error {
	var contract model.ConfirmedSponsorship
	if err := tx.First(&contract, "id = ?", contractID).Error; err != nil {
		return err
	}
	if err := tx.Unscoped().Delete(&model.Payment{}, "id = ?", payment.ID).Error; err != nil {
		return err
	}
	return writeActivityLog(tx, contract.CompanyID, actorUserID, model.EventPaymentRemoved,
		fmt.Sprintf("契約金額が0円になったため入金を削除（請求額 %s）", label.Yen(payment.Amount)))
}

func writeActivityLog(tx *gorm.DB, companyID, userID, action, description string) error {
	return tx.Create(&model.ActivityLog{
		CompanyID: companyID,
		UserID:          userID,
		Action:          action,
		Description:     description,
		CreatedAt:       time.Now(),
	}).Error
}
