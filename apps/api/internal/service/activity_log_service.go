package service

import (
	"errors"
	"strings"
	"time"

	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
)

var (
	ErrInvalidContactMethod = errors.New("contactMethod must be EMAIL, PHONE, VISIT, or OTHER")
	ErrMessageRequired      = errors.New("message is required (1–500 characters)")
	ErrMessageTooLong       = errors.New("message must not exceed 500 characters")
	ErrNextContactDatePast  = errors.New("nextContactDate must be today or later")
	ErrNotManualNote        = errors.New("only MANUAL_NOTE entries can be edited or deleted")
	ErrNotAuthor            = errors.New("only the author can edit or delete this entry")
)

var validContactMethods = map[string]bool{
	"EMAIL": true, "PHONE": true, "VISIT": true, "OTHER": true,
}

type ActivityLogService struct {
	repo *repository.ActivityLogRepository
}

func NewActivityLogService() *ActivityLogService {
	return &ActivityLogService{repo: repository.NewActivityLogRepository()}
}

func (s *ActivityLogService) Create(al *model.ActivityLog) error { return s.repo.Create(al) }

func (s *ActivityLogService) ListByYearlyCompany(yearlyCompanyId string) ([]model.ActivityLogResponse, error) {
	return s.repo.ListByYearlyCompany(yearlyCompanyId)
}

type CreateManualNoteInput struct {
	ContactMethod   string  `json:"contactMethod"`
	Message         string  `json:"message"`
	NextContactDate *string `json:"nextContactDate"`
}

func (s *ActivityLogService) CreateManualNote(yearlyCompanyID, userID string, input CreateManualNoteInput) (*model.ActivityLog, error) {
	if !validContactMethods[input.ContactMethod] {
		return nil, ErrInvalidContactMethod
	}
	msg := strings.TrimSpace(input.Message)
	if msg == "" {
		return nil, ErrMessageRequired
	}
	if len([]rune(msg)) > 500 {
		return nil, ErrMessageTooLong
	}

	al := &model.ActivityLog{
		YearlyCompanyID: yearlyCompanyID,
		UserID:          userID,
		Action:          model.EventManualNote,
		Description:     msg,
		ContactMethod:   &input.ContactMethod,
	}

	if input.NextContactDate != nil && *input.NextContactDate != "" {
		d, err := model.ParseDate(*input.NextContactDate)
		if err != nil {
			return nil, ErrNextContactDatePast
		}
		today := time.Now().In(time.FixedZone("Asia/Tokyo", 9*60*60)).Truncate(24 * time.Hour)
		if d.Time().Before(today) {
			return nil, ErrNextContactDatePast
		}
		al.NextContactDate = &d
	}

	if err := s.repo.Create(al); err != nil {
		return nil, err
	}
	return al, nil
}

type UpdateManualNoteInput struct {
	ContactMethod   *string `json:"contactMethod"`
	Message         *string `json:"message"`
	NextContactDate *string `json:"nextContactDate"`
	ClearNextDate   bool
}

func (s *ActivityLogService) UpdateManualNote(id, userID string, input UpdateManualNoteInput) (*model.ActivityLog, error) {
	al, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if al.Action != model.EventManualNote {
		return nil, ErrNotManualNote
	}
	if al.UserID != userID {
		return nil, ErrNotAuthor
	}

	if input.ContactMethod != nil {
		if !validContactMethods[*input.ContactMethod] {
			return nil, ErrInvalidContactMethod
		}
		al.ContactMethod = input.ContactMethod
	}
	if input.Message != nil {
		msg := strings.TrimSpace(*input.Message)
		if msg == "" {
			return nil, ErrMessageRequired
		}
		if len([]rune(msg)) > 500 {
			return nil, ErrMessageTooLong
		}
		al.Description = msg
	}
	if input.ClearNextDate {
		al.NextContactDate = nil
	} else if input.NextContactDate != nil && *input.NextContactDate != "" {
		d, err := model.ParseDate(*input.NextContactDate)
		if err != nil {
			return nil, ErrNextContactDatePast
		}
		today := time.Now().In(time.FixedZone("Asia/Tokyo", 9*60*60)).Truncate(24 * time.Hour)
		if d.Time().Before(today) {
			return nil, ErrNextContactDatePast
		}
		al.NextContactDate = &d
	}

	now := time.Now()
	al.UpdatedAt = &now
	if err := s.repo.Update(al); err != nil {
		return nil, err
	}
	return al, nil
}

func (s *ActivityLogService) DeleteManualNote(id, userID string) error {
	al, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if al.Action != model.EventManualNote {
		return ErrNotManualNote
	}
	if al.UserID != userID {
		return ErrNotAuthor
	}
	return s.repo.SoftDelete(al)
}
