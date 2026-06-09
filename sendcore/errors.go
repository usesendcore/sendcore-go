package sendcore

import "fmt"

type SendCoreError struct {
	StatusCode int                    `json:"statusCode"`
	Message    string                 `json:"message"`
	Detail     map[string]interface{} `json:"detail,omitempty"`
}

func (e *SendCoreError) Error() string {
	if e.Detail != nil {
		return fmt.Sprintf("sendcore: %d %s (detail: %v)", e.StatusCode, e.Message, e.Detail)
	}
	return fmt.Sprintf("sendcore: %d %s", e.StatusCode, e.Message)
}

func (e *SendCoreError) IsRateLimited() bool {
	return e.StatusCode == 429
}

func (e *SendCoreError) IsUnauthorized() bool {
	return e.StatusCode == 401
}

func (e *SendCoreError) IsServerError() bool {
	return e.StatusCode >= 500 && e.StatusCode < 600
}

func IsSendCoreError(err error) bool {
	_, ok := err.(*SendCoreError)
	return ok
}
