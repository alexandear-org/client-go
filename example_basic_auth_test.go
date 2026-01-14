package gitlab_test

import (
	"fmt"
	"net/http"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// Example_basicAuth demonstrates authenticating with username and password.
// This uses OAuth2 password credentials flow under the hood.
func Example_basicAuth() {
	// Mock server simulating GitLab's OAuth2 and API endpoints
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch r.URL.Path {
		case "/oauth/token":
			// OAuth2 token exchange
			fmt.Fprint(w, `{"access_token":"mock-token","token_type":"Bearer"}`)
		case "/api/v4/projects":
			// Return sample projects
			fmt.Fprint(w, `[{"id":1,"name":"project1"},{"id":2,"name":"project2"}]`)
		default:
			http.NotFound(w, r)
		}
	})

	server := newMockServer(handler)
	defer server.Close()

	// Create client with username and password
	client, _ := gitlab.NewBasicAuthClient(
		"your-username",
		"your-password",
		gitlab.WithBaseURL(server.URL),
	)

	// Use the authenticated client
	projects, _, _ := client.Projects.ListProjects(nil)
	fmt.Printf("Found %d projects\n", len(projects))

	// Output: Found 2 projects
}
