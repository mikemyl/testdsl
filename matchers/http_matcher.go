package matchers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/mikemyl/testdsl/messages/received"
)

// BeautifyJSON formats JSON bytes with indentation.
func BeautifyJSON(byteArr []byte) []byte {
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, byteArr, "", "    "); err != nil {
		panic(err)
	}
	return prettyJSON.Bytes()
}

// HTTPResponseMatcher implements Matcher[*received.HTTPResponse].
// It compares status codes and beautified JSON bodies.
type HTTPResponseMatcher struct{}

func (m *HTTPResponseMatcher) Contains(actual []*received.HTTPResponse, expected *received.HTTPResponse) (int, error) {
	for i, a := range actual {
		if m.matches(a, expected) {
			return i, nil
		}
	}
	return -1, m.mismatchError(actual, expected)
}

func (m *HTTPResponseMatcher) matches(actual, expected *received.HTTPResponse) bool {
	if actual.StatusCode != expected.StatusCode {
		return false
	}
	if actual.StatusCode == http.StatusNoContent {
		return len(expected.Body) == 0
	}
	return string(BeautifyJSON(actual.Body)) == string(BeautifyJSON(expected.Body))
}

func (m *HTTPResponseMatcher) mismatchError(actual []*received.HTTPResponse, expected *received.HTTPResponse) error {
	if len(actual) == 0 {
		return fmt.Errorf(
			"no actual responses to match against.\nExpected status: %d\nExpected body:\n%s",
			expected.StatusCode, string(expected.Body),
		)
	}
	last := actual[len(actual)-1]
	return fmt.Errorf(
		"expected response not found.\nExpected status: %d\nExpected body:\n%s\nLast actual status: %d\nLast actual body:\n%s",
		expected.StatusCode, string(expected.Body), last.StatusCode, string(BeautifyJSON(last.Body)),
	)
}
