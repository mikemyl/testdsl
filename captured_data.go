package testdsl

import (
	"fmt"

	"github.com/mikemyl/testdsl/messages/received"
)

type CapturedData struct {
	responses []*received.HTTPResponse
	captured  map[any]any
}

func NewCapturedData() *CapturedData {
	return &CapturedData{
		responses: []*received.HTTPResponse{},
		captured:  map[any]any{},
	}
}

// Fork creates a new CapturedData that inherits all captured key-value pairs
// but starts with a fresh (empty) response list. This is useful for sharing
// setup data (e.g. pre-created entities) across tests while keeping per-test
// response isolation.
func (sd *CapturedData) Fork() *CapturedData {
	forked := NewCapturedData()
	for k, v := range sd.captured {
		forked.captured[k] = v
	}
	return forked
}

func (sd *CapturedData) AppendResponse(r *received.HTTPResponse) {
	sd.responses = append(sd.responses, r)
}

func (sd *CapturedData) LastResponse() *received.HTTPResponse {
	if len(sd.responses) == 0 {
		return nil
	}
	return sd.responses[len(sd.responses)-1]
}

func (sd *CapturedData) LastRequestID() string {
	return received.GetHTTPRequestID(sd.LastResponse())
}

func (sd *CapturedData) Responses() []*received.HTTPResponse {
	return sd.responses
}

// Capture stores a typed value in the supplementary data, keyed by an arbitrary key.
// Recommended to define a custom key type for each entity type to avoid collisions.
//
//
// Example:
//
//	type UserKey struct{ Email string }

func Capture[T any](cd *CapturedData, key any, val T) {
	cd.captured[key] = val
}

// GetCaptured retrieves a previously captured value. Panics if the key is missing or wrong type.
func GetCaptured[T any](cd *CapturedData, key any) T {
	val, ok := cd.captured[key]
	if !ok {
		panic(fmt.Sprintf("no captured data for key %v", key))
	}
	typed, ok := val.(T)
	if !ok {
		panic("captured data has wrong type")
	}
	return typed
}
