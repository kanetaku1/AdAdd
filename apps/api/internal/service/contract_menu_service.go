package service

import (
	"encoding/json"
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
	ErrPastYearReadOnly                     = errors.New("contract menu cannot be changed for a past year")
	ErrSubmittedStateConflict               = errors.New("SUBMITTED is derived from active files")
	ErrInvalidDriveFile                     = errors.New("invalid contract menu drive file")
	ErrInvalidSponsorshipContentStatus            = errors.New("status is not allowed for this production type")
	ErrProductionDepartmentRequiresInternal = errors.New("production department requires INTERNAL production")
	ErrInvalidProductionDepartment          = errors.New("invalid production department")
	ErrAutomaticStatusConfirmationRequired  = errors.New("automatic status requires explicit acknowledgement")
	ErrInvalidSponsorshipContentReview            = errors.New("invalid contract menu review")

	// ErrInvalidSponsorshipContent is a Contract Menu input that is malformed by
	// itself (missing sponsorshipMenuId, quantity < 1, negative unitPrice).
	ErrInvalidSponsorshipContent = errors.New("invalid contract menu")
	// ErrSponsorshipMenuNotFound is a sponsorshipMenuId that does not exist.
	ErrSponsorshipMenuNotFound = errors.New("sponsorship menu not found")
	// ErrSponsorshipMenuYearMismatch is a Sponsorship Menu of another Year.
	ErrSponsorshipMenuYearMismatch = errors.New("sponsorship menu year does not match contract year")
	// ErrSponsorshipMenuInactive is a Sponsorship Menu with isActive = false
	// (spec/api.md#Add Contract Menu).
	ErrSponsorshipMenuInactive = errors.New("sponsorship menu is not active")
)

// SponsorshipContentInput is one Contract Menu line of Create Contract or
// Add Contract Menu (spec/api.md#Add Contract Menu).
type SponsorshipContentInput struct {
	SponsorshipMenuID string
	Quantity          int
	// UnitPrice nil means "use SponsorshipMenu.defaultPrice".
	UnitPrice          *decimal.Decimal
	IsGoodsSponsorship bool
	// ProductionSource is nil for a Sponsorship Menu that does not require
	// submission.
	ProductionSource *string
	Remarks        string
	// Status defaults to WAITING (development seed sets others).
	Status string
}

// ProductionSourceContinued is a Contract Menu that reuses an advertisement
// from an earlier Year.
const ProductionSourceContinued = "CONTINUED"

// ProductionSources are the SponsorshipContentProductionSource codes
// (spec/model.md#SponsorshipContentProductionSource).
var ProductionSources = []string{"COMPANY", "INTERNAL", ProductionSourceContinued}

// ProductionDepartments are the SponsorshipContentProductionDepartment codes
// (spec/model.md#SponsorshipContentProductionDepartment).
var ProductionDepartments = []string{
	"DOCUMENT_CREATION_DEPARTMENT",
	"PRODUCTION_BUREAU",
	"SOCIAL_MEDIA_DEPARTMENT",
}

var SponsorshipContentWorkflowStatuses = []string{
	"WAITING", "PROVISIONAL_SUBMITTED", "MATERIAL_COMPLETED", "REQUESTED",
	"COMPANY_REVIEWING", "COMPLETED", "SUBMITTED",
}

var automaticSponsorshipContentStatuses = map[string]bool{
	"PROVISIONAL_SUBMITTED": true,
	"MATERIAL_COMPLETED":    true,
	"COMPLETED":             true,
}

func IsProductionDepartment(value string) bool {
	return contains(ProductionDepartments, value)
}

// InvalidProductionSourceError is a productionSource that breaks the rule. Its
// message is a Japanese sentence for the user; it also matches
// ErrInvalidSponsorshipContent with errors.Is.
type InvalidProductionSourceError struct {
	Message string
}

func (e *InvalidProductionSourceError) Error() string { return e.Message }

func (e *InvalidProductionSourceError) Is(target error) bool { return target == ErrInvalidSponsorshipContent }

// checkProductionSource applies the rule: one of ProductionSources when the
// Sponsorship Menu requires submission, nil when it does not
// (spec/model.md#SponsorshipContentProductionSource).
func checkProductionSource(sponsorshipMenu *model.SponsorshipMenu, productionSource *string) error {
	if !sponsorshipMenu.RequiresSubmission {
		if productionSource != nil {
			return &InvalidProductionSourceError{fmt.Sprintf("提出不要の協賛メニュー「%s」には制作区分を指定できません", sponsorshipMenu.Name)}
		}
		return nil
	}
	if productionSource == nil {
		return &InvalidProductionSourceError{fmt.Sprintf("協賛メニュー「%s」の制作区分（企業・委員・継続）を指定してください", sponsorshipMenu.Name)}
	}
	for _, code := range ProductionSources {
		if *productionSource == code {
			return nil
		}
	}
	return &InvalidProductionSourceError{fmt.Sprintf("制作区分「%s」は指定できません。企業・委員・継続のいずれかを指定してください", *productionSource)}
}

func (input SponsorshipContentInput) validate() error {
	if strings.TrimSpace(input.SponsorshipMenuID) == "" {
		return fmt.Errorf("%w: sponsorshipMenuId is required", ErrInvalidSponsorshipContent)
	}
	if input.Quantity < 1 {
		return fmt.Errorf("%w: quantity must be >= 1", ErrInvalidSponsorshipContent)
	}
	if input.UnitPrice != nil && input.UnitPrice.IsNegative() {
		return fmt.Errorf("%w: unitPrice must be non-negative", ErrInvalidSponsorshipContent)
	}
	return nil
}

// buildSponsorshipContent checks one input against its Sponsorship Menu and applies
// the unitPrice defaults. It does not save anything.
func buildSponsorshipContent(tx *gorm.DB, contractID, contractYearID string, input SponsorshipContentInput) (*model.SponsorshipContent, *model.SponsorshipMenu, error) {
	if err := input.validate(); err != nil {
		return nil, nil, err
	}
	var sponsorshipMenu model.SponsorshipMenu
	if err := tx.First(&sponsorshipMenu, "id = ?", input.SponsorshipMenuID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrSponsorshipMenuNotFound
		}
		return nil, nil, err
	}
	if sponsorshipMenu.YearID != contractYearID {
		return nil, nil, ErrSponsorshipMenuYearMismatch
	}
	if !sponsorshipMenu.IsActive {
		return nil, nil, ErrSponsorshipMenuInactive
	}
	if err := checkProductionSource(&sponsorshipMenu, input.ProductionSource); err != nil {
		return nil, nil, err
	}

	sponsorshipContent := &model.SponsorshipContent{
		ConfirmedSponsorshipID: contractID,
		SponsorshipMenuID:  input.SponsorshipMenuID,
		Quantity:           input.Quantity,
		IsGoodsSponsorship: input.IsGoodsSponsorship,
		ProductionSource:     input.ProductionSource,
		Remarks:            input.Remarks,
		Status:             input.Status,
	}
	if sponsorshipContent.Status == "" {
		sponsorshipContent.Status = "WAITING"
	}
	switch {
	case input.IsGoodsSponsorship:
		sponsorshipContent.UnitPrice = decimal.Zero
	case input.UnitPrice != nil:
		sponsorshipContent.UnitPrice = *input.UnitPrice
	default:
		sponsorshipContent.UnitPrice = sponsorshipMenu.DefaultPrice
	}
	return sponsorshipContent, &sponsorshipMenu, nil
}

type AdDataFileInput struct {
	DriveFileID   *string
	DriveURL      string
	DriveFileName string
}

type SponsorshipContentService struct {
	repo *repository.SponsorshipContentRepository
}

func NewSponsorshipContentService() *SponsorshipContentService {
	return &SponsorshipContentService{repo: repository.NewSponsorshipContentRepository()}
}

func (s *SponsorshipContentService) ListByContract(contractId string) ([]model.SponsorshipContent, error) {
	return s.repo.ListByContract(contractId)
}

func (s *SponsorshipContentService) ListAcrossYear(yearID string, filters map[string]interface{}) ([]model.SponsorshipContentResponse, error) {
	return s.repo.ListAcrossYear(yearID, filters)
}

// Add adds one Contract Menu to an existing contract, recalculates the total
// (with Payment synchronization), and writes CONTRACT_MENU_ADDED.
func (s *SponsorshipContentService) Add(contractID string, input SponsorshipContentInput, userID string) (*model.SponsorshipContent, error) {
	csvc := NewConfirmedSponsorshipService()
	var created *model.SponsorshipContent
	err := db.WithTx(func(tx *gorm.DB) error {
		var contract model.ConfirmedSponsorship
		if err := tx.First(&contract, "id = ?", contractID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrContractNotFound
			}
			return err
		}
		var company model.Company
		if err := tx.First(&company, "id = ?", contract.CompanyID).Error; err != nil {
			return err
		}
		sponsorshipContent, sponsorshipMenu, err := buildSponsorshipContent(tx, contractID, company.YearID, input)
		if err != nil {
			return err
		}
		if err := tx.Omit("Files").Create(sponsorshipContent).Error; err != nil {
			return err
		}
		if _, err := csvc.RecalculateTotalAmount(tx, contractID, userID); err != nil {
			return err
		}
		created = sponsorshipContent
		return writeActivityLog(tx, contract.CompanyID, userID, model.EventSponsorshipContentAdded,
			sponsorshipContentAddedMessage(sponsorshipMenu.Name, sponsorshipContent))
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func sponsorshipContentAddedMessage(menuName string, sponsorshipContent *model.SponsorshipContent) string {
	if sponsorshipContent.IsGoodsSponsorship {
		return fmt.Sprintf("「%s」を物品協賛として追加（数量 %d）", menuName, sponsorshipContent.Quantity)
	}
	return fmt.Sprintf("「%s」を追加（数量 %d、単価 %s）", menuName, sponsorshipContent.Quantity, label.Yen(sponsorshipContent.UnitPrice))
}

func sponsorshipContentStatusLogMessage(menuName, from, to string) string {
	if menuName == "" {
		menuName = "協賛メニュー"
	}
	return menuName + "のステータスを「" + label.SponsorshipContentStatus(from) + "」から「" + label.SponsorshipContentStatus(to) + "」に更新"
}

func validateManualSponsorshipContentStatus(_ *string, _ *string, status string, _ int64) error {
	if !contains(SponsorshipContentWorkflowStatuses, status) || status == "SUBMITTED" {
		return ErrInvalidSponsorshipContentStatus
	}
	return nil
}

// UpdateStatus changes the Contract Menu's status and, when it actually
// changes, writes one Activity Log (spec/domain.md#Activity Log — every
// Contract Menu status transition, not only SUBMITTED). The same status writes
// nothing. Only the status column is written, so a concurrent change to the
// quantity, price, or production type is kept
// (spec/database.md#Concurrent Updates).
func (s *SponsorshipContentService) UpdateStatus(id, status, userID string) error {
	return s.UpdateStatusWithAcknowledgement(id, status, false, userID)
}

func (s *SponsorshipContentService) UpdateStatusWithAcknowledgement(id, status string, acknowledgeAutomatic bool, userID string) error {
	return db.WithTx(func(tx *gorm.DB) error {
		if err := ensureSponsorshipContentActiveYear(tx, id); err != nil {
			return err
		}
		var existing model.SponsorshipContent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&existing, "id = ?", id).Error; err != nil {
			return err
		}
		var fileCount int64
		if err := tx.Model(&model.AdDataFile{}).
			Where("sponsorship_content_id = ?", id).Count(&fileCount).Error; err != nil {
			return err
		}
		if err := validateManualSponsorshipContentStatus(existing.ProductionSource, existing.ProductionDepartment, status, fileCount); err != nil {
			return err
		}
		if existing.Status == status {
			return nil
		}
		if automaticSponsorshipContentStatuses[status] && !acknowledgeAutomatic {
			return ErrAutomaticStatusConfirmationRequired
		}
		if err := tx.Model(&model.SponsorshipContent{}).Where("id = ?", id).Update("status", status).Error; err != nil {
			return err
		}
		var contract model.ConfirmedSponsorship
		if err := tx.First(&contract, "id = ?", existing.ConfirmedSponsorshipID).Error; err != nil {
			return err
		}
		menuName := "協賛メニュー"
		var smenu model.SponsorshipMenu
		if err := tx.First(&smenu, "id = ?", existing.SponsorshipMenuID).Error; err == nil && smenu.Name != "" {
			menuName = smenu.Name
		}
		if err := writeActivityLog(tx, contract.CompanyID, userID, model.EventSponsorshipContentStatusUpdated,
			sponsorshipContentStatusLogMessage(menuName, existing.Status, status)); err != nil {
			return err
		}
		details, _ := json.Marshal(map[string]string{"from": existing.Status, "to": status, "source": "MANUAL"})
		return tx.Create(&model.AdDataEvent{
			SponsorshipContentID: id,
			EventType:      "STATUS_CHANGED",
			ActorID:        optionalUserID(userID),
			Details:        details,
		}).Error
	})
}

func optionalUserID(userID string) *string {
	if strings.TrimSpace(userID) == "" {
		return nil
	}
	return &userID
}

// Delete removes a Contract Menu, recalculates the total (which may remove a
// WAITING Payment), and writes CONTRACT_MENU_REMOVED.
func (s *SponsorshipContentService) Delete(id, userID string) error {
	csvc := NewConfirmedSponsorshipService()
	return db.WithTx(func(tx *gorm.DB) error {
		var existing model.SponsorshipContent
		if err := tx.First(&existing, "id = ?", id).Error; err != nil {
			return err
		}
		logContext, err := loadSponsorshipContentFileLogContext(tx, id)
		if err != nil {
			return err
		}
		if err := tx.Unscoped().Delete(&existing).Error; err != nil {
			return err
		}
		if err := writeActivityLog(tx, logContext.CompanyID, userID, model.EventSponsorshipContentRemoved,
			fmt.Sprintf("「%s」を削除", logContext.MenuName)); err != nil {
			return err
		}
		_, err = csvc.RecalculateTotalAmount(tx, existing.ConfirmedSponsorshipID, userID)
		return err
	})
}

func (s *SponsorshipContentService) GetByID(id string) (*model.SponsorshipContent, error) {
	return s.repo.GetByID(id)
}

// ProductionSourceChange is the productionSource of an Update Contract Menu
// request. Sent is false when the field was omitted (keep the stored value);
// Sent with a nil Value is an explicit null (clear it).
type ProductionSourceChange struct {
	Sent  bool
	Value *string
}

// PatchDetails edits quantity, unitPrice, isGoodsSponsorship, and
// productionSource. A sent productionSource must satisfy the rule against the
// Sponsorship Menu's current requiresSubmission; an update without it is
// accepted even when the stored value no longer matches
// (spec/model.md#SponsorshipContentProductionSource). It writes one
// CONTRACT_MENU_UPDATED when quantity or unitPrice actually changes
// (productionSource is not recorded).
func (s *SponsorshipContentService) PatchDetails(id string, quantity *int, unitPrice *decimal.Decimal, isGoodsSponsorship *bool, productionSource ProductionSourceChange, userID string) (*model.SponsorshipContent, error) {
	csvc := NewConfirmedSponsorshipService()
	var m model.SponsorshipContent

	err := db.WithTx(func(tx *gorm.DB) error {
		if err := ensureSponsorshipContentActiveYear(tx, id); err != nil {
			return err
		}
		// The new unit price depends on the stored isGoodsSponsorship, so the
		// row is locked while it is read and written.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&m, "id = ?", id).Error; err != nil {
			return err
		}

		previousQuantity := m.Quantity
		previousUnitPrice := m.UnitPrice
		previousStatus := m.Status
		previousProductionSource := m.ProductionSource
		previousProductionDepartment := m.ProductionDepartment
		previousSubmittedAt := m.SubmittedAt

		if quantity != nil {
			m.Quantity = *quantity
		}
		if productionSource.Sent {
			var sponsorshipMenu model.SponsorshipMenu
			if err := tx.First(&sponsorshipMenu, "id = ?", m.SponsorshipMenuID).Error; err != nil {
				return err
			}
			if err := checkProductionSource(&sponsorshipMenu, productionSource.Value); err != nil {
				return err
			}
			m.ProductionSource = productionSource.Value
			if !equalOptionalStrings(previousProductionSource, m.ProductionSource) {
				m.ProductionDepartment = nil
				if sponsorshipMenu.RequiresSubmission {
					m.Status = "WAITING"
					m.SubmittedAt = nil
				}
			} else if m.ProductionSource == nil || *m.ProductionSource != "INTERNAL" {
				m.ProductionDepartment = nil
			}
		}

		wasGoods := m.IsGoodsSponsorship
		if isGoodsSponsorship != nil {
			m.IsGoodsSponsorship = *isGoodsSponsorship
		}

		unitPriceProvided := unitPrice != nil
		if unitPriceProvided {
			m.UnitPrice = *unitPrice
		}

		// Apply defaulting logic for UnitPrice analogous to POST endpoint
		if m.IsGoodsSponsorship {
			m.UnitPrice = decimal.Zero
		} else if !unitPriceProvided && isGoodsSponsorship != nil && !*isGoodsSponsorship && wasGoods {
			// Transitioning FROM goods sponsorship TO non-goods, and NO price specified
			smsvc := NewSponsorshipMenuService()
			smenu, err := smsvc.GetByID(m.SponsorshipMenuID)
			if err != nil {
				return err
			}
			m.UnitPrice = smenu.DefaultPrice
		}

		// Only changed columns are written. Production-type changes may also
		// reset their dependent status/department fields, but Drive references
		// are never touched (spec/database.md#Concurrent Updates).
		columns := map[string]interface{}{}
		if m.Quantity != previousQuantity {
			columns["quantity"] = m.Quantity
		}
		if !m.UnitPrice.Equal(previousUnitPrice) {
			columns["unit_price"] = m.UnitPrice
		}
		if m.IsGoodsSponsorship != wasGoods {
			columns["is_goods_sponsorship"] = m.IsGoodsSponsorship
		}
		if !equalOptionalStrings(m.ProductionSource, previousProductionSource) {
			columns["production_source"] = m.ProductionSource
		}
		if !equalOptionalStrings(m.ProductionDepartment, previousProductionDepartment) {
			columns["production_department"] = m.ProductionDepartment
		}
		if m.Status != previousStatus {
			columns["status"] = m.Status
		}
		if previousSubmittedAt != nil && m.SubmittedAt == nil {
			columns["submitted_at"] = nil
		}
		if len(columns) > 0 {
			if err := tx.Model(&model.SponsorshipContent{}).Where("id = ?", m.ID).Updates(columns).Error; err != nil {
				return err
			}
		}
		if _, err := csvc.RecalculateTotalAmount(tx, m.ConfirmedSponsorshipID, userID); err != nil {
			return err
		}

		changes := []string{}
		if m.Quantity != previousQuantity {
			changes = append(changes, fmt.Sprintf("数量を「%d」から「%d」に", previousQuantity, m.Quantity))
		}
		if !m.UnitPrice.Equal(previousUnitPrice) {
			changes = append(changes, fmt.Sprintf("単価を「%s」から「%s」に", label.Yen(previousUnitPrice), label.Yen(m.UnitPrice)))
		}
		if len(changes) == 0 && m.Status == previousStatus {
			return nil
		}
		logContext, err := loadSponsorshipContentFileLogContext(tx, m.ID)
		if err != nil {
			return err
		}
		if m.Status != previousStatus {
			statusLog := &model.ActivityLog{
				CompanyID: logContext.CompanyID,
				UserID:          userID,
				Action:          model.EventSponsorshipContentStatusUpdated,
				Description:     sponsorshipContentStatusLogMessage(logContext.MenuName, previousStatus, m.Status),
				CreatedAt:       time.Now(),
			}
			if err := tx.Create(statusLog).Error; err != nil {
				return err
			}
		}
		if len(changes) > 0 {
			return writeActivityLog(tx, logContext.CompanyID, userID, model.EventSponsorshipContentUpdated,
				fmt.Sprintf("「%s」の%s更新", logContext.MenuName, strings.Join(changes, "、")))
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (s *SponsorshipContentService) PatchProductionDepartment(id string, department *string) (*model.SponsorshipContent, error) {
	if department != nil && !IsProductionDepartment(*department) {
		return nil, ErrInvalidProductionDepartment
	}
	if err := db.WithTx(func(tx *gorm.DB) error {
		if err := ensureSponsorshipContentActiveYear(tx, id); err != nil {
			return err
		}
		var menu model.SponsorshipContent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&menu, "id = ?", id).Error; err != nil {
			return err
		}
		if menu.ProductionSource == nil || *menu.ProductionSource != "INTERNAL" {
			return ErrProductionDepartmentRequiresInternal
		}
		return tx.Model(&menu).Update("production_department", department).Error
	}); err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func equalOptionalStrings(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (s *SponsorshipContentService) ListFiles(sponsorshipContentID string) ([]model.AdDataFile, error) {
	if _, err := s.repo.GetByID(sponsorshipContentID); err != nil {
		return nil, err
	}
	return s.repo.ListFiles(sponsorshipContentID)
}

// EnsureFilesWritable rejects every material mutation after its Year becomes
// historical. Handlers call it before performing an external Drive upload;
// mutation methods repeat the check in their database transaction.
func (s *SponsorshipContentService) EnsureFilesWritable(sponsorshipContentID string) error {
	return ensureSponsorshipContentActiveYear(db.DB, sponsorshipContentID)
}

func (s *SponsorshipContentService) AddFiles(sponsorshipContentID string, inputs []AdDataFileInput, userID string) (*model.SponsorshipContent, error) {
	return s.addFiles(sponsorshipContentID, inputs, nil, "", userID)
}

func (s *SponsorshipContentService) AddUploadedFiles(sponsorshipContentID, driveFolderID string, inputs []AdDataFileInput, userID string) (*model.SponsorshipContent, error) {
	return s.addFiles(sponsorshipContentID, inputs, &driveFolderID, "", userID)
}

func (s *SponsorshipContentService) AddUploadedFilesWithCategory(sponsorshipContentID, driveFolderID, category string, inputs []AdDataFileInput, userID string) (*model.SponsorshipContent, error) {
	return s.addFiles(sponsorshipContentID, inputs, &driveFolderID, category, userID)
}

func (s *SponsorshipContentService) addFiles(sponsorshipContentID string, inputs []AdDataFileInput, driveFolderID *string, category, userID string) (*model.SponsorshipContent, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("%w: at least one file is required", ErrInvalidDriveFile)
	}
	for i := range inputs {
		inputs[i].DriveURL = strings.TrimSpace(inputs[i].DriveURL)
		inputs[i].DriveFileName = strings.TrimSpace(inputs[i].DriveFileName)
		if inputs[i].DriveURL == "" || inputs[i].DriveFileName == "" {
			return nil, fmt.Errorf("%w: driveUrl and driveFileName are required", ErrInvalidDriveFile)
		}
	}

	err := db.WithTx(func(tx *gorm.DB) error {
		if err := ensureSponsorshipContentActiveYear(tx, sponsorshipContentID); err != nil {
			return err
		}
		var menu model.SponsorshipContent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&menu, "id = ?", sponsorshipContentID).Error; err != nil {
			return err
		}
		logContext, err := loadSponsorshipContentFileLogContext(tx, sponsorshipContentID)
		if err != nil {
			return err
		}
		now := time.Now()
		var maxSequence int
		if err := tx.Model(&model.AdDataSubmission{}).
			Where("sponsorship_content_id = ?", sponsorshipContentID).
			Select("COALESCE(MAX(submission_sequence), 0)").Scan(&maxSequence).Error; err != nil {
			return err
		}
		kind := "AD_DATA"
		nextStatus := "PROVISIONAL_SUBMITTED"
		if menu.ProductionSource != nil && *menu.ProductionSource == "INTERNAL" {
			kind = "MATERIAL"
			if category == "完成" {
				kind = "FINAL_DATA"
				nextStatus = "COMPLETED"
			}
		}
		reviewStatus := "PENDING"
		if kind == "FINAL_DATA" {
			reviewStatus = "APPROVED"
		}
		submission := &model.AdDataSubmission{
			SponsorshipContentID: sponsorshipContentID, Kind: kind, SubmissionSequence: maxSequence + 1,
			SubmittedByID: optionalUserID(userID), SubmittedAt: now, ReviewStatus: reviewStatus,
		}
		if kind == "FINAL_DATA" {
			submission.ReviewedByID = optionalUserID(userID)
			submission.ReviewedAt = &now
		}
		if err := tx.Create(submission).Error; err != nil {
			return err
		}
		for _, input := range inputs {
			file := &model.AdDataFile{
				SponsorshipContentID: sponsorshipContentID,
				SubmissionID:   &submission.ID,
				UploadedByID:   optionalUserID(userID),
				DriveFileID:    input.DriveFileID,
				DriveURL:       input.DriveURL,
				DriveFileName:  input.DriveFileName,
			}
			if err := tx.Create(file).Error; err != nil {
				return err
			}
			if userID != "" {
				if err := tx.Create(&model.ActivityLog{
					CompanyID: logContext.CompanyID,
					UserID:          userID,
					Action:          model.EventAdMaterialUploaded,
					Description:     fmt.Sprintf("%sの広告資料「%s」をアップロード", logContext.MenuName, file.DriveFileName),
					CreatedAt:       now,
				}).Error; err != nil {
					return err
				}
			}
		}
		updates := map[string]interface{}{
			"status":       nextStatus,
			"submitted_at": gorm.Expr("COALESCE(submitted_at, ?)", now),
		}
		if driveFolderID != nil {
			updates["drive_folder_id"] = *driveFolderID
		}
		if err := tx.Model(&model.SponsorshipContent{}).Where("id = ?", sponsorshipContentID).Updates(updates).Error; err != nil {
			return err
		}
		details, _ := json.Marshal(map[string]interface{}{"kind": kind, "fileCount": len(inputs), "status": nextStatus})
		return tx.Create(&model.AdDataEvent{
			SponsorshipContentID: sponsorshipContentID, SubmissionID: &submission.ID,
			EventType: "SUBMISSION_CREATED", ActorID: optionalUserID(userID), Details: details,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetByID(sponsorshipContentID)
}

func (s *SponsorshipContentService) UpdateFile(sponsorshipContentID, fileID string, driveURL, driveFileName *string) (*model.AdDataFile, error) {
	if driveURL == nil && driveFileName == nil {
		return nil, fmt.Errorf("%w: driveUrl or driveFileName is required", ErrInvalidDriveFile)
	}
	updates := map[string]interface{}{}
	if driveURL != nil {
		value := strings.TrimSpace(*driveURL)
		if value == "" {
			return nil, fmt.Errorf("%w: driveUrl must not be empty", ErrInvalidDriveFile)
		}
		updates["drive_url"] = value
	}
	if driveFileName != nil {
		value := strings.TrimSpace(*driveFileName)
		if value == "" {
			return nil, fmt.Errorf("%w: driveFileName must not be empty", ErrInvalidDriveFile)
		}
		updates["drive_file_name"] = value
	}

	var file model.AdDataFile
	err := db.WithTx(func(tx *gorm.DB) error {
		if err := ensureSponsorshipContentActiveYear(tx, sponsorshipContentID); err != nil {
			return err
		}
		if err := tx.First(&file, "id = ? AND sponsorship_content_id = ?", fileID, sponsorshipContentID).Error; err != nil {
			return err
		}
		if err := tx.Model(&file).Updates(updates).Error; err != nil {
			return err
		}
		return tx.First(&file, "id = ?", file.ID).Error
	})
	return &file, err
}

func (s *SponsorshipContentService) GetFileForDeletion(sponsorshipContentID, fileID string) (*model.AdDataFile, error) {
	if err := ensureSponsorshipContentActiveYear(db.DB, sponsorshipContentID); err != nil {
		return nil, err
	}
	var file model.AdDataFile
	if err := db.DB.First(&file, "id = ? AND sponsorship_content_id = ?", fileID, sponsorshipContentID).Error; err != nil {
		return nil, err
	}
	return &file, nil
}

func (s *SponsorshipContentService) DeleteFile(sponsorshipContentID, fileID, driveFileID, userID string) (*model.SponsorshipContent, error) {
	err := db.WithTx(func(tx *gorm.DB) error {
		if err := ensureSponsorshipContentActiveYear(tx, sponsorshipContentID); err != nil {
			return err
		}
		var file model.AdDataFile
		if err := tx.First(&file, "id = ? AND sponsorship_content_id = ?", fileID, sponsorshipContentID).Error; err != nil {
			return err
		}
		logContext, err := loadSponsorshipContentFileLogContext(tx, sponsorshipContentID)
		if err != nil {
			return err
		}
		file.DriveFileID = &driveFileID
		if err := tx.Model(&file).Update("drive_file_id", driveFileID).Error; err != nil {
			return err
		}
		if err := tx.Delete(&file).Error; err != nil {
			return err
		}
		if userID != "" {
			if err := tx.Create(&model.ActivityLog{
				CompanyID: logContext.CompanyID,
				UserID:          userID,
				Action:          model.EventAdMaterialTrashed,
				Description:     fmt.Sprintf("%sの広告資料「%s」をゴミ箱へ移動", logContext.MenuName, file.DriveFileName),
				CreatedAt:       time.Now(),
			}).Error; err != nil {
				return err
			}
		}
		var remaining int64
		if err := tx.Model(&model.AdDataFile{}).
			Where("sponsorship_content_id = ?", sponsorshipContentID).Count(&remaining).Error; err != nil {
			return err
		}
		if remaining == 0 {
			return tx.Model(&model.SponsorshipContent{}).Where("id = ?", sponsorshipContentID).
				Updates(map[string]interface{}{"status": "WAITING", "submitted_at": nil}).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetByID(sponsorshipContentID)
}

func (s *SponsorshipContentService) UpdateLegacyProduction(sponsorshipContentID string, remarks *string, file *AdDataFileInput, userID string) (*model.SponsorshipContent, error) {
	if remarks == nil && file == nil {
		return s.GetByID(sponsorshipContentID)
	}
	if file != nil {
		file.DriveURL = strings.TrimSpace(file.DriveURL)
		file.DriveFileName = strings.TrimSpace(file.DriveFileName)
		if file.DriveURL == "" || file.DriveFileName == "" {
			return nil, fmt.Errorf("%w: driveUrl and driveFileName are required", ErrInvalidDriveFile)
		}
	}
	if remarks != nil {
		if err := db.WithTx(func(tx *gorm.DB) error {
			if err := ensureSponsorshipContentActiveYear(tx, sponsorshipContentID); err != nil {
				return err
			}
			return tx.Model(&model.SponsorshipContent{}).Where("id = ?", sponsorshipContentID).
				Update("remarks", *remarks).Error
		}); err != nil {
			return nil, err
		}
	}
	if file != nil {
		return s.AddFiles(sponsorshipContentID, []AdDataFileInput{*file}, userID)
	}
	return s.GetByID(sponsorshipContentID)
}

type sponsorshipContentFileLogContext struct {
	CompanyID string
	MenuName        string
}

func loadSponsorshipContentFileLogContext(tx *gorm.DB, sponsorshipContentID string) (*sponsorshipContentFileLogContext, error) {
	var result sponsorshipContentFileLogContext
	err := tx.Table("sponsorship_contents").
		Select("confirmed_sponsorships.company_id AS company_id, sponsorship_menus.name AS menu_name").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.id = sponsorship_contents.confirmed_sponsorship_id").
		Joins("JOIN sponsorship_menus ON sponsorship_menus.id = sponsorship_contents.sponsorship_menu_id").
		Where("sponsorship_contents.id = ?", sponsorshipContentID).
		Take(&result).Error
	if err != nil {
		return nil, err
	}
	if result.MenuName == "" {
		result.MenuName = "協賛メニュー"
	}
	return &result, nil
}

func ensureSponsorshipContentActiveYear(tx *gorm.DB, sponsorshipContentID string) error {
	var row struct {
		IsActive bool `gorm:"column:is_active"`
	}
	err := tx.Table("sponsorship_contents").
		Select("years.is_active").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.id = sponsorship_contents.confirmed_sponsorship_id AND confirmed_sponsorships.deleted_at IS NULL").
		Joins("JOIN companies ON companies.id = confirmed_sponsorships.company_id AND companies.deleted_at IS NULL").
		Joins("JOIN years ON years.id = companies.year_id AND years.deleted_at IS NULL").
		Where("sponsorship_contents.id = ? AND sponsorship_contents.deleted_at IS NULL", sponsorshipContentID).
		Take(&row).Error
	if err != nil {
		return err
	}
	if !row.IsActive {
		return ErrPastYearReadOnly
	}
	return nil
}
