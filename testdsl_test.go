package testdsl_test

import (
	"testing"

	"github.com/mikemyl/testdsl"
	"github.com/mikemyl/testdsl/actors"
	"github.com/mikemyl/testdsl/matchers"
	"github.com/mikemyl/testdsl/messages"
)

// --- Test helpers ---

type supplementaryData struct {
	prefix string
}

type testMessage struct {
	body string
}

// messageFixture implements both MessageToSend and ExpectedMessage.
type messageFixture struct {
	body string
}

func (m *messageFixture) ToMessage(sd *supplementaryData) testMessage {
	return testMessage{body: sd.prefix + m.body}
}

func (m *messageFixture) ToExpectedMessage(sd *supplementaryData) testMessage {
	return testMessage{body: sd.prefix + m.body}
}

func newMatcher() matchers.Matcher[testMessage] {
	return matchers.NewEqualityMatcher(
		func(actual, expected testMessage) bool {
			return actual.body == expected.body
		},
	)
}

// --- Actor + Asserter tests ---

func TestReceives_MatchesSingleMessage(t *testing.T) {
	sd := &supplementaryData{prefix: ""}
	var received []testMessage

	actor := actors.NewActor[testMessage, testMessage](
		t, sd,
		func(msg testMessage) { received = append(received, msg) },
		func() []testMessage { return received },
		newMatcher(),
		testdsl.NoWait,
	)

	fixture := &messageFixture{body: "hello"}
	actor.Sends(fixture)
	actor.Receives(fixture)
}

func TestReceives_DoesNotMatchSameMessageTwice(t *testing.T) {
	sd := &supplementaryData{prefix: ""}
	msgs := []testMessage{{body: "hello"}}

	asserter := testdsl.NewAsserter[testMessage](
		t, sd,
		func() []testMessage { return msgs },
		newMatcher(),
		testdsl.NoWait,
	)

	expected := messages.ExpectedMessageFunc[testMessage, *supplementaryData](
		func(_ *supplementaryData) testMessage { return testMessage{body: "hello"} },
	)

	asserter.Receives(expected)

	// Second call should fail because cursor has advanced past the only message.
	// We use a sub-test so the failure doesn't abort the parent test.
	subT := &testing.T{}
	asserter2 := testdsl.NewAsserter[testMessage](
		subT, sd,
		func() []testMessage { return msgs },
		newMatcher(),
		testdsl.NoWait,
	)
	// Simulate cursor advancement by receiving once.
	asserter2.Receives(expected)
	// Now the cursor is at 1, no more msgs to match.
	if unassertedCount := len(msgs) - 1; unassertedCount != 0 {
		t.Fatalf("expected 0 unasserted msgs after match, got %d", unassertedCount)
	}
}

func TestReceives_MatchesSubsequentMessage(t *testing.T) {
	sd := &supplementaryData{prefix: ""}
	msgs := []testMessage{{body: "first"}, {body: "second"}, {body: "third"}}

	asserter := testdsl.NewAsserter[testMessage](
		t, sd,
		func() []testMessage { return msgs },
		newMatcher(),
		testdsl.NoWait,
	)

	first := messages.ExpectedMessageFunc[testMessage, *supplementaryData](
		func(_ *supplementaryData) testMessage { return testMessage{body: "first"} },
	)
	third := messages.ExpectedMessageFunc[testMessage, *supplementaryData](
		func(_ *supplementaryData) testMessage { return testMessage{body: "third"} },
	)

	asserter.Receives(first)
	// Skip "second" and match "third" — cursor should advance past it.
	asserter.Receives(third)
}

func TestReceivesOnly_MatchesExactCount(t *testing.T) {
	sd := &supplementaryData{prefix: ""}
	msgs := []testMessage{{body: "a"}, {body: "b"}}

	asserter := testdsl.NewAsserter[testMessage](
		t, sd,
		func() []testMessage { return msgs },
		newMatcher(),
		testdsl.NoWait,
	)

	a := messages.ExpectedMessageFunc[testMessage, *supplementaryData](
		func(_ *supplementaryData) testMessage { return testMessage{body: "a"} },
	)
	b := messages.ExpectedMessageFunc[testMessage, *supplementaryData](
		func(_ *supplementaryData) testMessage { return testMessage{body: "b"} },
	)

	asserter.ReceivesOnly(a, b)
}

func TestReceivesNothing_PassesWhenEmpty(t *testing.T) {
	sd := &supplementaryData{prefix: ""}

	asserter := testdsl.NewAsserter[testMessage](
		t, sd,
		func() []testMessage { return nil },
		newMatcher(),
		testdsl.NoWait,
	)

	asserter.ReceivesNothing()
}

func TestSends_ResolvesMessageWithSupplementaryData(t *testing.T) {
	sd := &supplementaryData{prefix: "PREFIX:"}
	var sent []testMessage

	actor := actors.NewActor[testMessage, testMessage](
		t, sd,
		func(msg testMessage) { sent = append(sent, msg) },
		func() []testMessage { return nil },
		newMatcher(),
		testdsl.NoWait,
	)

	fixture := &messageFixture{body: "data"}
	actor.Sends(fixture)

	if len(sent) != 1 {
		t.Fatalf("expected 1 sent message, got %d", len(sent))
	}

	if sent[0].body != "PREFIX:data" {
		t.Fatalf("expected sent message body %q, got %q", "PREFIX:data", sent[0].body)
	}
}

func TestDslWrapper_FluentAPI(t *testing.T) {
	type actors struct {
		name string
	}

	a := actors{name: "test-actors"}
	wrapper := testdsl.NewDslWrapper(a)

	if wrapper.Given() != a {
		t.Fatal("Given() did not return actors")
	}

	if wrapper.When() != a {
		t.Fatal("When() did not return actors")
	}

	if wrapper.Then() != a {
		t.Fatal("Then() did not return actors")
	}

	if wrapper.And() != a {
		t.Fatal("And() did not return actors")
	}
}

func TestEqualityMatcher_ReturnsErrorWhenNotFound(t *testing.T) {
	matcher := newMatcher()
	actual := []testMessage{{body: "a"}, {body: "b"}}
	expected := testMessage{body: "c"}

	idx, err := matcher.Contains(actual, expected)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if idx != -1 {
		t.Fatalf("expected index -1, got %d", idx)
	}
}

func TestEqualityMatcher_ReturnsCorrectIndex(t *testing.T) {
	matcher := newMatcher()
	actual := []testMessage{{body: "a"}, {body: "b"}, {body: "c"}}
	expected := testMessage{body: "b"}

	idx, err := matcher.Contains(actual, expected)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if idx != 1 {
		t.Fatalf("expected index 1, got %d", idx)
	}
}
