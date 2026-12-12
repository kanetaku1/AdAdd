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

func RegisterSponsorshipMenuMasterRoutes(e *echo.Echo) {
	r := e.Group("")
	r.GET("/sponsorship-menu-masters", listSponsorshipMenuMasters)
	r.GET("/sponsorship-menu-masters/:id", getSponsorshipMenuMaster)

	rAdmin := e.Group("")
	rAdmin.Use(RequireRoles("ADVERTISEMENT_MANAGER", "ADMINISTRATOR"))
	rAdmin.POST("/sponsorship-menu-masters", createSponsorshipMenuMaster)
	rAdmin.PATCH("/sponsorship-menu-masters/:id", updateSponsorshipMenuMaster)
	rAdmin.DELETE("/sponsorship-menu-masters/:id", deleteSponsorshipMenuMaster)
}

func listSponsorshipMenuMasters(c echo.Context) error {
	svc := service.NewSponsorshipMenuMasterService()
	list, err := svc.List()
	if err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": list, "message": "success"})
}

func getSponsorshipMenuMaster(c echo.Context) error {
	id := c.Param("id")
	svc := service.NewSponsorshipMenuMasterService()
	m, err := svc.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "sponsorship menu master not found")
		}
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": m, "message": "success"})
}

func createSponsorshipMenuMaster(c echo.Context) error {
	var req model.SponsorshipMenuMaster
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Name) == "" {
		return respondBadRequest(c, "name is required")
	}
	req.Name = strings.TrimSpace(req.Name)
	svc := service.NewSponsorshipMenuMasterService()
	if err := svc.Create(&req); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": req, "message": "created"})
}

func updateSponsorshipMenuMaster(c echo.Context) error {
	id := c.Param("id")
	var req struct {
		Name               string  `json:"name"`
		DefaultPrice       *string `json:"defaultPrice"`
		RequiresSubmission *bool   `json:"requiresSubmission"`
		MaxQuantity        *int    `json:"maxQuantity"`
	}
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Name) == "" {
		return respondBadRequest(c, "name is required")
	}
	svc := service.NewSponsorshipMenuMasterService()
	existing, err := svc.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "sponsorship menu master not found")
		}
		return respondInternalServerError(c, err)
	}
	existing.Name = strings.TrimSpace(req.Name)
	if req.RequiresSubmission != nil {
		existing.RequiresSubmission = *req.RequiresSubmission
	}
	existing.MaxQuantity = req.MaxQuantity
	if err := svc.Update(existing); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": existing, "message": "updated"})
}

func deleteSponsorshipMenuMaster(c echo.Context) error {
	id := c.Param("id")
	svc := service.NewSponsorshipMenuMasterService()
	if err := svc.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "sponsorship menu master not found")
		}
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"message": "deleted"})
}
