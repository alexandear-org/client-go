//go:build go1.23

package gitlab_test

import (
	"fmt"
	"net/http"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// Example_pagination demonstrates standard offset-based pagination.
// This automatically handles pagination using page numbers.
func Example_pagination() {
	callCount := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			// First page - indicate there's a next page
			w.Header().Set("X-Next-Page", "2")
			fmt.Fprint(w, `[{"id":1,"name":"project1"}]`)
		} else {
			// Second page - no more pages
			fmt.Fprint(w, `[{"id":2,"name":"project2"}]`)
		}
	})

	server := newMockServer(handler)
	defer server.Close()

	client, _ := newMockClient(server.URL)

	// Configure pagination options
	opts := &gitlab.ListProjectsOptions{
		ListOptions: gitlab.ListOptions{
			PerPage: 10,
			Page:    1,
		},
		Owned: gitlab.Ptr(true),
	}

	// Scan2 automatically handles pagination
	count := 0
	for range gitlab.Must(gitlab.Scan2(func(p gitlab.PaginationOptionFunc) ([]*gitlab.Project, *gitlab.Response, error) {
		return client.Projects.ListProjects(opts, p)
	})) {
		count++
	}

	fmt.Printf("Iterated over %d projects\n", count)

	// Output: Iterated over 2 projects
}

// Example_keysetPagination demonstrates keyset-based pagination.
// Keyset pagination is more efficient for large datasets and prevents
// duplicates when data changes during pagination.
func Example_keysetPagination() {
	callCount := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			// First page - provide link to next page
			w.Header().Set("Link", `<next>; rel="next"`)
			fmt.Fprint(w, `[{"id":1,"name":"project1"}]`)
		} else {
			// Last page - no link header
			fmt.Fprint(w, `[{"id":2,"name":"project2"}]`)
		}
	})

	server := newMockServer(handler)
	defer server.Close()

	client, _ := newMockClient(server.URL)

	// Configure keyset pagination
	opts := &gitlab.ListProjectsOptions{
		ListOptions: gitlab.ListOptions{
			OrderBy:    "id",
			Pagination: "keyset",
			PerPage:    5,
			Sort:       "asc",
		},
		Owned: gitlab.Ptr(true),
	}

	// Scan2 works with both pagination types
	count := 0
	for range gitlab.Must(gitlab.Scan2(func(p gitlab.PaginationOptionFunc) ([]*gitlab.Project, *gitlab.Response, error) {
		return client.Projects.ListProjects(opts, p)
	})) {
		count++
	}

	fmt.Printf("Iterated over %d projects\n", count)

	// Output: Iterated over 2 projects
}
