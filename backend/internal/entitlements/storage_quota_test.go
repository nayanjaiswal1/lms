package entitlements

import (
	"errors"
	"testing"
)

func TestValidateQuota_StorageIsARunningTotal(t *testing.T) {
	if err := validateQuota(StorageQuotaKey, 5<<30, PeriodTotal); err != nil {
		t.Fatalf("total period: %v", err)
	}
	if err := validateQuota(StorageQuotaKey, 5<<30, PeriodMonth); !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("monthly storage must be rejected, got %v", err)
	}
}
