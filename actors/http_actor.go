package actors

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mikemyl/testdsl"
	"github.com/mikemyl/testdsl/matchers"
	"github.com/mikemyl/testdsl/messages/received"
)

type HTTPUser struct {
	*Actor[*received.HTTPResponse, *http.Request, *testdsl.CapturedData]
}

type HTTPUserOption func(*httpUserConfig)

type httpUserConfig struct {
	pollTimeout  time.Duration
	pollInterval time.Duration
	capturedData *testdsl.CapturedData
}

func WithPollingTimeout(timeout, interval time.Duration) HTTPUserOption {
	return func(c *httpUserConfig) {
		c.pollTimeout = timeout
		c.pollInterval = interval
	}
}

func NewAuthenticatedHTTPUser(t *testing.T, baseURL, token string, opts ...HTTPUserOption) *HTTPUser {
	t.Helper()

	cfg := &httpUserConfig{
		pollTimeout:  30 * time.Second,
		pollInterval: 3 * time.Second,
		capturedData: nil,
	}
	for _, opt := range opts {
		opt(cfg)
	}

	var sd *testdsl.CapturedData
	if cfg.capturedData != nil {
		sd = cfg.capturedData.Fork()
	} else {
		sd = testdsl.NewCapturedData()
	}

	httpClient := &http.Client{
		Transport:     http.DefaultTransport,
		CheckRedirect: nil,
		Jar:           nil,
		Timeout:       0,
	}

	sender := func(req *http.Request) {
		t.Helper()
		req.URL.Scheme = ""
		req.URL.Host = ""
		fullURL := baseURL + req.URL.String()

		var body io.Reader
		if req.Body != nil {
			bodyBytes, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			body = bytes.NewReader(bodyBytes)
		}

		httpReq, err := http.NewRequestWithContext(context.Background(), req.Method, fullURL, body) //nolint:gosec // test helper — URL is from test fixtures
		require.NoError(t, err)
		httpReq.Header.Set("Authorization", "Bearer "+token)
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := httpClient.Do(httpReq) //nolint:gosec // test helper — URL is from test fixtures
		require.NoError(t, err)
		defer resp.Body.Close()

		respBody, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		sd.AppendResponse(
			&received.HTTPResponse{
				StatusCode: resp.StatusCode,
				Body:       respBody,
			},
		)
	}

	actor := NewActor[*received.HTTPResponse, *http.Request, *testdsl.CapturedData](
		t,
		sd,
		sender,
		func() []*received.HTTPResponse { return sd.Responses() },
		&matchers.HTTPResponseMatcher{},
		func(assertion func() error) error {
			return testdsl.PollingWait(t, cfg.pollTimeout, cfg.pollInterval, assertion)
		},
	)

	return &HTTPUser{actor}
}
