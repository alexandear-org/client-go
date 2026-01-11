package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExamplePersonalAccessTokensService_RevokePersonalAccessToken() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/personal_access_tokens/99999999", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))
	resp, _ := git.PersonalAccessTokens.RevokePersonalAccessToken(99999999)
	fmt.Printf("Status: %s\n", resp.Status)

	// Output: Status: 204 No Content
}

func ExamplePersonalAccessTokensService_ListPersonalAccessTokens() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/personal_access_tokens", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"id":1,"name":"token1"},{"id":2,"name":"token2"}]`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	tokens, _, _ := git.PersonalAccessTokens.ListPersonalAccessTokens(&gitlab.ListPersonalAccessTokensOptions{
		UserID: gitlab.Ptr(int64(12345)),
	})
	fmt.Printf("Found %d token(s)\n", len(tokens))

	// Output: Found 2 token(s)
}

func ExamplePersonalAccessTokensService_RotatePersonalAccessToken() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/personal_access_tokens/12345/rotate", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":12345,"token":"new-rotated-token"}`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	expiry := gitlab.ISOTime(time.Date(2023, time.August, 15, 0, 0, 0, 0, time.UTC))
	token, _, _ := git.PersonalAccessTokens.RotatePersonalAccessToken(12345, &gitlab.RotatePersonalAccessTokenOptions{ExpiresAt: &expiry})
	fmt.Printf("New token: %s\n", token.Token)

	// Output: New token: new-rotated-token
}
