package domain

type ReportReason string

const (
	ReportReasonSpam                 ReportReason = "spam"
	ReportReasonInsult               ReportReason = "insult"
	ReportReasonFakeProfile          ReportReason = "fake_profile"
	ReportReasonInappropriateContent ReportReason = "inappropriate_content"
	ReportReasonOther                ReportReason = "other"
)

func (r ReportReason) IsValid() bool {
	switch r {
	case ReportReasonSpam,
		ReportReasonInsult,
		ReportReasonFakeProfile,
		ReportReasonInappropriateContent,
		ReportReasonOther:
		return true
	default:
		return false
	}
}
