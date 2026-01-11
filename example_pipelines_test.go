package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExamplePipelinesService() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/2743054/pipelines", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"id":1,"status":"running","ref":"master"}]`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	pipelines, _, _ := git.Pipelines.ListProjectPipelines(2743054, &gitlab.ListProjectPipelinesOptions{
		Scope:  gitlab.Ptr("branches"),
		Status: gitlab.Ptr(gitlab.Running),
		Ref:    gitlab.Ptr("master"),
	})
	fmt.Printf("Found %d pipeline(s)\n", len(pipelines))

	// Output: Found 1 pipeline(s)
}
