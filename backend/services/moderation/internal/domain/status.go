package domain

type ReportStatus string

const (
	ReportStatusOpen      ReportStatus = "open"
	ReportStatusInReview  ReportStatus = "in_review"
	ReportStatusResolved  ReportStatus = "resolved"
	ReportStatusDismissed ReportStatus = "dismissed"
)

func (s ReportStatus) IsValid() bool {
	switch s {
	case ReportStatusOpen,
		ReportStatusInReview,
		ReportStatusResolved,
		ReportStatusDismissed:
		return true
	default:
		return false
	}
}

func (s ReportStatus) IsTerminal() bool {
	return s == ReportStatusResolved ||
		s == ReportStatusDismissed
}

func (s ReportStatus) CanTransitionTo(next ReportStatus) bool {
	if !s.IsValid() || !next.IsValid() {
		return false
	}

	if s == next {
		return true
	}

	switch s {
	case ReportStatusOpen:
		return next == ReportStatusInReview ||
			next == ReportStatusResolved ||
			next == ReportStatusDismissed

	case ReportStatusInReview:
		return next == ReportStatusResolved ||
			next == ReportStatusDismissed

	default:
		return false
	}
}
