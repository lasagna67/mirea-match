package domain

import "errors"

var (
	ErrReportNotFound          = errors.New("report not found")
	ErrInvalidReport           = errors.New("invalid report")
	ErrInvalidReason           = errors.New("invalid report reason")
	ErrInvalidStatus           = errors.New("invalid report status")
	ErrSelfReport              = errors.New("cannot report yourself")
	ErrReportConflict          = errors.New("report status has changed")
	ErrInvalidStatusTransition = errors.New("invalid report status transition")
	ErrInvalidCursor           = errors.New("invalid cursor")
	ErrInvalidLimit            = errors.New("invalid limit")
)
