package integration

import (
	"net/http"
	"testing"

	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

func TestPastYearWritesAreRejectedIncludingPaymentUpdates(t *testing.T) {
	actor := newActors(t)
	companyMasterID := createCompanyMaster(t, actor.administrator, "過去年度読み取り専用株式会社")
	uncontractedMasterID := createCompanyMaster(t, actor.administrator, "過去年度契約未作成株式会社")
	pastYearID := createYear(t, actor.administrator, "2025", festivalDate(2025, 4, 1), festivalDate(2025, 11, 30))
	pastCompanyID := loadCompany(t, pastYearID, companyMasterID).ID
	uncontractedCompanyID := loadCompany(t, pastYearID, uncontractedMasterID).ID
	menuID := createSponsorshipMenu(t, actor.administrator, pastYearID, "過去年度メニュー", 50000)
	unusedMenuID := createSponsorshipMenu(t, actor.administrator, pastYearID, "過去年度未使用メニュー", 30000)
	contract := createContract(t, actor.sponsorshipMember, pastCompanyID, map[string]any{
		"sponsorshipMenuId": menuID,
		"quantity":          1,
		"productionSource":    "COMPANY",
	})
	sponsorshipContents := actor.sponsorshipMember.do(http.MethodGet, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", nil)
	expectStatus(t, sponsorshipContents, http.StatusOK)
	sponsorshipContentList := decodeData[[]model.SponsorshipContent](t, sponsorshipContents)
	if len(sponsorshipContentList) != 1 {
		t.Fatalf("contract menu count = %d, want 1", len(sponsorshipContentList))
	}
	sponsorshipContentID := sponsorshipContentList[0].ID
	paymentResponse := actor.sponsorshipMember.do(http.MethodPost, "/confirmed-sponsorships/"+contract.ID+"/payment", nil)
	expectStatus(t, paymentResponse, http.StatusCreated)
	payment := decodeData[model.Payment](t, paymentResponse)
	lateCompanyID := createCompanyMaster(t, actor.administrator, "過去年度追加拒否株式会社")

	advisorAssignmentResponse := actor.administrator.do(http.MethodPost, "/advisor-assignments", map[string]any{
		"yearId": pastYearID, "advisorUserId": advisorID, "memberUserId": sponsorshipMemberID,
	})
	expectStatus(t, advisorAssignmentResponse, http.StatusCreated)
	advisorAssignment := decodeData[model.AdvisorAssignment](t, advisorAssignmentResponse)

	activeYearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	activeCompanyID := loadCompany(t, activeYearID, companyMasterID).ID

	requests := []struct {
		name   string
		client *apiClient
		method string
		path   string
		body   any
	}{
		{"yearly company registration", actor.administrator, http.MethodPost, "/years/" + pastYearID + "/companies", map[string]any{"companyMasterId": lateCompanyID}},
		{"company status", actor.sponsorshipMember, http.MethodPatch, "/companies/" + pastCompanyID + "/company-status", map[string]any{"companyStatus": "NEW"}},
		{"phase", actor.administrator, http.MethodPatch, "/companies/" + pastCompanyID + "/phase", map[string]any{"phase": "PHASE_1"}},
		{"progress", actor.sponsorshipMember, http.MethodPatch, "/companies/" + pastCompanyID + "/progress", map[string]any{"progress": "CONTACTED"}},
		{"contact snapshot", actor.sponsorshipMember, http.MethodPatch, "/companies/" + pastCompanyID + "/company-contact", map[string]any{"memo": "not allowed"}},
		{"assignment", actor.administrator, http.MethodPost, "/companies/" + pastCompanyID + "/assignments", map[string]any{"userId": sponsorshipMemberID}},
		{"contract creation", actor.sponsorshipMember, http.MethodPost, "/companies/" + uncontractedCompanyID + "/confirmed-sponsorship", map[string]any{
			"sponsorshipContents": []map[string]any{{"sponsorshipMenuId": menuID, "quantity": 1, "productionSource": "COMPANY"}},
		}},
		{"contract", actor.sponsorshipMember, http.MethodPatch, "/confirmed-sponsorships/" + contract.ID, map[string]any{"remarks": "not allowed"}},
		{"add contract menu", actor.sponsorshipMember, http.MethodPost, "/confirmed-sponsorships/" + contract.ID + "/sponsorship-contents", map[string]any{"sponsorshipMenuId": unusedMenuID, "quantity": 1, "productionSource": "COMPANY"}},
		{"create payment", actor.sponsorshipMember, http.MethodPost, "/confirmed-sponsorships/" + contract.ID + "/payment", nil},
		{"contract menu details", actor.sponsorshipMember, http.MethodPatch, "/sponsorship-contents/" + sponsorshipContentID, map[string]any{"quantity": 2}},
		{"contract menu status", actor.sponsorshipMember, http.MethodPatch, "/sponsorship-contents/" + sponsorshipContentID + "/status", map[string]any{"status": "REQUESTED"}},
		{"contract menu production", actor.sponsorshipMember, http.MethodPatch, "/sponsorship-contents/" + sponsorshipContentID + "/production", map[string]any{"remarks": "not allowed"}},
		{"contract menu drive upload", actor.sponsorshipMember, http.MethodPost, "/sponsorship-contents/" + sponsorshipContentID + "/drive-upload", map[string]any{}},
		{"add contract menu file", actor.sponsorshipMember, http.MethodPost, "/sponsorship-contents/" + sponsorshipContentID + "/production/files", map[string]any{}},
		{"delete contract menu", actor.administrator, http.MethodDelete, "/sponsorship-contents/" + sponsorshipContentID, nil},
		{"sponsorship menu", actor.sponsorshipMember, http.MethodPatch, "/sponsorship-menus/" + menuID, map[string]any{"name": "not allowed"}},
		{"delete sponsorship menu", actor.administrator, http.MethodDelete, "/sponsorship-menus/" + menuID, nil},
		{"create sponsorship menu", actor.administrator, http.MethodPost, "/years/" + pastYearID + "/sponsorship-menus", map[string]any{"name": "追加不可", "defaultPrice": 1}},
		{"advisor assignment creation", actor.administrator, http.MethodPost, "/advisor-assignments", map[string]any{"yearId": pastYearID, "advisorUserId": advisor2ID, "memberUserId": sponsorshipMemberID}},
		{"advisor assignment deletion", actor.administrator, http.MethodDelete, "/advisor-assignments/" + advisorAssignment.ID, nil},
		{"payment confirmation", actor.finance, http.MethodPatch, "/payments/" + payment.ID, map[string]any{"status": "CONFIRMED", "receivedAmount": 50000}},
		{"payment revert", actor.finance, http.MethodPatch, "/payments/" + payment.ID, map[string]any{"status": "WAITING"}},
		{"payment details", actor.finance, http.MethodPatch, "/payments/" + payment.ID, map[string]any{"receivedAmount": 49500, "remarks": "修正不可"}},
		{"payment update by administrator", actor.administrator, http.MethodPatch, "/payments/" + payment.ID, map[string]any{"status": "CONFIRMED", "receivedAmount": 50000}},
	}
	for _, request := range requests {
		t.Run(request.name, func(t *testing.T) {
			response := request.client.do(request.method, request.path, request.body)
			expectStatus(t, response, http.StatusConflict)
		})
	}

	pastPayment := loadPayment(t, contract.ID)
	if pastPayment.Status != "WAITING" || pastPayment.ReceivedAmount != nil || pastPayment.Remarks != "" {
		t.Fatalf("past-Year payment = %#v; want unchanged waiting payment", pastPayment)
	}
	if got := countActivityLogs(t, pastCompanyID, model.EventPaymentDetailsUpdated); got != 0 {
		t.Fatalf("past-Year payment detail activity logs = %d, want 0", got)
	}

	expectStatus(t, actor.sponsorshipMember.do(http.MethodPatch, "/companies/"+activeCompanyID+"/phase", map[string]any{"phase": "PHASE_1"}), http.StatusOK)
}
