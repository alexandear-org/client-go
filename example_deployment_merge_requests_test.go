package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleDeploymentMergeRequestsService() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/1/deployments/1/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"id":1,"iid":1,"title":"Test MR"}]`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))
	mrs, _, _ := git.DeploymentMergeRequests.ListDeploymentMergeRequests(1, 1, &gitlab.ListMergeRequestsOptions{})
	fmt.Printf("Found %d merge request(s)\n", len(mrs))

	// Output: Found 1 merge request(s)
}




