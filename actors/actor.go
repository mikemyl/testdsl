package actors

import (
	"testing"

	"github.com/mikemyl/testdsl"
	"github.com/mikemyl/testdsl/matchers"
	"github.com/mikemyl/testdsl/messages"
)

// Actor is the base testing actor that sends outbound messages and asserts inbound messages.
type Actor[In, Out, CapturedData any] struct {
	t        *testing.T
	sd       CapturedData
	sender   func(Out)
	asserter *testdsl.Asserter[In, CapturedData]
}

func NewActor[In, Out, SD any](
	t *testing.T,
	sd SD,
	sender func(Out),
	messages testdsl.MessageSupplier[In],
	matcher matchers.Matcher[In],
	waiter testdsl.WaitingStrategy,
) *Actor[In, Out, SD] {
	return &Actor[In, Out, SD]{
		t:        t,
		sd:       sd,
		sender:   sender,
		asserter: testdsl.NewAsserter[In, SD](t, sd, messages, matcher, waiter),
	}
}

// Sends resolves the message using supplementary data and sends it.
func (a *Actor[In, Out, CapturedData]) Sends(msg messages.MessageToSend[Out, CapturedData]) {
	a.t.Helper()
	resolved := msg.ToMessage(a.sd)
	a.sender(resolved)
}

// Receives asserts one expected message among unasserted inbound messages.
func (a *Actor[In, Out, CapturedData]) Receives(expected messages.ExpectedMessage[In, CapturedData]) {
	a.t.Helper()
	a.asserter.Receives(expected)
}

// EventuallyReceives polls by repeatedly sending a message and checking the response
// until it matches or the timeout expires.
func (a *Actor[In, Out, CapturedData]) EventuallyReceives(msg messages.MessageToSend[Out, CapturedData], expected messages.ExpectedMessage[In, CapturedData]) {
	a.t.Helper()
	a.asserter.EventuallyReceives(
		func() {
			resolved := msg.ToMessage(a.sd)
			a.sender(resolved)
		}, expected,
	)
}
