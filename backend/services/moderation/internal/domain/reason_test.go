package domain

import "testing"

func TestReportReasonIsValid(t *testing.T) {
	for _, tc := range []struct {
		reason ReportReason
		valid  bool
	}{
		{ReportReasonSpam, true},
		{ReportReasonInsult, true},
		{ReportReasonFakeProfile, true},
		{ReportReasonInappropriateContent, true},
		{ReportReasonOther, true},
		{"", false},
		{"unknown", false},
		{"SPAM", false},
	} {
		t.Run(string(tc.reason), func(t *testing.T) {
			if got := tc.reason.IsValid(); got != tc.valid {
				t.Errorf("IsValid(%q) = %t, want %t", tc.reason, got, tc.valid)
			}
		})
	}
}
