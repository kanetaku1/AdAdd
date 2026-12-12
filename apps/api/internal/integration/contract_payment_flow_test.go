package integration

import (
	"net/http"
	"testing"

	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

// The core sponsorship flow (UC-06, UC-07, UC-09):
// contract → Contract Menus → Payment → confirmation by Finance.
// spec/domain.md#Sponsorship Contract, #Contract Menu, #Payment.
func TestContractToPaymentConfirmationFlow(t *testing.T) {
	actor := newActors(t)
	member := actor.sponsorshipMember

	companyMasterID := createCompanyMaster(t, actor.administrator, "フロー株式会社")
	yearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	pamphletMenuID := createSponsorshipMenu(t, actor.administrator, yearID, "パンフレット広告", 80000)
	homepageMenuID := createSponsorshipMenu(t, actor.administrator, yearID, "ホームページ広告", 15000)
	boothMenuID := createSponsorshipMenu(t, actor.administrator, yearID, "企業ブース", 50000)
	companyID := loadCompany(t, yearID, companyMasterID).ID

	// Contract: creating it confirms the sponsorship.
	contract := createContract(t, member, companyID)
	if got := loadCompany(t, yearID, companyMasterID).Progress; got != "CONFIRMED" {
		t.Fatalf("progress after contract = %s, want CONFIRMED", got)
	}
	if got := countActivityLogs(t, companyID, model.EventContractCreated); got != 1 {
		t.Fatalf("contract activity logs = %d, want 1", got)
	}
	// A Yearly Company has at most one contract.
	expectStatus(t, member.do(http.MethodPost, "/companies/"+companyID+"/confirmed-sponsorship", map[string]any{
		"sponsorshipContents": []map[string]any{{"sponsorshipMenuId": pamphletMenuID, "quantity": 1, "productionSource": "COMPANY"}},
	}), http.StatusConflict)

	// No Payment while the total is 0.
	paymentPath := "/confirmed-sponsorships/" + contract.ID + "/payment"
	expectStatus(t, member.do(http.MethodPost, paymentPath, nil), http.StatusConflict)

	// Contract Menus: total = Σ quantity × unitPrice.
	menusPath := "/confirmed-sponsorships/" + contract.ID + "/sponsorship-contents"
	pamphlet := member.do(http.MethodPost, menusPath, map[string]any{"sponsorshipMenuId": pamphletMenuID, "quantity": 2, "productionSource": "COMPANY"})
	expectStatus(t, pamphlet, http.StatusCreated)
	pamphletID := decodeData[model.SponsorshipContent](t, pamphlet).ID
	homepage := member.do(http.MethodPost, menusPath, map[string]any{"sponsorshipMenuId": homepageMenuID, "quantity": 1, "unitPrice": "10000", "productionSource": "COMPANY"})
	expectStatus(t, homepage, http.StatusCreated)
	homepageID := decodeData[model.SponsorshipContent](t, homepage).ID
	// Goods sponsorship lines are always unitPrice 0, whatever is sent.
	booth := member.do(http.MethodPost, menusPath, map[string]any{"sponsorshipMenuId": boothMenuID, "quantity": 1, "unitPrice": "50000", "isGoodsSponsorship": true, "productionSource": "COMPANY"})
	expectStatus(t, booth, http.StatusCreated)
	expectAmount(t, "goods sponsorship unitPrice", decodeData[model.SponsorshipContent](t, booth).UnitPrice, 0)
	// 2 × 80,000 (default price) + 10,000 (given price) + 0
	expectAmount(t, "totalAmount", loadContract(t, contract.ID).TotalAmount, 170000)

	expectStatus(t, member.do(http.MethodPatch, "/sponsorship-contents/"+pamphletID, map[string]any{"quantity": 1}), http.StatusOK)
	expectAmount(t, "totalAmount after quantity change", loadContract(t, contract.ID).TotalAmount, 90000)

	// Deleting a Contract Menu is Administrator-only.
	expectStatus(t, member.do(http.MethodDelete, "/sponsorship-contents/"+homepageID, nil), http.StatusForbidden)
	expectStatus(t, actor.administrator.do(http.MethodDelete, "/sponsorship-contents/"+homepageID, nil), http.StatusOK)
	expectAmount(t, "totalAmount after delete", loadContract(t, contract.ID).TotalAmount, 80000)

	// Payment: one per contract, created for the current total.
	created := member.do(http.MethodPost, paymentPath, nil)
	expectStatus(t, created, http.StatusCreated)
	payment := decodeData[model.Payment](t, created)
	if payment.Status != "WAITING" {
		t.Fatalf("new payment status = %s, want WAITING", payment.Status)
	}
	expectAmount(t, "payment amount", payment.Amount, 80000)
	expectStatus(t, member.do(http.MethodPost, paymentPath, nil), http.StatusConflict)

	// While waiting, Contract Menu changes keep the Payment amount in sync.
	expectStatus(t, member.do(http.MethodPatch, "/sponsorship-contents/"+pamphletID, map[string]any{"quantity": 2}), http.StatusOK)
	expectAmount(t, "waiting payment amount after change", loadPayment(t, contract.ID).Amount, 160000)

	// Confirmation is performed by Finance only.
	paymentStatusPath := "/payments/" + payment.ID
	confirm := map[string]any{"status": "CONFIRMED", "receivedAmount": 160000}
	expectStatus(t, member.do(http.MethodPatch, paymentStatusPath, confirm), http.StatusForbidden)
	expectStatus(t, actor.advisor.do(http.MethodPatch, paymentStatusPath, confirm), http.StatusForbidden)
	expectStatus(t, actor.finance.do(http.MethodPatch, paymentStatusPath, confirm), http.StatusOK)

	confirmed := loadPayment(t, contract.ID)
	if confirmed.Status != "CONFIRMED" || confirmed.ConfirmedAt == nil ||
		confirmed.ConfirmedByID == nil || *confirmed.ConfirmedByID != financeID {
		t.Fatalf("confirmed payment = status %s, confirmedAt %v, confirmedById %v; want CONFIRMED, set, %q",
			confirmed.Status, confirmed.ConfirmedAt, confirmed.ConfirmedByID, financeID)
	}
	if got := countActivityLogs(t, companyID, model.EventPaymentStatusUpdated); got != 1 {
		t.Fatalf("payment activity logs = %d, want 1", got)
	}

	// After confirmation, a change that would alter the total is rejected
	// and nothing changes.
	expectStatus(t, member.do(http.MethodPatch, "/sponsorship-contents/"+pamphletID, map[string]any{"quantity": 3}), http.StatusConflict)
	expectAmount(t, "totalAmount after rejected change", loadContract(t, contract.ID).TotalAmount, 160000)
	expectAmount(t, "confirmed payment amount after rejected change", loadPayment(t, contract.ID).Amount, 160000)

	// Finance sees the Payment in the Year's list.
	list := actor.finance.do(http.MethodGet, "/years/"+yearID+"/payments", nil)
	expectStatus(t, list, http.StatusOK)
	if payments := decodeData[[]model.PaymentResponse](t, list); len(payments) != 1 {
		t.Fatalf("payments in year = %d, want 1", len(payments))
	}
}

// A goods-sponsorship-only contract has totalAmount 0 and gets no Payment,
// since no money changes hands (spec/domain.md#Sponsorship Contract).
func TestGoodsSponsorshipOnlyContractHasNoPayment(t *testing.T) {
	actor := newActors(t)
	member := actor.sponsorshipMember

	companyID := createCompanyMaster(t, actor.administrator, "物品協賛株式会社")
	yearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	boothMenuID := createSponsorshipMenu(t, actor.administrator, yearID, "企業ブース", 50000)
	contract := createContract(t, member, loadCompany(t, yearID, companyID).ID)

	expectStatus(t, member.do(http.MethodPost, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", map[string]any{
		"sponsorshipMenuId": boothMenuID, "quantity": 1, "isGoodsSponsorship": true, "productionSource": "COMPANY",
	}), http.StatusCreated)
	expectAmount(t, "totalAmount", loadContract(t, contract.ID).TotalAmount, 0)

	expectStatus(t, member.do(http.MethodPost, "/confirmed-sponsorships/"+contract.ID+"/payment", nil), http.StatusConflict)
}

// A Sponsorship Menu belongs to one Year (Rule 10), so a contract cannot use
// another Year's menu.
func TestSponsorshipContentRejectsOtherYearsSponsorshipMenu(t *testing.T) {
	actor := newActors(t)
	member := actor.sponsorshipMember

	companyID := createCompanyMaster(t, actor.administrator, "年度違い株式会社")
	previousYearID := createYear(t, actor.administrator, "2025", festivalDate(2025, 4, 1), festivalDate(2025, 11, 30))
	previousMenuID := createSponsorshipMenu(t, actor.administrator, previousYearID, "パンフレット広告", 80000)
	currentYearID := createYear(t, actor.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	contract := createContract(t, member, loadCompany(t, currentYearID, companyID).ID)

	response := member.do(http.MethodPost, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", map[string]any{
		"sponsorshipMenuId": previousMenuID, "quantity": 1, "productionSource": "COMPANY",
	})
	if response.Code < 400 {
		t.Fatalf("status = %d, want an error", response.Code)
	}
	expectAmount(t, "totalAmount", loadContract(t, contract.ID).TotalAmount, 0)
}
