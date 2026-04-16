package messages

// MessageToSend resolves an outbound message using supplementary data.
type MessageToSend[Out, CapturedData any] interface {
	ToMessage(cd CapturedData) Out
}

// ExpectedMessage resolves an expected inbound message using supplementary data.
type ExpectedMessage[In, CapturedData any] interface {
	ToExpectedMessage(cd CapturedData) In
}

// MessageToSendFunc is a function adapter for MessageToSend.
type MessageToSendFunc[Out, CapturedData any] func(cd CapturedData) Out

func (f MessageToSendFunc[Out, CapturedData]) ToMessage(cd CapturedData) Out { return f(cd) }

// ExpectedMessageFunc is a function adapter for ExpectedMessage.
type ExpectedMessageFunc[In, CapturedData any] func(cd CapturedData) In

func (f ExpectedMessageFunc[In, CapturedData]) ToExpectedMessage(cd CapturedData) In { return f(cd) }
