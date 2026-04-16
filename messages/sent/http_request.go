package sent

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/mikemyl/testdsl"
	"github.com/mikemyl/testdsl/messages"
	"github.com/mikemyl/testdsl/messages/received"
)

func NewHTTPRequestToSend[T any](
	httpMethod string,
	urlBuilder func(cd *testdsl.CapturedData) string,
	generateRequest func(cd *testdsl.CapturedData) *T,
) *HTTPRequestToSend[T] {
	return &HTTPRequestToSend[T]{
		generateRequestBody: generateRequest,
		modifiers:           []testdsl.Modifier[T]{},
		httpMethod:          httpMethod,
		urlResolver:         urlBuilder,
	}
}

func NoBody[T any](_ *testdsl.CapturedData) *T {
	return nil
}

// StaticURL returns a URL resolver that always returns the given URL, ignoring CapturedData.
func StaticURL(url string) func(*testdsl.CapturedData) string {
	return func(_ *testdsl.CapturedData) string { return url }
}

type HTTPRequestToSend[T any] struct {
	generateRequestBody func(cd *testdsl.CapturedData) *T
	modifiers           []testdsl.Modifier[T]
	httpMethod          string
	urlResolver         func(cd *testdsl.CapturedData) string
}

func (r *HTTPRequestToSend[T]) ToMessage(cd *testdsl.CapturedData) *http.Request {
	requestBody := r.generateRequestBody(cd)
	if requestBody != nil {
		for _, modifier := range r.modifiers {
			modifier(requestBody)
		}
	}
	var bodyBytes []byte
	if requestBody != nil {
		var err error
		bodyBytes, err = json.Marshal(requestBody)
		if err != nil {
			panic("Failed to marshal request body: " + err.Error())
		}
	}
	url := r.urlResolver(cd)
	req, _ := http.NewRequestWithContext(context.Background(), r.httpMethod, url, bytes.NewBuffer(bodyBytes))
	return req
}

func (r *HTTPRequestToSend[T]) WithMod(modifier testdsl.Modifier[T]) *HTTPRequestToSend[T] {
	r.modifiers = append(r.modifiers, modifier)
	return r
}

func ExpectedNotFoundResponse(message string) messages.ExpectedMessageFunc[*received.HTTPResponse, *testdsl.CapturedData] {
	return func(cd *testdsl.CapturedData) *received.HTTPResponse {
		requestID := cd.LastRequestID()
		response := received.ErrorResponse{
			RequestID:    requestID,
			ErrorMessage: message,
		}
		body, err := json.Marshal(response)
		if err != nil {
			panic("Failed to marshal expected error lastResponse: " + err.Error())
		}
		return &received.HTTPResponse{StatusCode: http.StatusNotFound, Body: body}
	}
}

func ExpectedBadRequestResponse(message string) messages.ExpectedMessageFunc[*received.HTTPResponse, *testdsl.CapturedData] {
	return func(cd *testdsl.CapturedData) *received.HTTPResponse {
		requestID := cd.LastRequestID()
		response := received.ErrorResponse{
			RequestID:    requestID,
			ErrorMessage: message,
		}
		body, err := json.Marshal(response)
		if err != nil {
			panic("Failed to marshal expected error lastResponse: " + err.Error())
		}
		return &received.HTTPResponse{StatusCode: http.StatusBadRequest, Body: body}
	}
}

func ExpectedNoContentResponse() messages.ExpectedMessageFunc[*received.HTTPResponse, *testdsl.CapturedData] {
	return func(_ *testdsl.CapturedData) *received.HTTPResponse {
		return &received.HTTPResponse{StatusCode: http.StatusNoContent, Body: []byte{}}
	}
}
