package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleUsersService_impersonationTokens() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/users/1/impersonation_tokens", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprint(w, `[{"id":1,"token":"existing-token"}]`)
			return
		}
		fmt.Fprint(w, `{"id":2,"token":"new-token"}`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	tokens, _, _ := git.Users.GetAllImpersonationTokens(1, &gitlab.GetAllImpersonationTokensOptions{State: gitlab.Ptr("active")})
	fmt.Printf("Found %d token(s)\n", len(tokens))

	token, _, _ := git.Users.CreateImpersonationToken(1, &gitlab.CreateImpersonationTokenOptions{Scopes: &[]string{"api"}})
	fmt.Printf("Created: %s\n", token.Token)

	// Output:
	// Found 1 token(s)
	// Created: new-token
}
