package received

import "encoding/json"

// HTTPResponse holds an HTTP response's status code and body.
type HTTPResponse struct {
	StatusCode int
	Body       []byte
}

// ResponseWithRequestID extracts a requestId from a JSON response body.
type ResponseWithRequestID struct {
	RequestID string `json:"requestId"`
}

// GetHTTPRequestID extracts the requestId from a received.HTTPResponse's JSON body.
func GetHTTPRequestID(response *HTTPResponse) string {
	var r ResponseWithRequestID
	if err := json.Unmarshal(response.Body, &r); err != nil {
		return ""
	}
	return r.RequestID
}

type ErrorResponse struct {
	ErrorMessage string `json:"errorMessage"`
	RequestID    string `json:"requestId"`
}
