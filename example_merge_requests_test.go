package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleMergeRequestsService() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/12345/merge_requests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			fmt.Fprint(w, `{"id":1,"iid":1,"title":"Add new feature"}`)
			return
		}
		fmt.Fprint(w, `[{"id":1,"iid":1,"title":"Add new feature"}]`)
	})

	mux.HandleFunc("/api/v4/projects/12345/merge_requests/1/approve", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":1,"iid":1}`)
	})

	mux.HandleFunc("/api/v4/projects/12345/merge_requests/1/notes", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":1,"body":"This is a comment on the merge request."}`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	mr, _, _ := git.MergeRequests.CreateMergeRequest(12345, &gitlab.CreateMergeRequestOptions{
		Title:        gitlab.Ptr("Add new feature"),
		SourceBranch: gitlab.Ptr("feature-branch"),
		TargetBranch: gitlab.Ptr("main"),
	})
	fmt.Printf("Created MR #%d\n", mr.IID)

	mrs, _, _ := git.MergeRequests.ListProjectMergeRequests(12345, &gitlab.ListProjectMergeRequestsOptions{})
	fmt.Printf("Found %d MR(s)\n", len(mrs))

	git.MergeRequestApprovals.ApproveMergeRequest(12345, mr.IID, &gitlab.ApproveMergeRequestOptions{})
	fmt.Printf("Approved MR #%d\n", mr.IID)

	comment, _, _ := git.Notes.CreateMergeRequestNote(12345, mr.IID, &gitlab.CreateMergeRequestNoteOptions{
		Body: gitlab.Ptr("This is a comment on the merge request."),
	})
	fmt.Printf("Comment: %s\n", comment.Body)

	// Output:
	// Created MR #1
	// Found 1 MR(s)
	// Approved MR #1
	// Comment: This is a comment on the merge request.
}

