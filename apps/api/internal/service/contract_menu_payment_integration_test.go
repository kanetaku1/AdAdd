package service

import (
	"errors"
	"testing"
	"time"

	"github.com/kanetaku1/AdAdd/apps/api/internal/db"
	"github.com/kanetaku1/AdAdd/apps/api/internal/model"
	"github.com/kanetaku1/AdAdd/apps/api/internal/testdb"
	"github.com/shopspring/decimal"
)

// Fixed IDs of the rows seeded by seedPaymentSyncContract. testdb.Open empties
// the database before every test, so they never collide.
const (
	testYearID            = "test-year"
	testCompanyMasterID   = "test-company"
	testCompanyID         = "test-yearly-company"
	testContractID        = "test-contract"
	testMenuID            = "test-sponsorship-menu"
	testPaymentID         = "test-payment"
	testActorUserID       = "user-test"
)

func seedPaymentSyncContract(t *testing.T, paymentStatus string, paymentAmount decimal.Decimal) (string, string, string) {
	t.Helper()

	yearID := testYearID
	companyMasterID := testCompanyMasterID
	companyID := testCompanyID
	contractID := testContractID
	menuID := testMenuID
	paymentID := testPaymentID
	now := time.Now()

	// The acting user of the Activity Logs these tests write; activity_logs
	// references users (spec/database.md#Referential Integrity).
	if err := db.DB.Create(&model.User{ID: testActorUserID, Name: "Test Actor", Email: "actor@example.com", IsActive: true}).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := db.DB.Create(&model.Year{
		ID:        yearID,
		Name:      "2026",
		StartDate: model.Date(now),
		EndDate:   model.Date(now.AddDate(0, 1, 0)),
		IsActive:  true,
	}).Error; err != nil {
		t.Fatalf("seed year: %v", err)
	}
	if err := db.DB.Create(&model.CompanyMaster{
		ID:          companyMasterID,
		CompanyName: "Payment Sync Test",
	}).Error; err != nil {
		t.Fatalf("seed company: %v", err)
	}
	if err := db.DB.Create(&model.Company{
		ID:            companyID,
		YearID:        yearID,
		CompanyMasterID:     companyMasterID,
		CompanyStatus: "NEW",
		Phase:         "PHASE_3",
		Progress:      "CONFIRMED",
	}).Error; err != nil {
		t.Fatalf("seed yearly company: %v", err)
	}
	if err := db.DB.Create(&model.ConfirmedSponsorship{
		ID:              contractID,
		CompanyID:       companyID,
		TotalAmount:     paymentAmount,
	}).Error; err != nil {
		t.Fatalf("seed contract: %v", err)
	}
	if err := db.DB.Create(&model.SponsorshipMenu{
		ID:                 menuID,
		YearID:             yearID,
		Name:               "Test Menu",
		DefaultPrice:       decimal.NewFromInt(100),
		RequiresSubmission: true,
		IsActive:           true,
	}).Error; err != nil {
		t.Fatalf("seed sponsorship menu: %v", err)
	}
	if err := db.DB.Create(&model.Payment{
		ID:         paymentID,
		ConfirmedSponsorshipID: contractID,
		Amount:     paymentAmount,
		Status:     paymentStatus,
	}).Error; err != nil {
		t.Fatalf("seed payment: %v", err)
	}

	return contractID, menuID, paymentID
}

func assertContractAndPaymentAmounts(t *testing.T, contractID string, paymentID string, want decimal.Decimal) {
	t.Helper()

	var contract model.ConfirmedSponsorship
	if err := db.DB.First(&contract, "id = ?", contractID).Error; err != nil {
		t.Fatalf("load contract: %v", err)
	}
	if !contract.TotalAmount.Equal(want) {
		t.Fatalf("contract total = %s, want %s", contract.TotalAmount.String(), want.String())
	}

	var payment model.Payment
	if err := db.DB.First(&payment, "id = ?", paymentID).Error; err != nil {
		t.Fatalf("load payment: %v", err)
	}
	if !payment.Amount.Equal(want) {
		t.Fatalf("payment amount = %s, want %s", payment.Amount.String(), want.String())
	}
}

func TestSponsorshipContentChangesSyncWaitingPaymentAmount(t *testing.T) {
	testdb.Open(t)

	contractID, menuID, paymentID := seedPaymentSyncContract(t, "WAITING", decimal.Zero)
	svc := NewSponsorshipContentService()

	unitPrice := decimal.NewFromInt(100)
	menu, err := svc.Add(contractID, SponsorshipContentInput{
		SponsorshipMenuID: menuID,
		Quantity:          2,
		UnitPrice:         &unitPrice,
		ProductionSource:    stringPointer("COMPANY"),
	}, "user-test")
	if err != nil {
		t.Fatalf("create contract menu: %v", err)
	}
	assertContractAndPaymentAmounts(t, contractID, paymentID, decimal.NewFromInt(200))

	quantity := 3
	if _, err := svc.PatchDetails(menu.ID, &quantity, nil, nil, ProductionSourceChange{}, "user-test"); err != nil {
		t.Fatalf("update contract menu: %v", err)
	}
	assertContractAndPaymentAmounts(t, contractID, paymentID, decimal.NewFromInt(300))

	// The last Contract Menu is deleted: the total becomes 0, and a contract
	// with total 0 has no Payment (spec/model.md#Payment).
	if err := svc.Delete(menu.ID, "user-test"); err != nil {
		t.Fatalf("delete contract menu: %v", err)
	}
	assertContractTotal(t, contractID, decimal.Zero)
	assertPaymentRemoved(t, paymentID)
}

func assertContractTotal(t *testing.T, contractID string, want decimal.Decimal) {
	t.Helper()
	var contract model.ConfirmedSponsorship
	if err := db.DB.First(&contract, "id = ?", contractID).Error; err != nil {
		t.Fatalf("load contract: %v", err)
	}
	if !contract.TotalAmount.Equal(want) {
		t.Fatalf("contract total = %s, want %s", contract.TotalAmount.String(), want.String())
	}
}

func assertPaymentRemoved(t *testing.T, paymentID string) {
	t.Helper()
	var count int64
	if err := db.DB.Unscoped().Model(&model.Payment{}).Where("id = ?", paymentID).Count(&count).Error; err != nil {
		t.Fatalf("count payments: %v", err)
	}
	if count != 0 {
		t.Fatalf("payment rows = %d, want 0 (removed)", count)
	}
}

func TestSponsorshipContentChangeRejectsConfirmedPaymentAmountMismatch(t *testing.T) {
	testdb.Open(t)

	contractID, menuID, paymentID := seedPaymentSyncContract(t, "CONFIRMED", decimal.NewFromInt(100))
	svc := NewSponsorshipContentService()

	unitPrice := decimal.NewFromInt(100)
	_, err := svc.Add(contractID, SponsorshipContentInput{
		SponsorshipMenuID: menuID,
		Quantity:          2,
		UnitPrice:         &unitPrice,
		ProductionSource:    stringPointer("COMPANY"),
	}, "user-test")
	if !errors.Is(err, ErrConfirmedPaymentAmountMismatch) {
		t.Fatalf("create contract menu error = %v, want ErrConfirmedPaymentAmountMismatch", err)
	}

	assertContractAndPaymentAmounts(t, contractID, paymentID, decimal.NewFromInt(100))

	var count int64
	if err := db.DB.Model(&model.SponsorshipContent{}).Where("confirmed_sponsorship_id = ?", contractID).Count(&count).Error; err != nil {
		t.Fatalf("count contract menus: %v", err)
	}
	if count != 0 {
		t.Fatalf("contract menu rows after rejected change = %d, want 0", count)
	}
}
