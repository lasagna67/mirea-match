package httpresponse

import (
	"net/http"
	"slices"
	"strconv"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RPCError translates an upstream failure. Only statuses in the operation's
// OpenAPI contract are returned; an unexpected status becomes 503.
func RPCError(w http.ResponseWriter, r *http.Request, err error, allowedStatuses ...int) {
	rpcStatus := status.Convert(err)
	response := serviceUnavailable
	var fields []errorField
	switch rpcStatus.Code() {
	case codes.InvalidArgument:
		response = badRequest
		for _, detail := range rpcStatus.Details() {
			violations, ok := detail.(*errdetails.BadRequest)
			if !ok || !slices.Contains(allowedStatuses, validationFailed.status) {
				continue
			}
			response = validationFailed
			for _, violation := range violations.GetFieldViolations() {
				if violation.GetField() != "" {
					fields = append(fields, errorField{Field: violation.GetField(), Code: "INVALID"})
				}
			}
		}
	case codes.Unauthenticated:
		response = unauthenticated
	case codes.PermissionDenied:
		response = forbidden
	case codes.NotFound:
		response = notFound
	case codes.AlreadyExists, codes.Aborted, codes.FailedPrecondition:
		response = conflict
	case codes.ResourceExhausted:
		response = rateLimited
	}

	if response.status != serviceUnavailable.status && !slices.Contains(allowedStatuses, response.status) {
		Unavailable(w, r)
		return
	}
	if response.status == rateLimited.status {
		writeRetryAfter(w, rpcStatus)
	}
	response.write(w, r, fields)
}

func writeRetryAfter(w http.ResponseWriter, rpcStatus *status.Status) {
	for _, detail := range rpcStatus.Details() {
		retry, ok := detail.(*errdetails.RetryInfo)
		if !ok {
			continue
		}
		delay := retry.GetRetryDelay()
		if delay == nil || !delay.IsValid() || delay.AsDuration() <= 0 {
			continue
		}
		seconds := delay.GetSeconds()
		if delay.GetNanos() > 0 {
			seconds++
		}
		w.Header().Set("Retry-After", strconv.FormatInt(seconds, 10))
		return
	}
}
