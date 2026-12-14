package handler

import (
	"errors"
	"net/http"

	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const pastYearReadOnlyMessage = "過去の年度は閲覧のみです"

func PastYearWriteGuard(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		yearID, scoped, err := pastYearIDForRequest(c)
		if err != nil {
			return respondInternalServerError(c, err)
		}
		if !scoped || yearID == "" {
			return next(c)
		}

		active, found, err := isActiveYear(yearID)
		if err != nil {
			return respondInternalServerError(c, err)
		}
		if found && !active {
			return respondConflict(c, pastYearReadOnlyMessage)
		}
		return next(c)
	}
}

func RejectPastYearWrite(c echo.Context, yearID string) (bool, error) {
	active, found, err := isActiveYear(yearID)
	if err != nil {
		return false, respondInternalServerError(c, err)
	}
	if found && !active {
		return false, respondConflict(c, pastYearReadOnlyMessage)
	}
	return true, nil
}

func pastYearIDForRequest(c echo.Context) (string, bool, error) {
	if c.Request().Method == http.MethodGet ||
		c.Request().Method == http.MethodHead ||
		c.Request().Method == http.MethodOptions {
		return "", false, nil
	}

	path := c.Path()
	switch path {
	case "/years/:yearId":
		if c.Request().Method == http.MethodPatch {
			return c.Param("yearId"), true, nil
		}
	case "/years/:yearId/document-issuer",
		"/years/:yearId/companies",
		"/years/:yearId/sponsorship-menus",
		"/years/:yearId/sponsorship-menus/copy-from-previous-year",
		"/years/:yearId/yearly-users",
		"/years/:yearId/production-departments",
		"/years/:yearId/ad-data-checklists":
		return c.Param("yearId"), true, nil
	case "/companies/:id/company-status",
		"/companies/:id/phase",
		"/companies/:id/progress",
		"/companies/:id/company-contact",
		"/companies/:id/assignments",
		"/companies/:id/confirmed-sponsorship",
		"/companies/:id/activity-logs":
		yearID, err := companyYearID(c.Param("id"))
		return yearID, true, err
	case "/confirmed-sponsorships/:confirmedSponsorshipId",
		"/confirmed-sponsorships/:confirmedSponsorshipId/sponsorship-contents",
		"/confirmed-sponsorships/:confirmedSponsorshipId/payment":
		yearID, err := contractYearID(c.Param("confirmedSponsorshipId"))
		return yearID, true, err
	case "/payments/:paymentId":
		yearID, err := paymentYearID(c.Param("paymentId"))
		return yearID, true, err
	case "/sponsorship-contents/:id",
		"/sponsorship-contents/:id/status",
		"/sponsorship-contents/:id/production",
		"/sponsorship-contents/:id/drive-upload",
		"/sponsorship-contents/:id/production/files",
		"/sponsorship-contents/:id/production/files/:fileId",
		"/sponsorship-contents/:id/files/:fileId":
		yearID, err := sponsorshipContentYearID(c.Param("id"))
		return yearID, true, err
	case "/activity-logs/:id":
		yearID, err := activityLogYearID(c.Param("id"))
		return yearID, true, err
	case "/sponsorship-menus/:menuId":
		yearID, err := sponsorshipMenuYearID(c.Param("menuId"))
		return yearID, true, err
	case "/yearly-users/:id",
		"/yearly-users/:id/roles":
		yearID, err := yearlyUserYearID(c.Param("id"))
		return yearID, true, err
	case "/production-departments/:id":
		yearID, err := productionDepartmentYearID(c.Param("id"))
		return yearID, true, err
	case "/ad-data-checklists/:id":
		yearID, err := adDataChecklistYearID(c.Param("id"))
		return yearID, true, err
	case "/advisor-assignments/:id":
		yearID, err := advisorAssignmentYearID(c.Param("id"))
		return yearID, true, err
	}
	return "", false, nil
}

func isActiveYear(yearID string) (bool, bool, error) {
	var row struct {
		IsActive bool `gorm:"column:is_active"`
	}
	err := db.DB.Table("years").
		Select("is_active").
		Where("id = ? AND deleted_at IS NULL", yearID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return row.IsActive, true, nil
}

func companyYearID(companyID string) (string, error) {
	var yearID string
	err := db.DB.Table("companies").
		Select("year_id").
		Where("id = ? AND deleted_at IS NULL", companyID).
		Scan(&yearID).Error
	return yearID, err
}

func contractYearID(contractID string) (string, error) {
	var yearID string
	err := db.DB.Table("confirmed_sponsorships").
		Select("companies.year_id").
		Joins("JOIN companies ON companies.id = confirmed_sponsorships.company_id AND companies.deleted_at IS NULL").
		Where("confirmed_sponsorships.id = ? AND confirmed_sponsorships.deleted_at IS NULL", contractID).
		Scan(&yearID).Error
	return yearID, err
}

func paymentYearID(paymentID string) (string, error) {
	var yearID string
	err := db.DB.Table("payments").
		Select("companies.year_id").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.id = payments.confirmed_sponsorship_id AND confirmed_sponsorships.deleted_at IS NULL").
		Joins("JOIN companies ON companies.id = confirmed_sponsorships.company_id AND companies.deleted_at IS NULL").
		Where("payments.id = ? AND payments.deleted_at IS NULL", paymentID).
		Scan(&yearID).Error
	return yearID, err
}

func sponsorshipContentYearID(sponsorshipContentID string) (string, error) {
	var yearID string
	err := db.DB.Table("sponsorship_contents").
		Select("companies.year_id").
		Joins("JOIN confirmed_sponsorships ON confirmed_sponsorships.id = sponsorship_contents.confirmed_sponsorship_id AND confirmed_sponsorships.deleted_at IS NULL").
		Joins("JOIN companies ON companies.id = confirmed_sponsorships.company_id AND companies.deleted_at IS NULL").
		Where("sponsorship_contents.id = ? AND sponsorship_contents.deleted_at IS NULL", sponsorshipContentID).
		Scan(&yearID).Error
	return yearID, err
}

func sponsorshipMenuYearID(menuID string) (string, error) {
	var yearID string
	err := db.DB.Table("sponsorship_menus").
		Select("year_id").
		Where("id = ? AND deleted_at IS NULL", menuID).
		Scan(&yearID).Error
	return yearID, err
}

func yearlyUserYearID(yearlyUserID string) (string, error) {
	var yearID string
	err := db.DB.Table("yearly_users").
		Select("year_id").
		Where("id = ? AND deleted_at IS NULL", yearlyUserID).
		Scan(&yearID).Error
	return yearID, err
}

func productionDepartmentYearID(departmentID string) (string, error) {
	var yearID string
	err := db.DB.Table("production_departments").
		Select("year_id").
		Where("id = ? AND deleted_at IS NULL", departmentID).
		Scan(&yearID).Error
	return yearID, err
}

func adDataChecklistYearID(checklistID string) (string, error) {
	var yearID string
	err := db.DB.Table("ad_data_checklists").
		Select("year_id").
		Where("id = ? AND deleted_at IS NULL", checklistID).
		Scan(&yearID).Error
	return yearID, err
}

func advisorAssignmentYearID(assignmentID string) (string, error) {
	var yearID string
	err := db.DB.Table("advisor_assignments").
		Select("year_id").
		Where("id = ? AND deleted_at IS NULL", assignmentID).
		Scan(&yearID).Error
	return yearID, err
}

func activityLogYearID(activityLogID string) (string, error) {
	var yearID string
	err := db.DB.Table("activity_logs").
		Select("companies.year_id").
		Joins("JOIN companies ON companies.id = activity_logs.company_id AND companies.deleted_at IS NULL").
		Where("activity_logs.id = ? AND activity_logs.deleted_at IS NULL", activityLogID).
		Scan(&yearID).Error
	return yearID, err
}
