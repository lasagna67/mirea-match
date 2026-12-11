package domain

import "testing"

func TestReportStatusIsValid(t *testing.T) {
	for _, value := range []ReportStatus{ReportStatusOpen, ReportStatusInReview, ReportStatusResolved, ReportStatusDismissed, "", "unknown", "OPEN"} {
		t.Run(string(value), func(t *testing.T) {
			want := value == "open" || value == "in_review" || value == "resolved" || value == "dismissed"
			if got := value.IsValid(); got != want {
				t.Errorf("IsValid(%q) = %t, want %t", value, got, want)
			}
		})
	}
}

func TestReportStatusIsTerminal(t *testing.T) {
	for _, value := range []ReportStatus{ReportStatusOpen, ReportStatusInReview, ReportStatusResolved, ReportStatusDismissed, "", "unknown"} {
		t.Run(string(value), func(t *testing.T) {
			want := value == ReportStatusResolved || value == ReportStatusDismissed
			if got := value.IsTerminal(); got != want {
				t.Errorf("IsTerminal(%q) = %t, want %t", value, got, want)
			}
		})
	}
}

func TestReportStatusCanTransitionTo(t *testing.T) {
	statuses := []ReportStatus{ReportStatusOpen, ReportStatusInReview, ReportStatusResolved, ReportStatusDismissed, "unknown"}
	allowed := [5][5]bool{
		{true, true, true, true, false},
		{false, true, true, true, false},
		{false, false, true, false, false},
		{false, false, false, true, false},
		{},
	}
	for i, from := range statuses {
		for j, to := range statuses {
			t.Run(string(from)+"_to_"+string(to), func(t *testing.T) {
				if got := from.CanTransitionTo(to); got != allowed[i][j] {
					t.Errorf("CanTransitionTo(%q, %q) = %t, want %t", from, to, got, allowed[i][j])
				}
			})
		}
	}
}
