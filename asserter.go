package testdsl

import (
	"fmt"
	"testing"

	"github.com/mikemyl/testdsl/matchers"
	"github.com/mikemyl/testdsl/messages"
)

// MessageSupplier returns the current list of inbound messages.
// Called each time matching is needed (lazy evaluation).
type MessageSupplier[In any] func() []In

// Asserter performs cursor-based message matching.
// Each matched message advances the cursor so it can't be matched again.
type Asserter[In, SupplementaryData any] struct {
	t           *testing.T
	messages    MessageSupplier[In]
	matcher     matchers.Matcher[In]
	waiter      WaitingStrategy
	sd          SupplementaryData
	matchCursor int
}

func NewAsserter[In, SD any](
	t *testing.T,
	sd SD,
	messages MessageSupplier[In],
	matcher matchers.Matcher[In],
	waiter WaitingStrategy,
) *Asserter[In, SD] {
	return &Asserter[In, SD]{
		t:           t,
		sd:          sd,
		messages:    messages,
		matcher:     matcher,
		waiter:      waiter,
		matchCursor: 0,
	}
}

// unasserted returns messages from cursor onwards.
func (a *Asserter[In, SupplementaryData]) unasserted() []In {
	all := a.messages()
	if a.matchCursor >= len(all) {
		return nil
	}

	return all[a.matchCursor:]
}

// Receives asserts that one expected message is present among unasserted messages.
// Advances cursor past the match.
func (a *Asserter[In, SupplementaryData]) Receives(expected messages.ExpectedMessage[In, SupplementaryData]) {
	a.t.Helper()

	resolved := expected.ToExpectedMessage(a.sd)

	err := a.waiter(
		func() error {
			unasserted := a.unasserted()

			idx, err := a.matcher.Contains(unasserted, resolved)
			if err != nil {
				return fmt.Errorf("matching message: %w", err)
			}

			a.matchCursor += idx + 1

			return nil
		},
	)
	if err != nil {
		a.t.Fatalf("Receives: %v", err)
	}
}

func (a *Asserter[In, SupplementaryData]) EventuallyReceives(retryFunc func(), expected messages.ExpectedMessage[In, SupplementaryData]) {
	err := a.waiter(
		func() error {
			retryFunc()
			resolved := expected.ToExpectedMessage(a.sd)
			unasserted := a.unasserted()

			idx, err := a.matcher.Contains(unasserted, resolved)
			if err != nil {
				return fmt.Errorf("matching message: %w", err)
			}

			a.matchCursor += idx + 1

			return nil
		},
	)
	if err != nil {
		a.t.Fatalf("Receives: %v", err)
	}
}

// ReceivesOnly asserts that exactly the given messages are present (no more, no less).
func (a *Asserter[In, SupplementaryData]) ReceivesOnly(expected ...messages.ExpectedMessage[In, SupplementaryData]) {
	a.t.Helper()

	err := a.waiter(
		func() error {
			unasserted := a.unasserted()
			if len(unasserted) != len(expected) {
				return fmt.Errorf("expected %d messages, got %d", len(expected), len(unasserted))
			}

			return nil
		},
	)
	if err != nil {
		a.t.Fatalf("ReceivesOnly: %v", err)
	}

	for _, exp := range expected {
		a.Receives(exp)
	}
}

// ReceivesNothing asserts no unmatched messages remain.
func (a *Asserter[In, SupplementaryData]) ReceivesNothing() {
	a.t.Helper()

	unasserted := a.unasserted()
	if len(unasserted) != 0 {
		a.t.Fatalf("ReceivesNothing: %d unmatched messages remain", len(unasserted))
	}
}
