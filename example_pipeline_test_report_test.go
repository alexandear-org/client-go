package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExamplePipelinesService_GetPipelineTestReport() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/1234/pipelines", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"id":100,"ref":"master"}]`)
	})

	mux.HandleFunc("/api/v4/projects/1234/pipelines/100/test_report", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"total_time":5,"total_count":10,"success_count":8}`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	pipelines, _, _ := git.Pipelines.ListProjectPipelines(1234, &gitlab.ListProjectPipelinesOptions{Ref: gitlab.Ptr("master")})

	for _, pipeline := range pipelines {
		report, _, _ := git.Pipelines.GetPipelineTestReport(1234, int64(pipeline.ID))
		fmt.Printf("Tests: %d total, %d succeeded\n", report.TotalCount, report.SuccessCount)
	}

	// Output: Tests: 10 total, 8 succeeded
}
