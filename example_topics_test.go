package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleTopicsService() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/topics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":1,"name":"My Topic 2","description":"Some description"}`)
	})

	mux.HandleFunc("/api/v4/topics/1", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":1,"name":"My Topic 2","avatar_url":"http://example.com/avatar.png"}`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))

	topic, _, _ := git.Topics.CreateTopic(&gitlab.CreateTopicOptions{
		Name:        gitlab.Ptr("My Topic 2"),
		Description: gitlab.Ptr("Some description"),
	})
	fmt.Printf("Created: %s\n", topic.Name)

	topic, _, _ = git.Topics.UpdateTopic(topic.ID, &gitlab.UpdateTopicOptions{})
	fmt.Printf("Topic ID: %d\n", topic.ID)

	// Output:
	// Created: My Topic 2
	// Topic ID: 1
}
