package gitlab_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func ExampleClusterAgentsService() {
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	mux.HandleFunc("/api/v4/projects/33/cluster_agents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			fmt.Fprint(w, `{"id":1,"name":"agent-2"}`)
			return
		}
		fmt.Fprint(w, `[{"id":1,"name":"agent-2"}]`)
	})

	git, _ := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL))
	agent, _, _ := git.ClusterAgents.RegisterAgent(33, &gitlab.RegisterAgentOptions{Name: gitlab.Ptr("agent-2")})
	fmt.Printf("Registered: %s\n", agent.Name)

	agents, _, _ := git.ClusterAgents.ListAgents(33, nil)
	fmt.Printf("Found %d agent(s)\n", len(agents))

	// Output:
	// Registered: agent-2
	// Found 1 agent(s)
}

