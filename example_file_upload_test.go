package gitlab_test

import (
	"fmt"
	"net/http"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// Example_fileUpload demonstrates uploading a file to a GitLab repository.
func Example_fileUpload() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mock successful file creation
		fmt.Fprint(w, `{"file_path":"README.md","branch":"main"}`)
	})

	server := newMockServer(handler)
	defer server.Close()

	client, _ := newMockClient(server.URL)

	// Create a new file in the repository
	opts := &gitlab.CreateFileOptions{
		Branch:        gitlab.Ptr("main"),
		Content:       gitlab.Ptr("# My Project\n\nDocumentation for this project."),
		CommitMessage: gitlab.Ptr("Add README"),
	}

	file, _, _ := client.RepositoryFiles.CreateFile(
		"my-group/my-project",
		"README.md",
		opts,
	)

	fmt.Printf("Created %s on branch %s\n", file.FilePath, file.Branch)

	// Output:
	// Created README.md on branch main
}
