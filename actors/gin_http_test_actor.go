package actors

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mikemyl/testdsl"
	"github.com/mikemyl/testdsl/matchers"
	"github.com/mikemyl/testdsl/messages/received"
)

type HTTPTestUer struct {
	*Actor[*received.HTTPResponse, *http.Request, *testdsl.CapturedData]
}

func NewAuthenticatedHTTPTestUser(t *testing.T, handler http.Handler, clientToken string) *HTTPTestUer {
	t.Helper()
	return newHTTPTestUser(t, handler, clientToken)
}

func NewUnauthenticatedHTTPTestUser(t *testing.T, handler http.Handler) *HTTPTestUer {
	t.Helper()
	return newHTTPTestUser(t, handler, "")
}

func newHTTPTestUser(t *testing.T, handler http.Handler, clientToken string) *HTTPTestUer {
	t.Helper()

	cd := testdsl.NewCapturedData()

	sender := func(req *http.Request) {
		if clientToken != "" {
			req.Header.Set("Authorization", "Bearer "+clientToken)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)

		responseBody, err := io.ReadAll(recorder.Result().Body)
		if err != nil {
			t.Fatalf("Failed to read response body: %v", err)
		}
		cd.AppendResponse(
			&received.HTTPResponse{
				StatusCode: recorder.Result().StatusCode,
				Body:       responseBody,
			},
		)
	}

	actor := NewActor[*received.HTTPResponse, *http.Request, *testdsl.CapturedData](
		t,
		cd,
		sender,
		func() []*received.HTTPResponse { return cd.Responses() },
		&matchers.HTTPResponseMatcher{},
		testdsl.NoWait,
	)

	return &HTTPTestUer{actor}
}
