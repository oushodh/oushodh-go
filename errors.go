package oushodh

import (
	"errors"
	"fmt"
	"time"
)

// Error is every error the client returns after it sends a request.
//
// Status is the HTTP status, or 0 when the request never got an answer (a network fault or a timeout).
// Code is the API's error code, such as "not_found" or "plan_required". Message is for people: match on
// Code or on the sentinel errors with errors.Is, never on Message.
type Error struct {
	Status     int
	Code       string
	Message    string
	RetryAfter time.Duration

	err error
}

// Sentinel errors to use with errors.Is. A family matches every error with that status; a code matches
// only that code.
var (
	ErrBadRequest    = errors.New("oushodh: bad request")       // 400
	ErrInvalidCursor = errors.New("oushodh: invalid cursor")    // code invalid_cursor
	ErrUnauthorized  = errors.New("oushodh: unauthorized")      // 401
	ErrForbidden     = errors.New("oushodh: forbidden")         // 403: plan_required or plan_expired
	ErrPlanRequired  = errors.New("oushodh: plan required")     // code plan_required
	ErrPlanExpired   = errors.New("oushodh: plan expired")      // code plan_expired
	ErrNotFound      = errors.New("oushodh: not found")         // 404
	ErrBodyTooLarge  = errors.New("oushodh: body too large")    // code body_too_large
	ErrRateLimited   = errors.New("oushodh: too many requests") // 429: any 429 code
	ErrQuotaExceeded = errors.New("oushodh: quota exceeded")    // code quota_exceeded
	ErrDailyLimit    = errors.New("oushodh: daily limit")       // code daily_page_limit, daily_search_limit, sweep_paused or daily_limit
	ErrServer        = errors.New("oushodh: server error")      // 5xx
	ErrBusy          = errors.New("oushodh: busy")              // code busy
	ErrNetwork       = errors.New("oushodh: network error")     // no answer, including timeouts
)

func (e *Error) Error() string {
	if e.Code == "" {
		return "oushodh: " + e.Message
	}

	return fmt.Sprintf("oushodh: HTTP %d %s: %s", e.Status, e.Code, e.Message)
}

// Unwrap gives the network error under a Status 0 error, so errors.Is(err, context.DeadlineExceeded) works.
func (e *Error) Unwrap() error {
	return e.err
}

func (e *Error) Is(target error) bool {
	switch target {
	case ErrBadRequest:
		return e.Status == 400
	case ErrInvalidCursor:
		return e.Code == "invalid_cursor"
	case ErrUnauthorized:
		return e.Status == 401
	case ErrForbidden:
		return e.Status == 403
	case ErrPlanRequired:
		return e.Code == "plan_required"
	case ErrPlanExpired:
		return e.Code == "plan_expired"
	case ErrBodyTooLarge:
		return e.Code == "body_too_large"
	case ErrNotFound:
		return e.Status == 404
	case ErrRateLimited:
		return e.Status == 429
	case ErrQuotaExceeded:
		return e.Code == "quota_exceeded"
	case ErrDailyLimit:
		return e.Code == "daily_page_limit" || e.Code == "daily_search_limit" || e.Code == "sweep_paused" || e.Code == "daily_limit"
	case ErrServer:
		return e.Status >= 500
	case ErrBusy:
		return e.Code == "busy"
	case ErrNetwork:
		return e.Status == 0
	}

	return false
}
