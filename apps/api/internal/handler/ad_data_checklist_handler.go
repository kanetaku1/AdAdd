package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/service"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func RegisterAdDataChecklistRoutes(e *echo.Echo) {
	r := e.Group("")
	r.GET("/years/:yearId/ad-data-checklists", listAdDataChecklists)

	rAdmin := e.Group("")
	rAdmin.Use(RequireRoles("ADVERTISEMENT_MANAGER", "ADMINISTRATOR"))
	rAdmin.POST("/years/:yearId/ad-data-checklists", createAdDataChecklist)
	rAdmin.PATCH("/ad-data-checklists/:id", updateAdDataChecklist)
	rAdmin.DELETE("/ad-data-checklists/:id", deleteAdDataChecklist)
}

func listAdDataChecklists(c echo.Context) error {
	yearID := c.Param("yearId")
	svc := service.NewAdDataChecklistService()
	list, err := svc.ListByYear(yearID)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": list, "message": "success"})
}

func createAdDataChecklist(c echo.Context) error {
	yearID := c.Param("yearId")
	var req model.AdDataChecklist
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Code) == "" {
		return respondBadRequest(c, "code is required")
	}
	if strings.TrimSpace(req.Label) == "" {
		return respondBadRequest(c, "label is required")
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Label = strings.TrimSpace(req.Label)
	req.YearID = yearID
	svc := service.NewAdDataChecklistService()
	if err := svc.Create(&req); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": req, "message": "created"})
}

func updateAdDataChecklist(c echo.Context) error {
	id := c.Param("id")
	var req struct {
		Code        string `json:"code"`
		Label       string `json:"label"`
		Description string `json:"description"`
		IsActive    bool   `json:"isActive"`
	}
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Code) == "" {
		return respondBadRequest(c, "code is required")
	}
	if strings.TrimSpace(req.Label) == "" {
		return respondBadRequest(c, "label is required")
	}
	svc := service.NewAdDataChecklistService()
	existing, err := svc.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "ad data checklist not found")
		}
		return respondInternalServerError(c, err)
	}
	existing.Code = strings.TrimSpace(req.Code)
	existing.Label = strings.TrimSpace(req.Label)
	existing.Description = req.Description
	existing.IsActive = req.IsActive
	if err := svc.Update(existing); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": existing, "message": "updated"})
}

func deleteAdDataChecklist(c echo.Context) error {
	id := c.Param("id")
	svc := service.NewAdDataChecklistService()
	if err := svc.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "ad data checklist not found")
		}
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"message": "deleted"})
}
