package httpresponse

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/lasagna67/mirea-match/backend/services/api-gateway/internal/requestid"
)

type apiError struct {
	Code      string       `json:"code"`
	Message   string       `json:"message"`
	RequestID string       `json:"requestId"`
	Fields    []errorField `json:"fields,omitempty"`
}

type errorField struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

type errorEnvelope struct {
	Error apiError `json:"error"`
}

type errorResponse struct {
	status  int
	code    string
	message string
}

var (
	badRequest         = errorResponse{400, "BAD_REQUEST", "Некорректный запрос."}
	unauthenticated    = errorResponse{401, "UNAUTHENTICATED", "Нужна действующая сессия."}
	forbidden          = errorResponse{403, "FORBIDDEN", "Недостаточно прав либо проверка CSRF/Origin завершилась ошибкой."}
	notFound           = errorResponse{404, "NOT_FOUND", "Ресурс недоступен."}
	conflict           = errorResponse{409, "CONFLICT", "Операция конфликтует с состоянием ресурса."}
	validationFailed   = errorResponse{422, "VALIDATION_FAILED", "Данные запроса не прошли проверку."}
	rateLimited        = errorResponse{429, "RATE_LIMITED", "Превышен лимит запросов."}
	serviceUnavailable = errorResponse{503, "SERVICE_UNAVAILABLE", "Сервис временно недоступен."}
)

func JSON(w http.ResponseWriter, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		status = serviceUnavailable.status
		data, _ = json.Marshal(serviceUnavailable.body(w.Header().Get("X-Request-ID"), nil))
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}

func (e errorResponse) write(w http.ResponseWriter, r *http.Request, fields []errorField) {
	JSON(w, e.status, e.body(requestid.FromContext(r.Context()), fields))
}

func (e errorResponse) body(requestID string, fields []errorField) errorEnvelope {
	return errorEnvelope{Error: apiError{Code: e.code, Message: e.message, RequestID: requestID, Fields: fields}}
}

func BadRequest(w http.ResponseWriter, r *http.Request, message string) {
	response := badRequest
	response.message = message
	response.write(w, r, nil)
}

func Unauthorized(w http.ResponseWriter, r *http.Request) {
	unauthenticated.write(w, r, nil)
}

func Forbidden(w http.ResponseWriter, r *http.Request) {
	forbidden.write(w, r, nil)
}

func ValidationError(w http.ResponseWriter, r *http.Request, names ...string) {
	fields := make([]errorField, 0, len(names))
	for _, name := range names {
		fields = append(fields, errorField{Field: name, Code: "INVALID"})
	}
	validationFailed.write(w, r, fields)
}

func Unavailable(w http.ResponseWriter, r *http.Request) {
	serviceUnavailable.write(w, r, nil)
}

func TooManyRequests(w http.ResponseWriter, r *http.Request, retryAfterSeconds int64) {
	if retryAfterSeconds > 0 {
		w.Header().Set("Retry-After", strconv.FormatInt(retryAfterSeconds, 10))
	}
	rateLimited.write(w, r, nil)
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	notFound.write(w, r, nil)
}

func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	errorResponse{http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Метод не поддерживается для этого маршрута."}.write(w, r, nil)
}
