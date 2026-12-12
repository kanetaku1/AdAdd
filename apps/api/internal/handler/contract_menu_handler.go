package handler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/kanetaku1/AdAdd/apps/api/internal/label"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"google.golang.org/api/drive/v3"
	"gorm.io/gorm"
)

type SponsorshipContentDriveOperator interface {
	UploadFile(ctx context.Context, folderId, rootFolderId, suffix, originalExt, providedMimeType string, fileContent io.Reader) (*drive.File, error)
	UploadFileWithName(ctx context.Context, folderId, fullName, originalExt, providedMimeType string, fileContent io.Reader) (*drive.File, error)
	TrashFile(context.Context, string) error
	CountFilesWithName(ctx context.Context, folderID, name string) (int, error)
}

var newSponsorshipContentDriveOperator = func() SponsorshipContentDriveOperator {
	return service.NewDriveService()
}

// SetSponsorshipContentDriveOperatorFactory wires the Drive dependency. Production
// uses the dedicated-account service above; integration tests inject a fake.
func SetSponsorshipContentDriveOperatorFactory(factory func() SponsorshipContentDriveOperator) {
	newSponsorshipContentDriveOperator = factory
}

func RegisterSponsorshipContentRoutes(e *echo.Echo) {
	r := e.Group("")
	r.GET("/confirmed-sponsorships/:confirmedSponsorshipId/sponsorship-contents", listSponsorshipContents)
	r.GET("/sponsorship-contents/:id/production/files", listSponsorshipContentFiles)
	r.GET("/sponsorship-contents/:id/review-workflow", getSponsorshipContentReviewWorkflow)
	rStaff := e.Group("")
	rStaff.Use(RequireRoles("SPONSORSHIP_MEMBER", "ADMINISTRATOR"))
	rStaff.POST("/confirmed-sponsorships/:confirmedSponsorshipId/sponsorship-contents", addSponsorshipContent)
	rStaff.PATCH("/sponsorship-contents/:id", updateSponsorshipContentDetails)

	rAdvertisementManager := e.Group("")
	rAdvertisementManager.Use(RequireRoles("ADVERTISEMENT_MANAGER", "ADMINISTRATOR"))
	rAdvertisementManager.PATCH("/sponsorship-contents/:id/status", updateSponsorshipContentStatus)
	rAdvertisementManager.PATCH("/sponsorship-contents/:id/production-department", updateSponsorshipContentProductionDepartment)
	rAdvertisementManager.POST("/sponsorship-contents/:id/submissions/:submissionId/review", reviewAdDataSubmission)

	rFileWrite := e.Group("")
	rFileWrite.Use(RequireRoles("SPONSORSHIP_MEMBER", "ADVISOR", "ADVERTISEMENT_MANAGER", "ADMINISTRATOR"))
	rFileWrite.PATCH("/sponsorship-contents/:id/production", uploadSponsorshipContentProduction)
	rFileWrite.POST("/sponsorship-contents/:id/drive-upload", driveUploadSponsorshipContent)
	rFileWrite.POST("/sponsorship-contents/:id/production/files", addSponsorshipContentFiles)
	rFileWrite.PATCH("/sponsorship-contents/:id/production/files/:fileId", updateSponsorshipContentFile)
	rFileWrite.POST("/sponsorship-contents/:id/drive-folder", ensureDriveFolder)

	rFileDelete := e.Group("")
	rFileDelete.Use(RequireRoles("SPONSORSHIP_MEMBER", "ADVISOR", "ADVERTISEMENT_MANAGER", "ADMINISTRATOR"))
	rFileDelete.DELETE("/sponsorship-contents/:id/production/files/:fileId", deleteSponsorshipContentFile)
	rFileDelete.DELETE("/sponsorship-contents/:id/files/:fileId", deleteSponsorshipContentFile)

	rAdmin := e.Group("")
	rAdmin.Use(RequireRoles("ADMINISTRATOR"))
	rAdmin.DELETE("/sponsorship-contents/:id", deleteSponsorshipContent)

	r.GET("/years/:yearId/sponsorship-contents", listSponsorshipContentsAcrossYear)
}

func listSponsorshipContentsAcrossYear(c echo.Context) error {
	yearId := c.Param("yearId")
	filters := make(map[string]interface{})

	if q := c.QueryParam("companyName"); q != "" {
		filters["companyName"] = q
	}
	if q := c.QueryParam("sponsorshipMenuId"); q != "" {
		filters["sponsorshipMenuId"] = q
	}
	if q := c.QueryParam("status"); q != "" {
		filters["status"] = q
	}
	if q := c.QueryParam("productionSource"); q != "" {
		filters["productionSource"] = q
	}
	if q := c.QueryParam("productionDepartment"); q != "" {
		if !service.IsProductionDepartment(q) {
			return respondBadRequest(c, "invalid productionDepartment")
		}
		filters["productionDepartment"] = q
	}

	svc := service.NewSponsorshipContentService()
	list, err := svc.ListAcrossYear(yearId, filters)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	for i := range list {
		applySponsorshipContentCapabilities(c, &list[i].SponsorshipContent)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": list, "message": "success"})
}

func listSponsorshipContents(c echo.Context) error {
	confirmedSponsorshipId := c.Param("confirmedSponsorshipId")
	svc := service.NewSponsorshipContentService()
	list, err := svc.ListByContract(confirmedSponsorshipId)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	for i := range list {
		applySponsorshipContentCapabilities(c, &list[i])
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": list, "message": "success"})
}

func addSponsorshipContent(c echo.Context) error {
	var body sponsorshipContentRequest
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}

	userID, _ := c.Get("userId").(string)
	svc := service.NewSponsorshipContentService()
	created, err := svc.Add(c.Param("confirmedSponsorshipId"), body.toInput(), userID)
	if err != nil {
		return respondContractWriteError(c, err)
	}
	created, err = svc.GetByID(created.ID)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	applySponsorshipContentCapabilities(c, created)
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": created, "message": "created"})
}

func deleteSponsorshipContent(c echo.Context) error {
	userID, _ := c.Get("userId").(string)
	if err := service.NewSponsorshipContentService().Delete(c.Param("id"), userID); err != nil {
		return respondContractWriteError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"message": "deleted"})
}

func updateSponsorshipContentStatus(c echo.Context) error {
	id := c.Param("id")
	var body struct {
		Status                    string `json:"status"`
		AcknowledgeAutomaticState bool   `json:"acknowledgeAutomaticState"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	// validate status
	if err := ValidateSponsorshipContentStatus(body.Status); err != nil {
		return respondBadRequest(c, err.Error())
	}
	svc := service.NewSponsorshipContentService()
	if _, err := svc.GetByID(id); err != nil {
		return respondNotFound(c, "contract menu not found")
	}
	userID := ""
	if uid := c.Get("userId"); uid != nil {
		userID, _ = uid.(string)
	}
	if err := svc.UpdateStatusWithAcknowledgement(id, body.Status, body.AcknowledgeAutomaticState, userID); err != nil {
		if errors.Is(err, service.ErrPastYearReadOnly) {
			return respondConflict(c, err.Error())
		}
		if errors.Is(err, service.ErrSubmittedStateConflict) {
			return respondConflict(c, err.Error())
		}
		if errors.Is(err, service.ErrInvalidSponsorshipContentStatus) {
			return respondConflict(c, err.Error())
		}
		if errors.Is(err, service.ErrAutomaticStatusConfirmationRequired) {
			return respondError(c, http.StatusConflict, ErrCodeAutomaticStatusConfirmationRequired, err.Error())
		}
		return respondInternalServerError(c, err)
	}
	cm, err := svc.GetByID(id)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	applySponsorshipContentCapabilities(c, cm)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": cm, "message": "updated"})
}

func updateSponsorshipContentProductionDepartment(c echo.Context) error {
	var body struct {
		ProductionDepartment optionalString `json:"productionDepartment"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if !body.ProductionDepartment.Sent {
		return respondBadRequest(c, "productionDepartment is required")
	}
	if body.ProductionDepartment.Value != nil &&
		!service.IsProductionDepartment(*body.ProductionDepartment.Value) {
		return respondBadRequest(c, "invalid productionDepartment")
	}

	svc := service.NewSponsorshipContentService()
	menu, err := svc.PatchProductionDepartment(c.Param("id"), body.ProductionDepartment.Value)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return respondNotFound(c, "contract menu not found")
		case errors.Is(err, service.ErrPastYearReadOnly):
			return respondConflict(c, err.Error())
		case errors.Is(err, service.ErrProductionDepartmentRequiresInternal),
			errors.Is(err, service.ErrInvalidProductionDepartment):
			return respondBadRequest(c, err.Error())
		default:
			return respondInternalServerError(c, err)
		}
	}
	applySponsorshipContentCapabilities(c, menu)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": menu, "message": "updated"})
}

func uploadSponsorshipContentProduction(c echo.Context) error {
	id := c.Param("id")
	var body struct {
		DriveFolderUrl *string `json:"driveFolderUrl"`
		DriveFileName  *string `json:"driveFileName"`
		Remarks        *string `json:"remarks"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	svc := service.NewSponsorshipContentService()
	var file *service.AdDataFileInput
	if body.DriveFolderUrl != nil {
		name := "資料"
		if body.DriveFileName != nil {
			name = *body.DriveFileName
		}
		file = &service.AdDataFileInput{DriveURL: *body.DriveFolderUrl, DriveFileName: name}
	}
	userID, _ := c.Get("userId").(string)
	cm, err := svc.UpdateLegacyProduction(id, body.Remarks, file, userID)
	if err != nil {
		return respondSponsorshipContentFileError(c, err)
	}
	applySponsorshipContentCapabilities(c, cm)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": cm, "message": "updated"})
}

func driveUploadSponsorshipContent(c echo.Context) error {
	id := c.Param("id")

	form, err := c.MultipartForm()
	if err != nil {
		return respondRequestBodyError(c, err, "multipart form is required")
	}
	// Get form values
	folderId := c.FormValue("folderId")
	if folderId == "" {
		return respondBadRequest(c, "folderId is required")
	}
	category := c.FormValue("category")
	fileHeaders := append(form.File["file"], form.File["files"]...)
	if len(fileHeaders) == 0 {
		return respondBadRequest(c, "file or files is required")
	}

	// Get SponsorshipContent to obtain suffix (ProductionSource)
	menuSvc := service.NewSponsorshipContentService()
	cm, err := menuSvc.GetByID(id)
	if err != nil {
		return respondNotFound(c, "contract menu not found")
	}
	if err := menuSvc.EnsureFilesWritable(id); err != nil {
		return respondSponsorshipContentFileError(c, err)
	}
	if cm.ProductionSource != nil && *cm.ProductionSource == "INTERNAL" && category == "完成" {
		roles, _ := c.Get("userRoles").([]string)
		if !hasAnyRole(roles, "ADVERTISEMENT_MANAGER", "ADMINISTRATOR") {
			return respondForbidden(c, "only Advertisement Manager may upload final artwork")
		}
		if cm.Status != "COMPANY_REVIEWING" {
			return respondConflict(c, "final artwork can be uploaded only while the company is reviewing")
		}
	}

	// Resolve naming context: company name, sponsorship menu name, edition number
	companyName := "不明な企業"
	var editionNumber int
	var sponsorshipMenuName string

	csvc := service.NewConfirmedSponsorshipService()
	if contract, err := csvc.GetByID(cm.ConfirmedSponsorshipID); err == nil {
		ycsvc := service.NewCompanyService()
		if yc, err := ycsvc.GetByID(contract.CompanyID); err == nil {
			companyName = yc.CompanyName
			yearSvc := service.NewYearService()
			if year, err := yearSvc.GetByID(yc.YearID); err == nil {
				editionNumber = year.EditionNumber

			}
		}
	}

	smSvc := service.NewSponsorshipMenuService()
	if sm, err := smSvc.GetByID(cm.SponsorshipMenuID); err == nil {
		sponsorshipMenuName = sm.Name
	}

	fullName := buildDriveFileName(editionNumber, companyName, sponsorshipMenuName, cm.ProductionSource, category)

	driveSvc := newSponsorshipContentDriveOperator()
	inputs := make([]service.AdDataFileInput, 0, len(fileHeaders))
	fileNames := make([]string, 0, len(fileHeaders))
	for i, fileHeader := range fileHeaders {
		file, err := fileHeader.Open()
		if err != nil {
			cleanupUploadedDriveFiles(c.Request().Context(), driveSvc, inputs)
			return respondInternalServerError(c, err)
		}
		fileBytes, readErr := io.ReadAll(file)
		file.Close()
		if readErr != nil {
			cleanupUploadedDriveFiles(c.Request().Context(), driveSvc, inputs)
			return respondRequestBodyError(c, readErr, "invalid multipart form")
		}
		originalExt := filepath.Ext(fileHeader.Filename)
		var uploadedFile *drive.File
		var uploadErr error

		uploadName := fullName
		if len(fileHeaders) > 1 {
			base := filepath.Base(fileHeader.Filename)
			base = base[:len(base)-len(originalExt)]
			uploadName = fmt.Sprintf("%s_%02d_%s", fullName, i+1, base)
		}
		candidateName := uploadName + originalExt
		count, _ := driveSvc.CountFilesWithName(c.Request().Context(), folderId, candidateName)
		if count > 0 {
			uploadName = fmt.Sprintf("%s_%d", uploadName, count+1)
		}
		uploadedFile, uploadErr = driveSvc.UploadFileWithName(
			c.Request().Context(),
			folderId,
			uploadName,
			originalExt,
			fileHeader.Header.Get("Content-Type"),
			bytes.NewReader(fileBytes),
		)
		if uploadErr != nil {
			cleanupUploadedDriveFiles(c.Request().Context(), driveSvc, inputs)
			return respondDriveOperationError(c, uploadErr)
		}
		if uploadedFile == nil || strings.TrimSpace(uploadedFile.Id) == "" {
			cleanupUploadedDriveFiles(c.Request().Context(), driveSvc, inputs)
			return respondDriveOperationError(c, service.ErrDriveFileIDMissing)
		}
		driveFileID := uploadedFile.Id
		inputs = append(inputs, service.AdDataFileInput{
			DriveFileID:   &driveFileID,
			DriveURL:      uploadedFile.WebViewLink,
			DriveFileName: uploadedFile.Name,
		})
		fileNames = append(fileNames, uploadedFile.Name)
	}

	userID, _ := c.Get("userId").(string)
	cm, err = menuSvc.AddUploadedFilesWithCategory(id, folderId, category, inputs, userID)
	if err != nil {
		cleanupUploadedDriveFiles(c.Request().Context(), driveSvc, inputs)
		return respondSponsorshipContentFileError(c, err)
	}
	applySponsorshipContentCapabilities(c, cm)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message":   "upload successful",
		"data":      cm,
		"fileNames": fileNames,
		"fileName":  fileNames[0],
	})
}

// cleanupUploadedDriveFiles is a best-effort compensation for a request that
// uploaded Drive bodies but could not commit their AdAdd references.
func cleanupUploadedDriveFiles(ctx context.Context, driveSvc SponsorshipContentDriveOperator, inputs []service.AdDataFileInput) {
	for _, input := range inputs {
		if input.DriveFileID == nil || strings.TrimSpace(*input.DriveFileID) == "" {
			continue
		}
		_ = driveSvc.TrashFile(ctx, *input.DriveFileID)
	}
}

func updateSponsorshipContentDetails(c echo.Context) error {
	id := c.Param("id")
	var body struct {
		Quantity           *int             `json:"quantity"`
		UnitPrice          *decimal.Decimal `json:"unitPrice"`
		IsGoodsSponsorship *bool            `json:"isGoodsSponsorship"`
		ProductionSource     optionalString   `json:"productionSource"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	if body.Quantity != nil && *body.Quantity <= 0 {
		return respondBadRequest(c, "quantity must be > 0")
	}
	if body.UnitPrice != nil && !validateNonNegativeAmount(*body.UnitPrice) {
		return respondBadRequest(c, "unitPrice must be non-negative")
	}

	userID, _ := c.Get("userId").(string)
	svc := service.NewSponsorshipContentService()
	updated, err := svc.PatchDetails(id, body.Quantity, body.UnitPrice, body.IsGoodsSponsorship, service.ProductionSourceChange{
		Sent:  body.ProductionSource.Sent,
		Value: body.ProductionSource.Value,
	}, userID)
	if err != nil {
		return respondContractWriteError(c, err)
	}

	updated, err = svc.GetByID(id)
	if err != nil {
		return respondInternalServerError(c, err)
	}
	applySponsorshipContentCapabilities(c, updated)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": updated, "message": "updated"})
}

func listSponsorshipContentFiles(c echo.Context) error {
	files, err := service.NewSponsorshipContentService().ListFiles(c.Param("id"))
	if err != nil {
		return respondSponsorshipContentFileError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": files, "message": "success"})
}

func addSponsorshipContentFiles(c echo.Context) error {
	var body struct {
		Files []struct {
			DriveFileID   *string `json:"driveFileId"`
			DriveURL      string  `json:"driveUrl"`
			DriveFileName string  `json:"driveFileName"`
		} `json:"files"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	inputs := make([]service.AdDataFileInput, 0, len(body.Files))
	for _, file := range body.Files {
		inputs = append(inputs, service.AdDataFileInput{
			DriveFileID:   file.DriveFileID,
			DriveURL:      file.DriveURL,
			DriveFileName: file.DriveFileName,
		})
	}
	userID, _ := c.Get("userId").(string)
	cm, err := service.NewSponsorshipContentService().AddFiles(c.Param("id"), inputs, userID)
	if err != nil {
		return respondSponsorshipContentFileError(c, err)
	}
	applySponsorshipContentCapabilities(c, cm)
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": cm, "message": "created"})
}

func updateSponsorshipContentFile(c echo.Context) error {
	var body struct {
		DriveURL      *string `json:"driveUrl"`
		DriveFileName *string `json:"driveFileName"`
	}
	if err := c.Bind(&body); err != nil {
		return respondRequestBodyError(c, err, "invalid request body")
	}
	file, err := service.NewSponsorshipContentService().UpdateFile(
		c.Param("id"), c.Param("fileId"), body.DriveURL, body.DriveFileName,
	)
	if err != nil {
		return respondSponsorshipContentFileError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": file, "message": "updated"})
}

func deleteSponsorshipContentFile(c echo.Context) error {
	menuSvc := service.NewSponsorshipContentService()
	file, err := menuSvc.GetFileForDeletion(c.Param("id"), c.Param("fileId"))
	if err != nil {
		return respondSponsorshipContentFileError(c, err)
	}
	driveFileID := ""
	if file.DriveFileID != nil {
		driveFileID = strings.TrimSpace(*file.DriveFileID)
	}
	if driveFileID == "" {
		driveFileID, err = service.ExtractDriveFileID(file.DriveURL)
		if err != nil {
			return respondConflict(c, "Google DriveのファイルIDを特定できないため削除できません")
		}
	}
	if err := newSponsorshipContentDriveOperator().TrashFile(c.Request().Context(), driveFileID); err != nil {
		return respondDriveOperationError(c, err)
	}
	userID, _ := c.Get("userId").(string)
	cm, err := menuSvc.DeleteFile(c.Param("id"), c.Param("fileId"), driveFileID, userID)
	if err != nil {
		return respondSponsorshipContentFileError(c, err)
	}
	applySponsorshipContentCapabilities(c, cm)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": cm, "message": "deleted"})
}

func respondDriveOperationError(c echo.Context, err error) error {
	if errors.Is(err, service.ErrDriveNotConfigured) {
		return respondDriveUnavailable(c, http.StatusServiceUnavailable, "Google Drive連携が設定されていません。管理者に連絡してください")
	}
	if errors.Is(err, service.ErrDriveFileIDMissing) || errors.Is(err, service.ErrDriveFolderTarget) {
		return respondConflict(c, err.Error())
	}
	return respondDriveUnavailable(c, http.StatusBadGateway, "Google Driveの操作に失敗しました。AdAddの資料は変更されていません")
}

func respondSponsorshipContentFileError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return respondNotFound(c, "contract menu or file not found")
	case errors.Is(err, service.ErrPastYearReadOnly), errors.Is(err, service.ErrSubmittedStateConflict):
		return respondConflict(c, err.Error())
	case errors.Is(err, service.ErrInvalidDriveFile):
		return respondBadRequest(c, err.Error())
	default:
		return respondInternalServerError(c, err)
	}
}

func applySponsorshipContentCapabilities(c echo.Context, cm *model.SponsorshipContent) {
	roles, _ := c.Get("userRoles").([]string)
	canUpload := hasAnyRole(roles, "SPONSORSHIP_MEMBER", "ADVISOR", "ADVERTISEMENT_MANAGER", "ADMINISTRATOR")
	canDelete := hasAnyRole(roles, "SPONSORSHIP_MEMBER", "ADVISOR", "ADVERTISEMENT_MANAGER", "ADMINISTRATOR")
	canManageWorkflow := hasAnyRole(roles, "ADVERTISEMENT_MANAGER", "ADMINISTRATOR")
	cm.AllowUpload = cm.ActiveYear && canUpload
	cm.AllowDelete = cm.ActiveYear && canDelete
	cm.AllowReview = cm.ActiveYear && canManageWorkflow
	cm.AllowStatusChange = cm.ActiveYear && canManageWorkflow
}

func hasAnyRole(actual []string, allowed ...string) bool {
	for _, role := range actual {
		for _, candidate := range allowed {
			if strings.EqualFold(role, candidate) {
				return true
			}
		}
	}
	return false
}

func ensureDriveFolder(c echo.Context) error {
	id := c.Param("id")

	var body struct {
		Category string `json:"category"`
	}
	if err := c.Bind(&body); err != nil {
		return respondBadRequest(c, "invalid request body")
	}
	if body.Category == "" {
		return respondBadRequest(c, "category is required")
	}

	menuSvc := service.NewSponsorshipContentService()
	cm, err := menuSvc.GetByID(id)
	if err != nil {
		return respondNotFound(c, "contract menu not found")
	}

	contractSvc := service.NewConfirmedSponsorshipService()
	contract, err := contractSvc.GetByID(cm.ConfirmedSponsorshipID)
	if err != nil {
		return respondNotFound(c, "contract not found")
	}

	ycSvc := service.NewCompanyService()
	yc, err := ycSvc.GetByID(contract.CompanyID)
	if err != nil {
		return respondNotFound(c, "yearly company not found")
	}

	yearSvc := service.NewYearService()
	year, err := yearSvc.GetByID(yc.YearID)
	if err != nil {
		return respondNotFound(c, "year not found")
	}
	if !year.IsActive {
		return respondConflict(c, "past year is read-only")
	}

	smSvc := service.NewSponsorshipMenuService()
	sponsorshipMenu, err := smSvc.GetByID(cm.SponsorshipMenuID)
	if err != nil {
		return respondNotFound(c, "sponsorship menu not found")
	}

	rootFolderID := os.Getenv("GOOGLE_DRIVE_ROOT_FOLDER_ID")
	if rootFolderID == "" {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"message": "Drive integration is not configured"})
	}

	driveSvc := service.NewDriveService()
	result, err := driveSvc.EnsureFolderStructure(c.Request().Context(), rootFolderID, sponsorshipMenu.Name, yc.CompanyName, body.Category)
	if err != nil {
		return respondDriveOperationError(c, err)
	}

	return c.JSON(http.StatusOK, result)
}

func buildDriveFileName(editionNumber int, companyName, sponsorshipMenuName string, productionSource *string, category string) string {
	var base string
	if editionNumber != 0 {
		base = fmt.Sprintf("%d_%s_%s", editionNumber, companyName, sponsorshipMenuName)
	} else {
		base = fmt.Sprintf("%s_%s", companyName, sponsorshipMenuName)
	}
	if productionSource != nil {
		base += "_" + label.ProductionSource(*productionSource)
	}
	if category != "" {
		base += "_" + category
	}
	return base
}
