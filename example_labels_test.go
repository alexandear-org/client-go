package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleLabelsService() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/myname%2Fmyproject/labels", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			fmt.Fprint(w, `{"id":1,"name":"My Label","color":"#11FF22"}`)
			return
		}
		fmt.Fprint(w, `[{"id":1,"name":"My Label","color":"#11FF22"}]`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	label, _, _ := git.Labels.CreateLabel("myname/myproject", &gitlab.CreateLabelOptions{
		Name:  gitlab.Ptr("My Label"),
		Color: gitlab.Ptr("#11FF22"),
	})
	fmt.Printf("Created: %s (%s)\n", label.Name, label.Color)

	labels, _, _ := git.Labels.ListLabels("myname/myproject", nil)
	fmt.Printf("Found %d label(s)\n", len(labels))

	// Output:
	// Created: My Label (#11FF22)
	// Found 1 label(s)
}
