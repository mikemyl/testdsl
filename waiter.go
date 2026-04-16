package testdsl

import (
	"testing"
	"time"
)

// WaitingStrategy controls how the asserter waits for messages to arrive.
type WaitingStrategy func(assertion func() error) error

// NoWait executes assertions immediately without waiting.
// Use for synchronous request-response testing.
func NoWait(assertion func() error) error {
	return assertion()
}

func PollingWait(t *testing.T, timeout, interval time.Duration, assertion func() error) error {
	t.Helper()

	deadline := time.Now().Add(timeout)
	var lastError error

	for time.Now().Before(deadline) {
		lastError = assertion()
		if lastError == nil {
			break
		}
		t.Logf("polling... %s remaining: %v", time.Until(deadline).Round(time.Second), lastError)
		time.Sleep(interval)
	}
	return lastError
}
