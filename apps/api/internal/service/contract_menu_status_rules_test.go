package service

import (
	"errors"
	"testing"
)

func TestValidateManualSponsorshipContentStatus(t *testing.T) {
	cases := []struct {
		name                 string
		productionSource       *string
		productionDepartment *string
		status               string
		activeFiles          int64
		wantErr              error
	}{
		{name: "obsolete producing cannot be written", status: "PRODUCING", wantErr: ErrInvalidSponsorshipContentStatus},
		{name: "company waiting", productionSource: stringPointer("COMPANY"), status: "WAITING"},
		{name: "manual recovery may request", productionSource: stringPointer("COMPANY"), status: "REQUESTED"},
		{name: "provisional submission is valid", productionSource: stringPointer(ProductionSourceContinued), status: "PROVISIONAL_SUBMITTED"},
		{name: "material completion is valid", productionSource: stringPointer("INTERNAL"), status: "MATERIAL_COMPLETED"},
		{name: "company reviewing is valid", productionSource: stringPointer("INTERNAL"), status: "COMPANY_REVIEWING"},
		{name: "files do not block recovery", productionSource: stringPointer("INTERNAL"), status: "REQUESTED", activeFiles: 1},
		{name: "legacy submitted cannot be written", status: "SUBMITTED", wantErr: ErrInvalidSponsorshipContentStatus},
		{name: "unknown status", status: "UNKNOWN", wantErr: ErrInvalidSponsorshipContentStatus},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := validateManualSponsorshipContentStatus(
				testCase.productionSource,
				testCase.productionDepartment,
				testCase.status,
				testCase.activeFiles,
			)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
