package rpckleem

import (
	"encoding/json"
	"time"

	provider_errors "github.com/kleemapp/kleem-go/internal/healthmanager/provider_errors"
)

// KleemType represents the possible kleem values for a provider.
type KleemType string

const (
	KleemUnknown KleemType = "unknown"
	KleemUp      KleemType = "up"
	KleemDown    KleemType = "down"
)

// ProviderKleem holds the kleem information for a single provider.
type ProviderKleem struct {
	Name              string        `json:"name"`
	LastSuccessAt     time.Time     `json:"-"` // ignore this field during standard marshaling
	LastErrorAt       time.Time     `json:"-"` // ignore this field during standard marshaling
	LastError         error         `json:"-"` // ignore this field during standard marshaling
	Kleem            KleemType    `json:"kleem"`
	TotalDuration     time.Duration `json:"-"` // ignore this field during standard marshaling
	TotalRequests     int64         `json:"total_requests"`
	TotalTimeoutCount int64         `json:"total_timeout_count"`
	TotalErrorCount   int64         `json:"total_error_count"`
}

// MarshalJSON implements custom JSON marshaling for ProviderKleem
func (ps ProviderKleem) MarshalJSON() ([]byte, error) {
	type Alias ProviderKleem // prevent recursive MarshalJSON calls

	// Create a new struct for JSON marshaling
	return json.Marshal(&struct {
		Alias
		LastSuccessAt   int64  `json:"last_success_at"`
		LastErrorAt     int64  `json:"last_error_at"`
		LastError       string `json:"last_error,omitempty"`
		TotalDurationMs int64  `json:"total_duration_ms"` // Include duration as milliseconds
	}{
		Alias:         Alias(ps),
		LastSuccessAt: ps.LastSuccessAt.Unix(),
		LastErrorAt:   ps.LastErrorAt.Unix(),
		LastError: func() string {
			if ps.LastError != nil {
				return ps.LastError.Error()
			}
			return ""
		}(),
		TotalDurationMs: ps.TotalDuration.Milliseconds(), // Convert duration to milliseconds
	})
}

// RpcProviderCallKleem represents the result of an RPC provider call.
type RpcProviderCallKleem struct {
	Name      string
	Timestamp time.Time
	Method    string
	Err       error
	StartTime time.Time
}

// NewRpcProviderKleem processes RpcProviderCallKleem and returns a new ProviderKleem.
func NewRpcProviderKleem(res RpcProviderCallKleem) ProviderKleem {
	kleem := ProviderKleem{
		Name:          res.Name,
		TotalRequests: 1,
		TotalDuration: res.Timestamp.Sub(res.StartTime),
	}

	if res.Err == nil || provider_errors.IsNonCriticalRpcError(res.Err) || provider_errors.IsNonCriticalProviderError(res.Err) {
		kleem.LastSuccessAt = res.Timestamp
		kleem.Kleem = KleemUp
	} else {
		kleem.LastErrorAt = res.Timestamp
		kleem.LastError = res.Err
		kleem.Kleem = KleemDown
		kleem.TotalErrorCount = 1
		if provider_errors.IsTimeoutErr(res.Err) {
			kleem.TotalTimeoutCount = 1
		}
	}

	return kleem
}
