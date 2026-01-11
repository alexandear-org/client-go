package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleRepositoriesService_Archive() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/mygroup%2Fmyproject/repository/archive.tar.gz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("fake-archive-content"))
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	content, _, _ := git.Repositories.Archive("mygroup/myproject", &gitlab.ArchiveOptions{
		Format: gitlab.Ptr("tar.gz"),
	}, nil)
	fmt.Printf("Archive: %d bytes\n", len(content))

	// Output: Archive: 20 bytes
}
