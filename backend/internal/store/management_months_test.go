package store

import (
	"testing"

	"personnel-management-go/internal/types"
)

func TestManagementMonthsSupportHalfMonthSteps(t *testing.T) {
	s := newTestManagedStore(t)
	defer s.Close()
	if err := s.CreateSemesterMember(types.CreateMemberRequest{Username: "half-owner", RealName: "半月负责人", Role: "OWNER", InitialPassword: "strong-member-password"}); err != nil {
		t.Fatal(err)
	}
	summary, err := s.GetFinanceSummaryForRange("2026-09-01", "2026-09-30", nil, true, 0.5, "", "ADMIN")
	if err != nil || summary.ManagementAmount != 600 || summary.TotalAmount != 600 {
		t.Fatalf("finance half month: %+v, %v", summary, err)
	}
	conditions := types.MonthlyConditions{OutputMonth: "2026-09", StartDate: "2026-09-01", EndDate: "2026-09-30", IncludeManagement: true, ManagementMonths: 1.5}
	preview, err := s.PreviewMonthlyReport(conditions)
	if err != nil || preview.OriginalTotal != "1800.00" || preview.Conditions.ManagementMonths != 1.5 {
		t.Fatalf("monthly half month: %+v, %v", preview, err)
	}
	for _, months := range []float64{-0.5, 0.25, 12.5} {
		conditions.ManagementMonths = months
		if _, err := s.PreviewMonthlyReport(conditions); err == nil {
			t.Fatalf("invalid management months accepted: %v", months)
		}
	}
}
