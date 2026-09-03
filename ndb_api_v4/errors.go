package ndb_api_v4

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	sdkclient "github.com/nutanix-core/ntnx-api-go-sdk-internal/era-airavata-go-client/client"
)

// ErrorKind is a controller-oriented error classification.
type ErrorKind string

const (
	ErrorKindUnknown   ErrorKind = "UNKNOWN"
	ErrorKindNotFound  ErrorKind = "NOT_FOUND"
	ErrorKindConflict  ErrorKind = "CONFLICT"
	ErrorKindRetryable ErrorKind = "RETRYABLE"
	ErrorKindTerminal  ErrorKind = "TERMINAL"
)

// APIError retains useful status and SDK error information.
type APIError struct {
	Kind       ErrorKind
	StatusCode int
	Code       string
	Message    string
	Cause      error
}

func (e *APIError) Error() string {
	if e.StatusCode != 0 {
		return fmt.Sprintf("NDB v4 API error (%d, %s): %s", e.StatusCode, e.Kind, e.Message)
	}
	return fmt.Sprintf("NDB v4 API error (%s): %s", e.Kind, e.Message)
}

func (e *APIError) Unwrap() error {
	return e.Cause
}

// NormalizeError converts generated SDK and transport errors to APIError.
func NormalizeError(err error) error {
	if err == nil {
		return nil
	}
	var normalized *APIError
	if errors.As(err, &normalized) {
		return normalized
	}

	var sdkError sdkclient.GenericOpenAPIError
	if errors.As(err, &sdkError) {
		statusCode := statusCodeFromStatus(sdkError.Status)
		code, message := errorBodyDetails(sdkError.Body)
		if message == "" {
			message = strings.TrimSpace(string(sdkError.Body))
		}
		if message == "" {
			message = sdkError.Status
		}
		return &APIError{
			Kind:       classifyStatus(statusCode),
			StatusCode: statusCode,
			Code:       code,
			Message:    message,
			Cause:      err,
		}
	}

	var networkError net.Error
	if errors.As(err, &networkError) {
		kind := ErrorKindUnknown
		if networkError.Timeout() || networkError.Temporary() {
			kind = ErrorKindRetryable
		}
		return &APIError{Kind: kind, Message: err.Error(), Cause: err}
	}
	return &APIError{Kind: ErrorKindUnknown, Message: err.Error(), Cause: err}
}

// IsNotFound reports whether err represents HTTP 404.
func IsNotFound(err error) bool {
	return hasErrorKind(err, ErrorKindNotFound)
}

// IsConflict reports whether err represents a conflict or failed precondition.
func IsConflict(err error) bool {
	return hasErrorKind(err, ErrorKindConflict)
}

// IsRetryable reports whether retrying the operation may succeed.
func IsRetryable(err error) bool {
	return hasErrorKind(err, ErrorKindRetryable)
}

// IsTerminal reports whether the request is known not to benefit from retries.
func IsTerminal(err error) bool {
	return hasErrorKind(err, ErrorKindTerminal) ||
		hasErrorKind(err, ErrorKindNotFound) ||
		hasErrorKind(err, ErrorKindConflict)
}

func hasErrorKind(err error, kind ErrorKind) bool {
	var apiError *APIError
	return errors.As(err, &apiError) && apiError.Kind == kind
}

func retryableError(message string) error {
	return &APIError{Kind: ErrorKindRetryable, Message: message}
}

func classifyStatus(statusCode int) ErrorKind {
	switch {
	case statusCode == 404:
		return ErrorKindNotFound
	case statusCode == 409 || statusCode == 412:
		return ErrorKindConflict
	case statusCode == 408 || statusCode == 425 || statusCode == 429 || statusCode >= 500:
		return ErrorKindRetryable
	case statusCode >= 400:
		return ErrorKindTerminal
	default:
		return ErrorKindUnknown
	}
}

func statusCodeFromStatus(status string) int {
	field := strings.Fields(status)
	if len(field) == 0 {
		return 0
	}
	statusCode, _ := strconv.Atoi(field[0])
	return statusCode
}

func errorBodyDetails(body []byte) (string, string) {
	var payload interface{}
	if json.Unmarshal(body, &payload) != nil {
		return "", ""
	}
	return findStringField(payload, "code"), findStringField(payload, "message", "error", "detail")
}

func findStringField(value interface{}, names ...string) string {
	switch typed := value.(type) {
	case map[string]interface{}:
		for _, name := range names {
			for key, item := range typed {
				if strings.EqualFold(key, name) {
					if text, ok := item.(string); ok && text != "" {
						return text
					}
				}
			}
		}
		for _, item := range typed {
			if found := findStringField(item, names...); found != "" {
				return found
			}
		}
	case []interface{}:
		for _, item := range typed {
			if found := findStringField(item, names...); found != "" {
				return found
			}
		}
	}
	return ""
}

func terminalError(message string) error {
	return &APIError{Kind: ErrorKindTerminal, Message: message}
}
