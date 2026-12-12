package integration

import (
	"net/http"
	"testing"

	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

// spec/domain.md#Company Status: when a Yearly Company is generated,
// companyStatus is Continuing only if the Company had a Yearly Company in the
// immediately preceding Year with a Sponsorship Contract; New otherwise.
// DO_NOT_CONTACT is never auto-assigned.

func TestCompanyStatusOnYearGeneration(t *testing.T) {
	actor := newActors(t)
	administrator := actor.administrator

	contracted := createCompanyMaster(t, administrator, "契約あり株式会社")
	contactedOnly := createCompanyMaster(t, administrator, "接触のみ株式会社")
	previousYearID := createYear(t, administrator, "2025", festivalDate(2025, 4, 1), festivalDate(2025, 11, 30))
	createContract(t, actor.sponsorshipMember, loadCompany(t, previousYearID, contracted).ID)

	registeredLater := createCompanyMaster(t, administrator, "新規登録株式会社")
	currentYearID := createYear(t, administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))

	want := map[string]string{
		contracted:      "CONTINUING",
		contactedOnly:   "NEW",
		registeredLater: "NEW",
	}
	for companyID, status := range want {
		if got := loadCompany(t, currentYearID, companyID).CompanyStatus; got != status {
			t.Errorf("company %s companyStatus = %s, want %s", companyID, got, status)
		}
	}
	expectNoDoNotContact(t)
}

// Only the immediately preceding Year counts: a contract two Years ago does
// not make a Company Continuing.
func TestCompanyStatusIgnoresOlderYears(t *testing.T) {
	actor := newActors(t)
	administrator := actor.administrator

	companyID := createCompanyMaster(t, administrator, "二年前契約株式会社")
	twoYearsAgoID := createYear(t, administrator, "2024", festivalDate(2024, 4, 1), festivalDate(2024, 11, 30))
	createContract(t, actor.sponsorshipMember, loadCompany(t, twoYearsAgoID, companyID).ID)
	createYear(t, administrator, "2025", festivalDate(2025, 4, 1), festivalDate(2025, 11, 30))
	currentYearID := createYear(t, administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))

	if got := loadCompany(t, currentYearID, companyID).CompanyStatus; got != "NEW" {
		t.Fatalf("companyStatus = %s, want NEW", got)
	}
}

// Registering a Company after the active Year was created computes its status
// without trusting the client-provided value.
func TestCompanyStatusOnIndividualRegistration(t *testing.T) {
	actor := newActors(t)
	administrator := actor.administrator

	currentYearID := createYear(t, administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2026, 11, 30))
	registeredLater := createCompanyMaster(t, administrator, "新規登録株式会社")

	want := map[string]string{registeredLater: "NEW"}
	for companyID, status := range want {
		response := actor.sponsorshipMember.do(http.MethodPost, "/years/"+currentYearID+"/companies", map[string]any{
			"companyMasterId":     companyID,
			"companyStatus": "DO_NOT_CONTACT", // client input must not override the computed status
		})
		expectStatus(t, response, http.StatusCreated)
		if got := decodeData[model.Company](t, response).CompanyStatus; got != status {
			t.Errorf("company %s companyStatus = %s, want %s", companyID, got, status)
		}
	}
	expectNoDoNotContact(t)
}

func expectNoDoNotContact(t *testing.T) {
	t.Helper()
	var count int64
	if err := db.DB.Model(&model.Company{}).Where("company_status = ?", "DO_NOT_CONTACT").Count(&count).Error; err != nil {
		t.Fatalf("count DO_NOT_CONTACT: %v", err)
	}
	if count != 0 {
		t.Fatalf("DO_NOT_CONTACT must never be auto-assigned, found %d", count)
	}
}
