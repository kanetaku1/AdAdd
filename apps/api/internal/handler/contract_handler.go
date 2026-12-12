package handler

import (
	"errors"
	"net/http"

	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func RegisterConfirmedSponsorshipRoutes(e *echo.Echo) {
	r := e.Group("")
	r.GET("/companies/:id/confirmed-sponsorship", getContractByCompany)
	rc := e.Group("")
	rc.Use(RequireRoles("SPONSORSHIP_MEMBER", "ADMINISTRATOR"))
	rc.POST("/companies/:id/confirmed-sponsorship", createContract)
	rc.PATCH("/confirmed-sponsorships/:confirmedSponsorshipId", updateContract)
}

func getContractByCompany(c echo.Context) error {
	id := c.Param("id")
	svc := service.NewConfirmedSponsorshipService()
	ct, err := svc.GetByCompanyID(id)
	if err != nil {
		return respondNotFound(c, "contract not found")
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": ct, "message": "success"})
}

// sponsorshipContentRequest is one Contract Menu line in Create Contract and
// Add Contract Menu (spec/api.md#Add Contract Menu).
type sponsorshipContentRequest struct {
	SponsorshipMenuID  string           `json:"sponsorshipMenuId"`
	Quantity           int              `json:"quantity"`
	UnitPrice          *decimal.Decimal `json:"unitPrice"`
	IsGoodsSponsorship bool             `json:"isGoodsSponsorship"`
	ProductionSource     *string          `json:"productionSource"`
	Remarks            string           `json:"remarks"`
}

func (r sponsorshipContentRequest) toInput() service.SponsorshipContentInput {
	return service.SponsorshipContentInput{
		SponsorshipMenuID:  r.SponsorshipMenuID,
		Quantity:           r.Quantity,
		UnitPrice:          r.UnitPrice,
		IsGoodsSponsorship: r.IsGoodsSponsorship,
		ProductionSource:     r.ProductionSource,
		Remarks:            r.Remarks,
	}
}

func createContract(c echo.Context) error {
	companyID := c.Param("id")
	// A request-only struct: totalAmount and id are never accepted from
	// the client (spec/api.md#Create Contract).
	var body struct {
		ConfirmedDate  *model.Date           `json:"confirmedDate"`
		Remarks       string                `json:"remarks"`
		SponsorshipContents []sponsorshipContentRequest `json:"sponsorshipContents"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}

	input := service.ContractCreationInput{
		CompanyID: companyID,
		ConfirmedDate:    body.ConfirmedDate,
		Remarks:         body.Remarks,
		SponsorshipContents:   make([]service.SponsorshipContentInput, 0, len(body.SponsorshipContents)),
	}
	for _, menu := range body.SponsorshipContents {
		input.SponsorshipContents = append(input.SponsorshipContents, menu.toInput())
	}
	actorID, _ := c.Get("userId").(string)
	created, err := service.NewConfirmedSponsorshipService().CreateWithMenus(input, actorID)
	if err != nil {
		return respondContractWriteError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": created, "message": "created"})
}

func updateContract(c echo.Context) error {
	var body struct {
		ConfirmedDate *model.Date `json:"confirmedDate"`
		Remarks      *string     `json:"remarks"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	// totalAmount remains server-owned

	actorID, _ := c.Get("userId").(string)
	updated, err := service.NewConfirmedSponsorshipService().Update(c.Param("confirmedSponsorshipId"), service.ContractUpdateInput{
		ConfirmedDate: body.ConfirmedDate,
		Remarks:      body.Remarks,
	}, actorID)
	if err != nil {
		return respondContractWriteError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": updated, "message": "updated"})
}

// respondContractWriteError maps the business errors of contract and
// Contract Menu writes to 404 / 400 / 409 (Issue #165); anything else is 500.
func respondContractWriteError(c echo.Context, err error) error {
	var invalidProductionSource *service.InvalidProductionSourceError
	switch {
	case errors.Is(err, service.ErrCompanyNotFound):
		return respondNotFound(c, "年度別企業が見つかりません")
	case errors.Is(err, service.ErrContractNotFound):
		return respondNotFound(c, "契約が見つかりません")
	case errors.Is(err, gorm.ErrRecordNotFound):
		return respondNotFound(c, "契約メニューが見つかりません")
	case errors.Is(err, service.ErrSponsorshipContentsRequired):
		return respondBadRequest(c, "協賛メニューを1件以上指定してください")
	case errors.As(err, &invalidProductionSource):
		return respondBadRequest(c, invalidProductionSource.Message)
	case errors.Is(err, service.ErrInvalidSponsorshipContent):
		return respondBadRequest(c, "契約メニューの入力が不正です: "+err.Error())
	case errors.Is(err, service.ErrSponsorshipMenuNotFound):
		return respondBadRequest(c, "協賛メニューが見つかりません: "+err.Error())
	case errors.Is(err, service.ErrSponsorshipMenuYearMismatch):
		return respondBadRequest(c, "契約と異なる年度の協賛メニューは追加できません: "+err.Error())
	case errors.Is(err, service.ErrContractExists):
		return respondConflict(c, "この企業には既に契約が存在します")
	case errors.Is(err, service.ErrSponsorshipMenuInactive):
		return respondConflict(c, "無効になっている協賛メニューは追加できません: "+err.Error())
	case errors.Is(err, service.ErrPastYearReadOnly):
		return respondConflict(c, err.Error())
	case errors.Is(err, service.ErrConfirmedPaymentAmountMismatch):
		return respondConflict(c, "入金確認済みのため、契約金額が変わる変更はできません")
	default:
		return respondInternalServerError(c, err)
	}
}
