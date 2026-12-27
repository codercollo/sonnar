package domain_test

import (
	"testing"

	"github.com/codercollo/sonnar/backend/internal/domain"
)

func int64Ptr(v int64) *int64 { return &v }

func TestComputeInvoiceAmountKES(t *testing.T) {
	policy := domain.LadderPolicy{
		RateKES:       200,
		SmallFloorKES: 5_000,
		MidFloorKES:   7_500,
		MidCapKES:     int64Ptr(35_000),
		LargeFloorKES: 40_000,
		LargeCapKES:   int64Ptr(50_000),
	}

	cases := []struct {
		name      string
		tier      domain.PriceTier
		faces     int
		wantAmt   int64
		wantFloor int64
		wantCap   *int64
		wantErr   bool
	}{
		{"small floor at 0", domain.TierSmall, 0, 5_000, 5_000, nil, false},
		{"small at 25 (floor)", domain.TierSmall, 25, 5_000, 5_000, nil, false},
		{"small at 26", domain.TierSmall, 26, 5_200, 5_000, nil, false},
		{"small at 30", domain.TierSmall, 30, 6_000, 5_000, nil, false},
		{"mid at 31 (floor)", domain.TierMid, 31, 7_500, 7_500, int64Ptr(35_000), false},
		{"mid at 175 (cap)", domain.TierMid, 175, 35_000, 7_500, int64Ptr(35_000), false},
		{"large at 176 (floor)", domain.TierLarge, 176, 40_000, 40_000, int64Ptr(50_000), false},
		{"large at 250 (cap)", domain.TierLarge, 250, 50_000, 40_000, int64Ptr(50_000), false},
		{"negative faces", domain.TierSmall, -1, 0, 0, nil, true},
		{"unknown tier", domain.PriceTier("pilot"), 10, 0, 0, nil, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			amt, floor, capVal, err := domain.ComputeInvoiceAmountKES(tc.tier, tc.faces, policy)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if amt != tc.wantAmt || floor != tc.wantFloor {
				t.Fatalf("got amt=%d floor=%d, want amt=%d floor=%d", amt, floor, tc.wantAmt, tc.wantFloor)
			}
			if (capVal == nil) != (tc.wantCap == nil) || (capVal != nil && *capVal != *tc.wantCap) {
				t.Fatalf("cap mismatch: got %v, want %v", capVal, tc.wantCap)
			}
		})
	}
}
