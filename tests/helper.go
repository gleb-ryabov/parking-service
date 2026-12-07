package tests

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/gavv/httpexpect/v2"

	"parking/internal/config"
)

// NewHTTPExpect creates an HTTP client for integration tests.
func NewHTTPExpect(t *testing.T) *httpexpect.Expect {
	cfg := config.MustLoadByPath("../../config/test.yaml")

	u := url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("localhost:%d", cfg.HTTP.Port),
	}

	e := httpexpect.WithConfig(httpexpect.Config{
		BaseURL:  u.String(),
		Client:   http.DefaultClient,
		Reporter: httpexpect.NewRequireReporter(t),
	})

	return e
}
