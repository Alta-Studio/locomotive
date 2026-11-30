package railway

import (
	"fmt"
	"net/http"
	"strings"
)

type authedTransport struct {
	token   Token
	wrapped http.RoundTripper
}

func (t *authedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	name, value := tokenHeader(t.token)
	req.Header.Set(name, value)
	req.Header.Set("Content-Type", "application/json")

	return t.wrapped.RoundTrip(req)
}

// tokenHeader supports an environment-scoped project token without granting workspace access.
func tokenHeader(token Token) (string, string) {
	if value, ok := strings.CutPrefix(string(token), "project:"); ok {
		return "Project-Access-Token", value
	}
	return "Authorization", fmt.Sprintf("Bearer %s", token)
}
