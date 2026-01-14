package gitlab_test

import (
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// newMockServer creates a test HTTP server with the given handler
func newMockServer(handler http.Handler) *httptest.Server {
	return httptest.NewServer(handler)
}

// newMockClient creates a GitLab client configured to use the mock server
func newMockClient(serverURL string) (*gitlab.Client, error) {
	return gitlab.NewClient("token", gitlab.WithBaseURL(serverURL))
}
