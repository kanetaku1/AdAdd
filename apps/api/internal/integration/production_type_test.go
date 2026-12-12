package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/shopspring/decimal"
)

// createSponsorshipMenuWithoutSubmission creates a menu with
// requiresSubmission = false (e.g. a company booth).
func createSponsorshipMenuWithoutSubmission(t *testing.T, client *apiClient, yearID, name string, defaultPrice int64) string {
	t.Helper()
	response := client.do(http.MethodPost, "/years/"+yearID+"/sponsorship-menus", map[string]any{
		"name":               name,
		"defaultPrice":       decimal.NewFromInt(defaultPrice),
		"requiresSubmission": false,
		"isActive":           true,
	})
	expectStatus(t, response, http.StatusCreated)
	return decodeData[model.SponsorshipMenu](t, response).ID
}

func loadSponsorshipContent(id string, sponsorshipContent *model.SponsorshipContent) error {
	return db.DB.First(sponsorshipContent, "id = ?", id).Error
}

func expectErrorMessage(t *testing.T, label string, body []byte, want string) {
	t.Helper()
	var decoded struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("%s: decode error body: %v (%s)", label, err, body)
	}
	if decoded.Error.Message != want {
		t.Fatalf("%s: message = %q, want %q", label, decoded.Error.Message, want)
	}
}

// productionType is one of COMPANY / INTERNAL / CONTINUED for a menu that
// requires submission, and null for one that does not; anything else is 400
// (spec/model.md#SponsorshipContentProductionType, Issue #162).
func TestProductionTypeMustMatchSponsorshipMenu(t *testing.T) {
	actor := newActors(t)
	member := actor.sponsorshipMember

	companyMasterID := createCompanyMaster(t, actor.administrator, "制作区分株式会社")
	yearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	pamphletMenuID := createSponsorshipMenu(t, actor.administrator, yearID, "パンフレット広告", 80000)
	boothMenuID := createSponsorshipMenuWithoutSubmission(t, actor.administrator, yearID, "企業ブース", 50000)
	companyID := loadCompany(t, yearID, companyMasterID).ID
	path := "/companies/" + companyID + "/confirmed-sponsorship"

	cases := []struct {
		name    string
		line    map[string]any
		message string
	}{
		{"missing on a submission menu", map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1},
			"協賛メニュー「パンフレット広告」の制作区分（企業・委員・継続）を指定してください"},
		{"null on a submission menu", map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": nil},
			"協賛メニュー「パンフレット広告」の制作区分（企業・委員・継続）を指定してください"},
		{"unknown value", map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "COMMITTEE"},
			"制作区分「COMMITTEE」は指定できません。企業・委員・継続のいずれかを指定してください"},
		{"empty string", map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": ""},
			"制作区分「」は指定できません。企業・委員・継続のいずれかを指定してください"},
		{"value on a menu without submission", map[string]any{"sponsorshipMenuId": boothMenuID, "quantity": 1, "productionSource": "COMPANY"},
			"提出不要の協賛メニュー「企業ブース」には制作区分を指定できません"},
	}
	for _, c := range cases {
		response := member.do(http.MethodPost, path, map[string]any{"sponsorshipContents": []map[string]any{c.line}})
		if response.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d, want 400 (%s)", c.name, response.Code, response.Body.String())
		}
		expectErrorMessage(t, c.name, response.Body.Bytes(), c.message)
	}

	// Valid: each code on a submission menu, null on a booth.
	contract := createContract(t, member, companyID,
		map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "COMPANY"},
		map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "INTERNAL"},
		map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "CONTINUED"},
		map[string]any{"sponsorshipMenuId": boothMenuID, "quantity": 1, "productionSource": nil},
	)

	statusByType := map[string]string{}
	listed := member.do(http.MethodGet, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", nil)
	expectStatus(t, listed, http.StatusOK)
	for _, sponsorshipContent := range decodeData[[]model.SponsorshipContent](t, listed) {
		key := "null"
		if sponsorshipContent.ProductionSource != nil {
			key = *sponsorshipContent.ProductionSource
		}
		statusByType[key] = sponsorshipContent.Status
	}
	want := map[string]string{"COMPANY": "WAITING", "INTERNAL": "WAITING", "CONTINUED": "WAITING", "null": "WAITING"}
	for productionType, status := range want {
		if statusByType[productionType] != status {
			t.Fatalf("status of %s = %q, want %q (all: %v)", productionType, statusByType[productionType], status, statusByType)
		}
	}

	// Add Contract Menu follows the same rule.
	added := member.do(http.MethodPost, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", map[string]any{
		"sponsorshipMenuId": boothMenuID, "quantity": 1, "productionSource": "INTERNAL",
	})
	expectStatus(t, added, http.StatusBadRequest)
	expectErrorMessage(t, "add", added.Body.Bytes(), "提出不要の協賛メニュー「企業ブース」には制作区分を指定できません")
	added = member.do(http.MethodPost, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", map[string]any{
		"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "CONTINUED",
	})
	expectStatus(t, added, http.StatusCreated)
	if got := decodeData[model.SponsorshipContent](t, added).Status; got != "WAITING" {
		t.Fatalf("added CONTINUED status = %s, want WAITING", got)
	}
}

// Update Contract Menu checks productionType only when it is sent, against
// the menu's current requiresSubmission. A row left behind by a
// requiresSubmission change is kept and can still be edited otherwise.
func TestUpdateSponsorshipContentProductionType(t *testing.T) {
	actor := newActors(t)
	member := actor.sponsorshipMember

	companyID := createCompanyMaster(t, actor.administrator, "制作区分変更株式会社")
	yearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	pamphletMenuID := createSponsorshipMenu(t, actor.administrator, yearID, "パンフレット広告", 80000)
	contract := createContract(t, member, loadCompany(t, yearID, companyID).ID,
		map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "INTERNAL"})
	sponsorshipContentID := listSponsorshipContentIDs(t, contract.ID)[0]
	menuPath := "/sponsorship-contents/" + sponsorshipContentID

	expectStatus(t, member.do(http.MethodPatch, menuPath, map[string]any{"productionSource": "COMMITTEE"}), http.StatusBadRequest)
	expectStatus(t, member.do(http.MethodPatch, menuPath, map[string]any{"productionSource": nil}), http.StatusBadRequest)

	manager := asUser(t, actor.administrator.server, "user-ad-manager-type-change", "ADVERTISEMENT_MANAGER")
	expectStatus(t, manager.do(http.MethodPatch, menuPath+"/production-department", map[string]any{
		"productionDepartment": "PRODUCTION_BUREAU",
	}), http.StatusOK)
	expectStatus(t, actor.administrator.do(http.MethodPatch, menuPath+"/status", map[string]any{
		"status": "REQUESTED",
	}), http.StatusOK)
	var statusLogsBefore int64
	if err := db.DB.Model(&model.ActivityLog{}).
		Where("company_id = ? AND action = ?", contract.CompanyID, model.EventSponsorshipContentStatusUpdated).
		Count(&statusLogsBefore).Error; err != nil {
		t.Fatalf("count status logs: %v", err)
	}

	// Changing the production type clears its department and normalizes status.
	updated := member.do(http.MethodPatch, menuPath, map[string]any{"productionSource": "CONTINUED"})
	expectStatus(t, updated, http.StatusOK)
	sponsorshipContent := decodeData[model.SponsorshipContent](t, updated)
	if sponsorshipContent.ProductionSource == nil || *sponsorshipContent.ProductionSource != "CONTINUED" || sponsorshipContent.Status != "WAITING" || sponsorshipContent.ProductionDepartment != nil {
		t.Fatalf("after CONTINUED: productionType = %v, status = %s; want CONTINUED, WAITING", sponsorshipContent.ProductionSource, sponsorshipContent.Status)
	}
	var statusLogsAfter int64
	if err := db.DB.Model(&model.ActivityLog{}).
		Where("company_id = ? AND action = ?", contract.CompanyID, model.EventSponsorshipContentStatusUpdated).
		Count(&statusLogsAfter).Error; err != nil {
		t.Fatalf("count status logs: %v", err)
	}
	if statusLogsAfter != statusLogsBefore+1 {
		t.Fatalf("status log count = %d, want %d", statusLogsAfter, statusLogsBefore+1)
	}

	// The menu stops requiring submission: the stored value stays.
	expectStatus(t, actor.administrator.do(http.MethodPatch, "/sponsorship-menus/"+pamphletMenuID, map[string]any{
		"name": "パンフレット広告", "defaultPrice": "80000", "requiresSubmission": false, "isActive": true,
	}), http.StatusOK)
	var stored model.SponsorshipContent
	if err := loadSponsorshipContent(sponsorshipContentID, &stored); err != nil {
		t.Fatalf("load contract menu: %v", err)
	}
	if stored.ProductionSource == nil || *stored.ProductionSource != "CONTINUED" {
		t.Fatalf("stored productionType = %v, want CONTINUED kept", stored.ProductionSource)
	}
	// An update without productionType is still accepted.
	expectStatus(t, member.do(http.MethodPatch, menuPath, map[string]any{"quantity": 2}), http.StatusOK)
	// A sent value must now be null.
	expectStatus(t, member.do(http.MethodPatch, menuPath, map[string]any{"productionSource": "COMPANY"}), http.StatusBadRequest)
	cleared := member.do(http.MethodPatch, menuPath, map[string]any{"productionSource": nil})
	expectStatus(t, cleared, http.StatusOK)
	if got := decodeData[model.SponsorshipContent](t, cleared).ProductionSource; got != nil {
		t.Fatalf("productionType after clearing = %v, want null", *got)
	}
}

// maxQuantity is a guide shown on the screens, not a limit the API enforces.
func TestMaxQuantityIsNotEnforced(t *testing.T) {
	actor := newActors(t)
	member := actor.sponsorshipMember

	companyID := createCompanyMaster(t, actor.administrator, "上限超過株式会社")
	yearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	response := actor.administrator.do(http.MethodPost, "/years/"+yearID+"/sponsorship-menus", map[string]any{
		"name": "企業ブース", "defaultPrice": "50000", "requiresSubmission": false, "isActive": true, "maxQuantity": 1,
	})
	expectStatus(t, response, http.StatusCreated)
	boothMenuID := decodeData[model.SponsorshipMenu](t, response).ID

	contract := createContract(t, member, loadCompany(t, yearID, companyID).ID,
		map[string]any{"sponsorshipMenuId": boothMenuID, "quantity": 2})
	expectStatus(t, member.do(http.MethodPost, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", map[string]any{
		"sponsorshipMenuId": boothMenuID, "quantity": 1,
	}), http.StatusCreated)
}

// A CONTINUED Contract Menu starts WAITING; registering a Drive file makes it
// PROVISIONAL_SUBMITTED, and deleting the last one returns it to WAITING
// (spec/model.md#SponsorshipContent).
func TestContinuationSubmissionFollowsDriveFiles(t *testing.T) {
	actor := newActors(t)
	member := actor.sponsorshipMember

	companyID := createCompanyMaster(t, actor.administrator, "継続提出株式会社")
	yearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	pamphletMenuID := createSponsorshipMenu(t, actor.administrator, yearID, "パンフレット広告", 80000)
	contract := createContract(t, member, loadCompany(t, yearID, companyID).ID,
		map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "CONTINUED"})
	sponsorshipContentID := listSponsorshipContentIDs(t, contract.ID)[0]
	filesPath := "/sponsorship-contents/" + sponsorshipContentID + "/production/files"

	expectSponsorshipContentStatus := func(want string) {
		t.Helper()
		var stored model.SponsorshipContent
		if err := loadSponsorshipContent(sponsorshipContentID, &stored); err != nil {
			t.Fatalf("load contract menu: %v", err)
		}
		if stored.Status != want {
			t.Fatalf("status = %s, want %s", stored.Status, want)
		}
	}

	expectSponsorshipContentStatus("WAITING")
	added := member.do(http.MethodPost, filesPath, map[string]any{
		"files": []map[string]string{{"driveUrl": "https://drive.google.com/file/d/previous/view", "driveFileName": "前年度広告.pdf"}},
	})
	expectStatus(t, added, http.StatusCreated)
	expectSponsorshipContentStatus("PROVISIONAL_SUBMITTED")

	withFiles := decodeData[model.SponsorshipContent](t, added)
	expectStatus(t, member.do(http.MethodDelete, filesPath+"/"+withFiles.Files[0].ID, nil), http.StatusOK)
	expectSponsorshipContentStatus("WAITING")
}
