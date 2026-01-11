package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleServicesService_datadog() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/1/integrations/datadog", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			fmt.Fprint(w, `{"properties":{"datadog_env":"sandbox","datadog_service":"test"}}`)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	svc, _, _ := git.Services.SetDataDogService(1, &gitlab.SetDataDogServiceOptions{
		APIKey:         gitlab.Ptr("testing"),
		DataDogEnv:     gitlab.Ptr("sandbox"),
		DataDogService: gitlab.Ptr("test"),
	})
	fmt.Printf("Env: %s, Service: %s\n", svc.Properties.DataDogEnv, svc.Properties.DataDogService)

	git.Services.DeleteDataDogService(1)
	fmt.Println("Deleted")

	// Output:
	// Env: sandbox, Service: test
	// Deleted
}
