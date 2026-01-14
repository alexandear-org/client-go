package gitlab_test

import (
	"fmt"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// Example_webhook demonstrates parsing GitLab webhook events.
// For a complete HTTP server implementation, see the package documentation.
func Example_webhook() {
	// Example webhook payload (in practice, this comes from GitLab)
	payload := []byte(`{
		"object_kind": "merge_request",
		"event_type": "merge_request",
		"user": {"name": "John Doe"},
		"object_attributes": {
			"id": 1,
			"title": "Add new feature",
			"state": "opened"
		}
	}`)

	// Parse the webhook event
	eventType := gitlab.EventTypeMergeRequest
	event, err := gitlab.ParseWebhook(eventType, payload)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Type assert to get the specific event
	if mrEvent, ok := event.(*gitlab.MergeEvent); ok {
		fmt.Printf("Event: %s\n", mrEvent.ObjectKind)
		fmt.Printf("MR Title: %s\n", mrEvent.ObjectAttributes.Title)
		fmt.Printf("State: %s\n", mrEvent.ObjectAttributes.State)
	}

	// Output:
	// Event: merge_request
	// MR Title: Add new feature
	// State: opened
}
