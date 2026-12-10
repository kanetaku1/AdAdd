package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/repository"
	"github.com/kanetaku1/AdAdd/apps/api/internal/service"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterActivityLogRoutes(e *echo.Echo) {
	r := e.Group("")
	// 活動記録 is sales history: Finance-only and no-Role Users do not need it
	// (UC-14, spec/api.md#Authorization Matrix, Issue #167).
	r.Use(RequireRoles("SPONSORSHIP_MEMBER", "ADVISOR", "ADVERTISEMENT_MANAGER", "ADMINISTRATOR"))
	r.GET("/yearly-companies/:id/activity-logs", listActivityLogs)
	r.POST("/yearly-companies/:id/activity-logs", createManualNote)
	r.PATCH("/activity-logs/:id", updateManualNote)
	r.DELETE("/activity-logs/:id", deleteManualNote)
}

func listActivityLogs(c echo.Context) error {
	ycId := c.Param("id")
	svc := service.NewActivityLogService()
	list, err := svc.ListByYearlyCompany(ycId)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": list, "message": "success"})
}

func createManualNote(c echo.Context) error {
	ycID := c.Param("id")
	userID, _ := c.Get("userId").(string)

	var input service.CreateManualNoteInput
	if err := c.Bind(&input); err != nil {
		return respondBadRequest(c, "invalid request body")
	}

	svc := service.NewActivityLogService()
	al, err := svc.CreateManualNote(ycID, userID, input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidContactMethod),
			errors.Is(err, service.ErrMessageRequired),
			errors.Is(err, service.ErrMessageTooLong),
			errors.Is(err, service.ErrNextContactDatePast):
			return respondBadRequest(c, err.Error())
		default:
			return respondInternalServerError(c, err)
		}
	}

	resp := activityLogToResponse(al, userID)
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": resp, "message": "success"})
}

func updateManualNote(c echo.Context) error {
	id := c.Param("id")
	userID, _ := c.Get("userId").(string)

	var raw json.RawMessage
	if err := c.Bind(&raw); err != nil {
		return respondBadRequest(c, "invalid request body")
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return respondBadRequest(c, "invalid request body")
	}

	var input service.UpdateManualNoteInput
	if v, ok := fields["contactMethod"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err == nil {
			input.ContactMethod = &s
		}
	}
	if v, ok := fields["message"]; ok {
		var s string
		if err := json.Unmarshal(v, &s); err == nil {
			input.Message = &s
		}
	}
	if v, ok := fields["nextContactDate"]; ok {
		if string(v) == "null" {
			input.ClearNextDate = true
		} else {
			var s string
			if err := json.Unmarshal(v, &s); err == nil {
				input.NextContactDate = &s
			}
		}
	}

	svc := service.NewActivityLogService()
	al, err := svc.UpdateManualNote(id, userID, input)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return respondNotFound(c, "activity log not found")
		case errors.Is(err, service.ErrNotManualNote),
			errors.Is(err, service.ErrNotAuthor):
			return respondForbidden(c, err.Error())
		case errors.Is(err, service.ErrInvalidContactMethod),
			errors.Is(err, service.ErrMessageRequired),
			errors.Is(err, service.ErrMessageTooLong),
			errors.Is(err, service.ErrNextContactDatePast):
			return respondBadRequest(c, err.Error())
		default:
			return respondInternalServerError(c, err)
		}
	}

	resp := activityLogToResponse(al, userID)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": resp, "message": "success"})
}

func deleteManualNote(c echo.Context) error {
	id := c.Param("id")
	userID, _ := c.Get("userId").(string)

	svc := service.NewActivityLogService()
	err := svc.DeleteManualNote(id, userID)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return respondNotFound(c, "activity log not found")
		case errors.Is(err, service.ErrNotManualNote),
			errors.Is(err, service.ErrNotAuthor):
			return respondForbidden(c, err.Error())
		default:
			return respondInternalServerError(c, err)
		}
	}
	return c.NoContent(http.StatusNoContent)
}

func activityLogToResponse(al *model.ActivityLog, actorID string) map[string]interface{} {
	var createdByName *string
	if user, err := repository.NewUserRepository().GetByID(actorID); err == nil {
		createdByName = &user.Name
	}

	return map[string]interface{}{
		"id":              al.ID,
		"yearlyCompanyId": al.YearlyCompanyID,
		"eventType":       al.Action,
		"message":         al.Description,
		"contactMethod":   al.ContactMethod,
		"nextContactDate": al.NextContactDate,
		"createdAt":       al.CreatedAt,
		"updatedAt":       al.UpdatedAt,
		"createdById":     al.UserID,
		"createdByName":   createdByName,
	}
}
