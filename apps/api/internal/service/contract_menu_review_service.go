package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SponsorshipContentChecklistItem struct {
	Code        string `json:"code"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

const (
	ReviewItemPass                  = "PASS"
	ReviewItemFail                  = "FAIL"
	ReviewItemNotApplicable         = "NOT_APPLICABLE"
	MaxSponsorshipContentReviewNoteLength = 2000
)

var commonPDFReviewChecklist = []SponsorshipContentChecklistItem{
	{Code: "TEXT_OUTLINED", Label: "テキストがアウトライン化されている", Description: "PDF提出時に確認します。フォントトラブルを防止するための項目です。"},
	{Code: "COLOR_MODE_CMYK", Label: "カラーモードがCMYKになっている", Description: "PDF提出時に確認します。印刷時の色再現性を確保するための項目です。"},
	{Code: "PHOTOS_EMBEDDED", Label: "写真がある場合は埋め込まれている", Description: "PDF内に写真がある場合に確認します。写真を使用していない場合は「対象外」を選択します。"},
	{Code: "LOGO_BACKGROUND_TRANSPARENT", Label: "ロゴデータの背景が透過されている", Description: "ロゴデータはPDFまたはPNGで提出できます。ロゴデータを含まない場合は「対象外」を選択します。"},
}

var adDataReviewChecklist = append(append([]SponsorshipContentChecklistItem{}, commonPDFReviewChecklist...), SponsorshipContentChecklistItem{
	Code:  "MEDIA_REQUIREMENTS_MET",
	Label: "契約した広告枠のサイズ・比率・枚数を満たしている",
	Description: "パンフレット: 1/8ページ 44×62mm (22:31)、1/4ページ 44×130mm (22:65)、1/2ページ 92×130mm (46:65)、1ページ 190×130mm (19:13)、2ページ見開き (190×130mm)×2。" +
		"ホームページ: 2:3。ステージ裏横断幕: 2378×841mm、1枚のデータ。総合研究棟横断幕: 4000×1000mm。うちわ: 指定テンプレート。SNS: 4:5の縦長、2～3枚。",
})

func sponsorshipContentReviewChecklist(kind string) []SponsorshipContentChecklistItem {
	if kind == "MATERIAL" {
		return commonPDFReviewChecklist
	}
	if kind == "AD_DATA" {
		return adDataReviewChecklist
	}
	return nil
}

type AdDataReviewInput struct {
	FileID string
	Items  map[string]string
}

type SponsorshipContentReviewWorkflow struct {
	Checklist   []SponsorshipContentChecklistItem       `json:"checklist"`
	Submissions []model.AdDataSubmission    `json:"submissions"`
	Events      []model.AdDataEvent `json:"events"`
}

type SponsorshipContentReviewResult struct {
	Status        string                      `json:"status"`
	SlackDelivery SlackDeliveryResult         `json:"slackDelivery"`
	Workflow      *SponsorshipContentReviewWorkflow `json:"workflow"`
}

func (s *SponsorshipContentService) GetReviewWorkflow(sponsorshipContentID string) (*SponsorshipContentReviewWorkflow, error) {
	if _, err := s.repo.GetByID(sponsorshipContentID); err != nil {
		return nil, err
	}

	var submissions []model.AdDataSubmission
	if err := db.DB.Where("sponsorship_content_id = ?", sponsorshipContentID).
		Preload("Files", func(q *gorm.DB) *gorm.DB { return q.Order("created_at ASC, id ASC") }).
		Preload("Reviews", func(q *gorm.DB) *gorm.DB { return q.Order("reviewed_at ASC, id ASC") }).
		Preload("Reviews.Items", func(q *gorm.DB) *gorm.DB { return q.Order("created_at ASC, id ASC") }).
		Order("submission_sequence ASC").Find(&submissions).Error; err != nil {
		return nil, err
	}

	var events []model.AdDataEvent
	if err := db.DB.Table("ad_data_events AS events").
		Select("events.*, users.name AS actor_name").
		Joins("LEFT JOIN users ON users.id = events.actor_id AND users.deleted_at IS NULL").
		Where("events.sponsorship_content_id = ?", sponsorshipContentID).
		Order("events.created_at ASC, events.id ASC").Scan(&events).Error; err != nil {
		return nil, err
	}

	checklist := []SponsorshipContentChecklistItem{}
	if len(submissions) > 0 {
		checklist = sponsorshipContentReviewChecklist(submissions[len(submissions)-1].Kind)
	}
	return &SponsorshipContentReviewWorkflow{
		Checklist:   checklist,
		Submissions: submissions,
		Events:      events,
	}, nil
}

func validateSponsorshipContentReviewInputs(files []model.AdDataFile, checklist []SponsorshipContentChecklistItem, inputs []AdDataReviewInput) (map[string]AdDataReviewInput, bool, []string, error) {
	if len(files) == 0 || len(inputs) != len(files) {
		return nil, false, nil, fmt.Errorf("%w: every file must be reviewed", ErrInvalidSponsorshipContentReview)
	}

	byFile := make(map[string]AdDataReviewInput, len(inputs))
	for _, input := range inputs {
		if input.FileID == "" {
			return nil, false, nil, fmt.Errorf("%w: fileId is required", ErrInvalidSponsorshipContentReview)
		}
		if _, duplicate := byFile[input.FileID]; duplicate {
			return nil, false, nil, fmt.Errorf("%w: duplicate fileId", ErrInvalidSponsorshipContentReview)
		}
		byFile[input.FileID] = input
	}

	allPassed := true
	missingLabels := make([]string, 0)
	for _, file := range files {
		input, ok := byFile[file.ID]
		if !ok || len(input.Items) != len(checklist) {
			return nil, false, nil, fmt.Errorf("%w: checklist is incomplete", ErrInvalidSponsorshipContentReview)
		}
		for _, definition := range checklist {
			result, exists := input.Items[definition.Code]
			if !exists {
				return nil, false, nil, fmt.Errorf("%w: checklist is incomplete", ErrInvalidSponsorshipContentReview)
			}
			if result != ReviewItemPass && result != ReviewItemFail && result != ReviewItemNotApplicable {
				return nil, false, nil, fmt.Errorf("%w: invalid checklist result", ErrInvalidSponsorshipContentReview)
			}
			if result == ReviewItemFail {
				allPassed = false
				missingLabels = append(missingLabels, file.DriveFileName+": "+definition.Label)
			}
		}
	}
	return byFile, allPassed, missingLabels, nil
}

func (s *SponsorshipContentService) ReviewSubmission(sponsorshipContentID, submissionID, reviewerID, note string, inputs []AdDataReviewInput) (*SponsorshipContentReviewResult, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > MaxSponsorshipContentReviewNoteLength {
		return nil, fmt.Errorf("%w: note must be at most %d characters", ErrInvalidSponsorshipContentReview, MaxSponsorshipContentReviewNoteLength)
	}
	var reviewNote *string
	if note != "" {
		reviewNote = &note
	}
	targetStatus := ""
	companyID := ""
	missingItems := make([]string, 0)
	err := db.WithTx(func(tx *gorm.DB) error {
		if err := ensureSponsorshipContentActiveYear(tx, sponsorshipContentID); err != nil {
			return err
		}

		var menu model.SponsorshipContent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&menu, "id = ?", sponsorshipContentID).Error; err != nil {
			return err
		}
		var current model.AdDataSubmission
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("sponsorship_content_id = ?", sponsorshipContentID).
			Order("submission_sequence DESC").First(&current).Error; err != nil {
			return err
		}
		if current.ID != submissionID || current.ReviewStatus != "PENDING" || current.Kind == "FINAL_DATA" {
			return fmt.Errorf("%w: submission is not reviewable", ErrInvalidSponsorshipContentReview)
		}

		var files []model.AdDataFile
		if err := tx.Where("submission_id = ?", submissionID).
			Order("created_at ASC, id ASC").Find(&files).Error; err != nil {
			return err
		}
		checklist := sponsorshipContentReviewChecklist(current.Kind)
		byFile, allPassed, missingLabels, err := validateSponsorshipContentReviewInputs(files, checklist, inputs)
		if err != nil {
			return err
		}
		missingItems = missingLabels
		if note != "" {
			allPassed = false
		}

		now := time.Now()
		for _, file := range files {
			input := byFile[file.ID]
			result := "APPROVED"
			for _, itemResult := range input.Items {
				if itemResult == ReviewItemFail {
					result = "CHANGES_REQUESTED"
					break
				}
			}
			review := &model.AdDataReview{
				SubmissionID:            submissionID,
				AdDataFileID: file.ID,
				ReviewerID:              optionalUserID(reviewerID),
				Result:                  result,
				ReviewedAt:              now,
			}
			if err := tx.Create(review).Error; err != nil {
				return err
			}
			for _, definition := range checklist {
				item := &model.AdDataReviewItem{
					ReviewID: review.ID, ItemCode: definition.Code, Label: definition.Label,
					Result: input.Items[definition.Code],
				}
				if err := tx.Create(item).Error; err != nil {
					return err
				}
			}
		}

		reviewStatus := "CHANGES_REQUESTED"
		targetStatus = "WAITING"
		if allPassed {
			reviewStatus = "APPROVED"
			targetStatus = "COMPLETED"
			if menu.ProductionSource != nil && *menu.ProductionSource == "INTERNAL" {
				targetStatus = "MATERIAL_COMPLETED"
			}
		}
		if err := tx.Model(&current).Updates(map[string]interface{}{
			"review_status":  reviewStatus,
			"review_note":    reviewNote,
			"reviewed_by_id": optionalUserID(reviewerID),
			"reviewed_at":    now,
		}).Error; err != nil {
			return err
		}
		if err := tx.Model(&menu).Update("status", targetStatus).Error; err != nil {
			return err
		}

		logContext, err := loadSponsorshipContentFileLogContext(tx, sponsorshipContentID)
		if err != nil {
			return err
		}
		if menu.Status != targetStatus {
			if err := writeActivityLog(tx, logContext.CompanyID, reviewerID, model.EventSponsorshipContentStatusUpdated,
				sponsorshipContentStatusLogMessage(logContext.MenuName, menu.Status, targetStatus)); err != nil {
				return err
			}
		}
		companyID = logContext.CompanyID
		details, _ := json.Marshal(map[string]interface{}{
			"result": reviewStatus, "status": targetStatus, "missingItems": missingLabels, "note": note,
		})
		return tx.Create(&model.AdDataEvent{
			SponsorshipContentID: sponsorshipContentID,
			SubmissionID:   &submissionID,
			EventType:      "SUBMISSION_REVIEWED",
			ActorID:        optionalUserID(reviewerID),
			Details:        details,
		}).Error
	})
	if err != nil {
		return nil, err
	}

	delivery := SlackDeliveryResult{Status: "NOT_REQUIRED"}
	if len(missingItems) > 0 || note != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		delivery = NotifyAssigneeReviewChanges(ctx, companyID, missingItems, note)
		cancel()
		details, _ := json.Marshal(map[string]interface{}{
			"status": delivery.Status, "reason": delivery.Reason,
			"missingItems": missingItems, "note": note,
		})
		// The review and status transition are already committed before Slack is
		// called. Recording the delivery result is therefore best-effort: a
		// temporary DB failure here is logged but must not make a successful
		// review appear to have failed. If delivery-event audit durability becomes
		// mandatory, move this follow-up to a transactional outbox with retries.
		if err := db.DB.Create(&model.AdDataEvent{
			SponsorshipContentID: sponsorshipContentID,
			SubmissionID:   &submissionID,
			EventType:      "SLACK_NOTIFICATION_" + delivery.Status,
			ActorID:        optionalUserID(reviewerID),
			Details:        details,
		}).Error; err != nil {
			log.Printf("record contract menu Slack delivery: %v", err)
		}
	}

	workflow, err := s.GetReviewWorkflow(sponsorshipContentID)
	if err != nil {
		return nil, err
	}
	return &SponsorshipContentReviewResult{Status: targetStatus, SlackDelivery: delivery, Workflow: workflow}, nil
}
