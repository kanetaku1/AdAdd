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

func RegisterYearlyUserRoutes(e *echo.Echo) {
	r := e.Group("")
	r.GET("/years/:yearId/yearly-users", listYearlyUsers)
	r.GET("/yearly-users/:id", getYearlyUser)

	rAdmin := e.Group("")
	rAdmin.Use(RequireRoles("ADMINISTRATOR"))
	rAdmin.POST("/years/:yearId/yearly-users", createYearlyUser)
	rAdmin.PATCH("/yearly-users/:id", updateYearlyUser)
	rAdmin.PUT("/yearly-users/:id/roles", setYearlyUserRoles)
}

func listYearlyUsers(c echo.Context) error {
	yearID := c.Param("yearId")
	svc := service.NewYearlyUserService()
	list, err := svc.ListByYear(yearID)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": list, "message": "success"})
}

func getYearlyUser(c echo.Context) error {
	id := c.Param("id")
	svc := service.NewYearlyUserService()
	u, err := svc.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "yearly user not found")
		}
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": u, "message": "success"})
}

func createYearlyUser(c echo.Context) error {
	yearID := c.Param("yearId")
	var req model.YearlyUser
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Name) == "" {
		return respondBadRequest(c, "name is required")
	}
	if strings.TrimSpace(req.Email) == "" {
		return respondBadRequest(c, "email is required")
	}
	if strings.TrimSpace(req.UserMasterID) == "" {
		return respondBadRequest(c, "userMasterId is required")
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.YearID = yearID
	svc := service.NewYearlyUserService()
	if err := svc.Create(&req); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": req, "message": "created"})
}

func updateYearlyUser(c echo.Context) error {
	id := c.Param("id")
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		SlackID  string `json:"slackId"`
		IsActive *bool  `json:"isActive"`
	}
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if strings.TrimSpace(req.Name) == "" {
		return respondBadRequest(c, "name is required")
	}
	if strings.TrimSpace(req.Email) == "" {
		return respondBadRequest(c, "email is required")
	}
	svc := service.NewYearlyUserService()
	existing, err := svc.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "yearly user not found")
		}
		return respondInternalServerError(c, err)
	}
	existing.Name = strings.TrimSpace(req.Name)
	existing.Email = strings.TrimSpace(req.Email)
	existing.SlackID = req.SlackID
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	svcU := service.NewYearlyUserService()
	if err := svcU.Update(&existing.YearlyUser); err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": existing, "message": "updated"})
}

func setYearlyUserRoles(c echo.Context) error {
	id := c.Param("id")
	var req struct {
		RoleIDs []string `json:"roleIds"`
	}
	if err := c.Bind(&req); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	svc := service.NewYearlyUserService()
	if _, err := svc.GetByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return respondNotFound(c, "yearly user not found")
		}
		return respondInternalServerError(c, err)
	}
	if err := svc.SetRoles(id, req.RoleIDs); err != nil {
		return respondInternalServerError(c, err)
	}
	updated, err := svc.GetByID(id)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": updated, "message": "updated"})
}
