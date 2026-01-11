package gitlab_test

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleImportService_bitbucketCloud() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":1,"name":"some-repo","path":"some-repo","path_with_namespace":"some-group/some-repo"}`)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	git, err := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))
	if err != nil {
		log.Fatal(err)
	}

	cloudOpt := &gitlab.ImportRepositoryFromBitbucketCloudOptions{
		BitbucketUsername:    gitlab.Ptr("username"),
		BitbucketAppPassword: gitlab.Ptr("password"),
		RepoPath:             gitlab.Ptr("some/repo"),
		TargetNamespace:      gitlab.Ptr("some-group"),
		NewName:              gitlab.Ptr("some-repo"),
	}
	cloudResp, _, err := git.Import.ImportRepositoryFromBitbucketCloud(cloudOpt)
	if err != nil {
		log.Fatal(err)
	}

	if cloudResp != nil {
		fmt.Printf("Imported project: %s (ID: %d)\n", cloudResp.Name, cloudResp.ID)
	}

	// Output: Imported project: some-repo (ID: 1)
}

func ExampleImportService_bitbucketServer() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":1,"name":"some-other-repo","path":"some-other-repo","path_with_namespace":"some-group/some-other-repo"}`)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	git, err := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))
	if err != nil {
		log.Fatal(err)
	}

	serverOpt := &gitlab.ImportRepositoryFromBitbucketServerOptions{
		BitbucketServerURL:      gitlab.Ptr("https://bitbucket.example.com"),
		BitbucketServerUsername: gitlab.Ptr("username"),
		PersonalAccessToken:     gitlab.Ptr("access-token"),
		BitbucketServerProject:  gitlab.Ptr("some-project"),
		BitbucketServerRepo:     gitlab.Ptr("some-repo"),
		NewName:                 gitlab.Ptr("some-other-repo"),
		NewNamespace:            gitlab.Ptr("some-group"),
		TimeoutStrategy:         gitlab.Ptr("pessimistic"),
	}
	serverResp, _, err := git.Import.ImportRepositoryFromBitbucketServer(serverOpt)
	if err != nil {
		log.Fatal(err)
	}

	if serverResp != nil {
		fmt.Printf("Imported project: %s (ID: %d)\n", serverResp.Name, serverResp.ID)
	}

	// Output: Imported project: some-other-repo (ID: 1)
}
