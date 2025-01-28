package gitlab

import (
	"net/http"
	"time"
)

// BulkImportsService handles communication with GitLab's direct transfer API.
//
// GitLab API docs: https://docs.gitlab.com/ee/api/bulk_imports.html
type BulkImportsService struct {
	client *Client
}

// StartMigrationConfiguration represents the available configuration options to start a migration.
//
// GitLab API docs:https://docs.gitlab.com/ee/api/bulk_imports.html#start-a-new-group-or-project-migration
type StartMigrationConfiguration struct {
	URL         *string `json:"url,omitempty"`
	AccessToken *string `json:"access_token,omitempty"`
}

// StartMigrationEntity represents the available entity options to start a migration.
//
// GitLab API docs:https://docs.gitlab.com/ee/api/bulk_imports.html#start-a-new-group-or-project-migration
type StartMigrationEntity struct {
	SourceType           *string `json:"source_type,omitempty"`
	SourceFullPath       *string `json:"source_full_path,omitempty"`
	DestinationSlug      *string `json:"destination_slug,omitempty"`
	DestinationNamespace *string `json:"destination_namespace,omitempty"`
	MigrateProjects      *bool   `json:"migrate_projects,omitempty"`
	MigrateMemberships   *bool   `json:"migrate_memberships,omitempty"`
}

// StartMigrationOptions represents the available start migration options.
//
// GitLab API docs: https://docs.gitlab.com/ee/api/bulk_imports.html#start-a-new-group-or-project-migration
type StartMigrationOptions struct {
	Configuration *StartMigrationConfiguration `json:"configuration,omitempty"`
	Entities      *[]*StartMigrationEntity     `json:"entities,omitempty"`
}

// StartMigrationResponse represents the start migration response.
//
// GitLab API docs: https://docs.gitlab.com/ee/api/bulk_imports.html#start-a-new-group-or-project-migration
type StartMigrationResponse struct {
	ID          *int       `json:"id"`
	Status      *string    `json:"status"`
	SourceType  *string    `json:"source_type"`
	SourceURL   *string    `json:"source_url"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
	HasFailures *bool      `json:"has_failures"`
}

// StartMigration starts a migration.
//
// GitLab API docs: https://docs.gitlab.com/ee/api/bulk_imports.html#start-a-new-group-or-project-migration
func (b *BulkImportsService) StartMigration(startMigrationOptions *StartMigrationOptions, options ...RequestOptionFunc) (*StartMigrationResponse, *Response, error) {
	request, err := b.client.NewRequest(http.MethodPost, "bulk_imports", startMigrationOptions, options)
	if err != nil {
		return nil, nil, err
	}

	startMigrationResponse := new(StartMigrationResponse)
	response, err := b.client.Do(request, startMigrationResponse)
	if err != nil {
		return nil, response, err
	}

	return startMigrationResponse, response, nil
}
