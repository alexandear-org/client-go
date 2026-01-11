package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleProjectsService_GetProjectLanguages() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/2743054/languages", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"Go":75.5,"Python":24.5}`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))
	languages, _, _ := git.Projects.GetProjectLanguages("2743054")
	fmt.Printf("Found %d language(s)\n", len(*languages))

	// Output: Found 2 language(s)
}
