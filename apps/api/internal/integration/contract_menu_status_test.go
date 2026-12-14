package integration

import (
	"net/http"
	"testing"

	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
)

func TestUpdateSponsorshipContentStatusRequiresAdvertisementManagerOrAdministrator(t *testing.T) {
	actors := newActors(t)
	advertisementManager := asUser(t, actors.administrator.server, "user-advertisement-manager", "ADVERTISEMENT_MANAGER")

	companyID := createCompanyMaster(t, actors.administrator, "ステータス権限株式会社")
	yearID := createYear(t, actors.administrator, "2026", festivalDate(2026, 4, 1), festivalDate(2027, 3, 31))
	menuID := createSponsorshipMenuWithoutSubmission(t, actors.administrator, yearID, "ステータス権限メニュー", 80000)
	company := loadCompany(t, yearID, companyID)
	contract := createContract(t, actors.sponsorshipMember, company.ID, map[string]any{
		"sponsorshipMenuId": menuID,
		"quantity":          1,
		"productionSource":    nil,
	})
	sponsorshipContentsResponse := actors.sponsorshipMember.do(http.MethodGet, "/confirmed-sponsorships/"+contract.ID+"/sponsorship-contents", nil)
	expectStatus(t, sponsorshipContentsResponse, http.StatusOK)
	sponsorshipContent := decodeData[[]model.SponsorshipContent](t, sponsorshipContentsResponse)[0]
	statusPath := "/sponsorship-contents/" + sponsorshipContent.ID + "/status"

	for _, actor := range []struct {
		name   string
		client *apiClient
	}{
		{name: "sponsorship member", client: actors.sponsorshipMember},
		{name: "advisor", client: actors.advisor},
		{name: "finance", client: actors.finance},
		{name: "no role", client: actors.noRole},
	} {
		t.Run(actor.name, func(t *testing.T) {
			response := actor.client.do(http.MethodPatch, statusPath, map[string]any{"status": "REQUESTED"})
			expectStatus(t, response, http.StatusForbidden)
		})
	}

	managerUpdate := advertisementManager.do(http.MethodPatch, statusPath, map[string]any{"status": "REQUESTED"})
	expectStatus(t, managerUpdate, http.StatusOK)
	expectStatus(t, advertisementManager.do(http.MethodPatch, statusPath, map[string]any{"status": "PRODUCING"}), http.StatusBadRequest)

	administratorUpdate := actors.administrator.do(http.MethodPatch, statusPath, map[string]any{
		"status":                    "COMPLETED",
		"acknowledgeAutomaticState": true,
	})
	expectStatus(t, administratorUpdate, http.StatusOK)
}
