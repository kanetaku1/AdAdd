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

func RegisterProductionDepartmentRoutes(e *echo.Echo) {
	r := e.Group("")
	r.GET("/years/:yearId/production-departments", listProductionDepartments)

	rAdmin := e.Group("")
	rAdmin.Use(RequireRoles("ADVERTISEMENT_MANAGER", "ADMINISTRATOR"))
	rAdmin.POST("/years/:yearId/production-departments", createProductionDepartment)
	rAdmin.PATCH("/production-departments/:id", updateProductionDepartment)
	rAdmin.DELETE("/production-departments/:id", deleteProductionDepartment)
}

func listProductionDepartments(c echo.Context) error {
	yearID := c.Param("yearId")
	svc := service.NewProductionDepartmentService()
	list, err := svc.ListByYear(yearID)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": list, "message": "success"})
}

func createProductionDepartment(c echo.Context) error {
	yearID := c.Param("yearId")
	var req model.ProductionDepartment
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Name) == "" {
		return respondBadRequest(c, "name is required")
	}
	req.Name = strings.TrimSpace(req.Name)
	req.YearID = yearID
	svc := service.NewProductionDepartmentService()
	if err := svc.Create(&req); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": req, "message": "created"})
}

func updateProductionDepartment(c echo.Context) error {
	id := c.Param("id")
	var req struct {
		Name     string `json:"name"`
		IsActive bool   `json:"isActive"`
	}
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Name) == "" {
		return respondBadRequest(c, "name is required")
	}
	svc := service.NewProductionDepartmentService()
	existing, err := svc.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "production department not found")
		}
		return respondInternalServerError(c, err)
	}
	existing.Name = strings.TrimSpace(req.Name)
	existing.IsActive = req.IsActive
	if err := svc.Update(existing); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": existing, "message": "updated"})
}

func deleteProductionDepartment(c echo.Context) error {
	id := c.Param("id")
	svc := service.NewProductionDepartmentService()
	if err := svc.Delete(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "production department not found")
		}
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"message": "deleted"})
}
