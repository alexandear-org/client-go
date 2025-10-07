package gitlab

import (
	"fmt"
	"net/http"
	"time"
)

type (
	BulkImportsServiceInterface interface {
		StartMigration(startMigrationOptions *BulkImportStartMigrationOptions, options ...RequestOptionFunc) (*BulkImportStartMigrationResponse, *Response, error)
		ListAllMigrations(opts *BulkImportListOptions, options ...RequestOptionFunc) ([]*BulkImportRecord, *Response, error)
		ListAllMigrationEntities(opts *BulkImportListOptions, options ...RequestOptionFunc) ([]*BulkImportEntity, *Response, error)
		GetMigrationDetails(importID int, options ...RequestOptionFunc) (*BulkImportDetail, *Response, error)
		ListMigrationEntities(importID int, opts *BulkImportListOptions, options ...RequestOptionFunc) ([]*BulkImportEntity, *Response, error)
		GetMigrationEntityDetails(importID, entityID int, options ...RequestOptionFunc) (*BulkImportEntity, *Response, error)
		GetMigrationEntityFailures(importID int, entityID int, options ...RequestOptionFunc) (*BulkImportEntityFailure, *Response, error)
		CancelMigration(importID int, options ...RequestOptionFunc) (*BulkImportRecord, *Response, error)
	}

	// BulkImportsService handles communication with GitLab's direct transfer API.
	//
	// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/
	BulkImportsService struct {
		client *Client
	}
)

var _ BulkImportsServiceInterface = (*BulkImportsService)(nil)

// BulkImportStartMigrationConfiguration represents the available configuration options to start a migration.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#start-a-new-group-or-project-migration
type BulkImportStartMigrationConfiguration struct {
	URL         *string `json:"url,omitempty"`
	AccessToken *string `json:"access_token,omitempty"`
}

// BulkImportStartMigrationEntity represents the available entity options to start a migration.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#start-a-new-group-or-project-migration
type BulkImportStartMigrationEntity struct {
	SourceType           *string `json:"source_type,omitempty"`
	SourceFullPath       *string `json:"source_full_path,omitempty"`
	DestinationSlug      *string `json:"destination_slug,omitempty"`
	DestinationNamespace *string `json:"destination_namespace,omitempty"`
	MigrateProjects      *bool   `json:"migrate_projects,omitempty"`
	MigrateMemberships   *bool   `json:"migrate_memberships,omitempty"`
}

// BulkImportStartMigrationOptions represents the available start migration options.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#start-a-new-group-or-project-migration
type BulkImportStartMigrationOptions struct {
	Configuration *BulkImportStartMigrationConfiguration `json:"configuration,omitempty"`
	Entities      []BulkImportStartMigrationEntity       `json:"entities,omitempty"`
}

// BulkImportStartMigrationResponse represents the start migration response.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#start-a-new-group-or-project-migration
type BulkImportStartMigrationResponse struct {
	ID          int       `json:"id"`
	Status      string    `json:"status"`
	SourceType  string    `json:"source_type"`
	SourceURL   string    `json:"source_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	HasFailures bool      `json:"has_failures"`
}

// StartMigration starts a migration.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#start-a-new-group-or-project-migration
func (b *BulkImportsService) StartMigration(startMigrationOptions *BulkImportStartMigrationOptions, options ...RequestOptionFunc) (*BulkImportStartMigrationResponse, *Response, error) {
	request, err := b.client.NewRequest(http.MethodPost, "bulk_imports", startMigrationOptions, options)
	if err != nil {
		return nil, nil, err
	}

	startMigrationResponse := new(BulkImportStartMigrationResponse)
	response, err := b.client.Do(request, startMigrationResponse)
	if err != nil {
		return nil, response, err
	}

	return startMigrationResponse, response, nil
}

// BulkImportStatus represents the allowed statuses for a bulk import operation.
type BulkImportStatus string

const (
	BulkImportStatusCreated  BulkImportStatus = "created"
	BulkImportStatusStarted  BulkImportStatus = "started"
	BulkImportStatusFinished BulkImportStatus = "finished"
	BulkImportStatusFailed   BulkImportStatus = "failed"
)

// Validate checks if the BulkImportStatus is valid.
func (s BulkImportStatus) Validate() error {
	switch s {
	case BulkImportStatusCreated,
		BulkImportStatusStarted,
		BulkImportStatusFinished,
		BulkImportStatusFailed:
		return nil
	default:
		return fmt.Errorf("invalid import status: %q (allowed: created, started, finished, failed)", s)
	}
}

// SortOrder represents sorting order for list queries.
type SortOrder string

const (
	SortAscending  SortOrder = "asc"
	SortDescending SortOrder = "desc"
)

// Validate checks if the SortOrder is valid.
func (s SortOrder) Validate() error {
	switch s {
	case SortAscending, SortDescending:
		return nil
	default:
		return fmt.Errorf("invalid sort order: %q (allowed: asc, desc)", s)
	}
}

// BulkImportListOptions defines the query parameters for listing bulk imports or their entities.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations-entities
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-group-or-project-migration-entities
type BulkImportListOptions struct {
	PerPage *int              `url:"per_page,omitempty"`
	Page    *int              `url:"page,omitempty"`
	Sort    *SortOrder        `url:"sort,omitempty"`
	Status  *BulkImportStatus `url:"status,omitempty"`
}

// BulkImportRecord represents a single migration record.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#cancel-a-migration
type BulkImportRecord struct {
	ID          int       `json:"id"`
	Status      string    `json:"status"`
	SourceType  string    `json:"source_type"`
	SourceURL   string    `json:"source_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	HasFailures bool      `json:"has_failures"`
}

// BulkImportEntityFailure represents a single failure record for an import entity.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations-entities
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-group-or-project-migration-entities
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-group-or-project-migration-entity-details
type BulkImportEntityFailure struct {
	Relation           string    `json:"relation"`
	Step               string    `json:"step"`
	ExceptionMessage   string    `json:"exception_message"`
	ExceptionClass     string    `json:"exception_class"`
	CorrelationIDValue string    `json:"correlation_id_value"`
	CreatedAt          time.Time `json:"created_at"`
	PipelineClass      string    `json:"pipeline_class"`
	PipelineStep       string    `json:"pipeline_step"`
}

// BulkImportEntityStats represents statistics for migrated resources.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations-entities
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-group-or-project-migration-entities
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-group-or-project-migration-entity-details
type BulkImportEntityStats struct {
	Labels     map[string]int `json:"labels,omitempty"`
	Milestones map[string]int `json:"milestones,omitempty"`
}

// BulkImportEntity represents a single group or project migration entity.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations-entities
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-group-or-project-migration-entities
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-group-or-project-migration-entity-details
type BulkImportEntity struct {
	ID                   int                       `json:"id"`
	BulkImportID         int                       `json:"bulk_import_id"`
	Status               string                    `json:"status"`
	EntityType           string                    `json:"entity_type"`
	SourceFullPath       string                    `json:"source_full_path"`
	DestinationFullPath  string                    `json:"destination_full_path"`
	DestinationName      string                    `json:"destination_name"`
	DestinationSlug      string                    `json:"destination_slug"`
	DestinationNamespace string                    `json:"destination_namespace"`
	ParentID             *int                      `json:"parent_id"`
	NamespaceID          *int                      `json:"namespace_id"`
	ProjectID            *int                      `json:"project_id"`
	CreatedAt            time.Time                 `json:"created_at"`
	UpdatedAt            time.Time                 `json:"updated_at"`
	Failures             []BulkImportEntityFailure `json:"failures,omitempty"`
	MigrateProjects      bool                      `json:"migrate_projects"`
	MigrateMemberships   bool                      `json:"migrate_memberships"`
	HasFailures          bool                      `json:"has_failures"`
	Stats                BulkImportEntityStats     `json:"stats"`
}

// BulkImportDetail represents the details of a specific bulk import job.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-group-or-project-migration-details
type BulkImportDetail struct {
	ID         int64     `json:"id"`
	Status     string    `json:"status"`
	SourceType string    `json:"source_type"`
	SourceURL  string    `json:"source_url"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// BulkImportEntityFailureDetail represents detailed failure information for a specific import entity.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-list-of-failed-import-records-for-group-or-project-migration-entity
type BulkImportEntityFailureDetail struct {
	Relation           string `json:"relation"`
	ExceptionMessage   string `json:"exception_message"`
	ExceptionClass     string `json:"exception_class"`
	CorrelationIDValue string `json:"correlation_id_value"`
	SourceURL          string `json:"source_url"`
	SourceTitle        string `json:"source_title"`
}

// ListAllMigrations retrieves all bulk import records.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations
func (s *BulkImportsService) ListAllMigrations(opts *BulkImportListOptions, options ...RequestOptionFunc) ([]*BulkImportRecord, *Response, error) {
	if opts != nil {
		if opts.Status != nil {
			if err := opts.Status.Validate(); err != nil {
				return nil, nil, err
			}
		}
		if opts.Sort != nil {
			if err := opts.Sort.Validate(); err != nil {
				return nil, nil, err
			}
		}
	}

	req, err := s.client.NewRequest(http.MethodGet, "bulk_imports", opts, options)
	if err != nil {
		return nil, nil, err
	}

	var imports []*BulkImportRecord
	resp, err := s.client.Do(req, &imports)
	if err != nil {
		return nil, resp, err
	}

	return imports, resp, nil
}

// ListAllMigrationEntities retrieves all import entities across all bulk imports.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-all-group-or-project-migrations-entities
func (s *BulkImportsService) ListAllMigrationEntities(opts *BulkImportListOptions, options ...RequestOptionFunc) ([]*BulkImportEntity, *Response, error) {
	if opts != nil {
		if opts.Status != nil {
			if err := opts.Status.Validate(); err != nil {
				return nil, nil, err
			}
		}
		if opts.Sort != nil {
			if err := opts.Sort.Validate(); err != nil {
				return nil, nil, err
			}
		}
	}

	req, err := s.client.NewRequest(http.MethodGet, "bulk_imports/entities", opts, options)
	if err != nil {
		return nil, nil, err
	}

	var entities []*BulkImportEntity
	resp, err := s.client.Do(req, &entities)
	if err != nil {
		return nil, resp, err
	}

	return entities, resp, nil
}

// GetMigrationDetails retrieves details of a specific bulk import by its ID.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-group-or-project-migration-details
func (s *BulkImportsService) GetMigrationDetails(importID int, options ...RequestOptionFunc) (*BulkImportDetail, *Response, error) {
	u := fmt.Sprintf("bulk_imports/%d", importID)
	req, err := s.client.NewRequest(http.MethodGet, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var detail *BulkImportDetail
	resp, err := s.client.Do(req, &detail)
	if err != nil {
		return nil, resp, err
	}

	return detail, resp, nil
}

// ListMigrationEntities retrieves all import entities for a specific bulk import by its ID.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#list-group-or-project-migration-entities
func (s *BulkImportsService) ListMigrationEntities(importID int, opts *BulkImportListOptions, options ...RequestOptionFunc) ([]*BulkImportEntity, *Response, error) {
	if opts != nil {
		if opts.Status != nil {
			if err := opts.Status.Validate(); err != nil {
				return nil, nil, err
			}
		}
		if opts.Sort != nil {
			if err := opts.Sort.Validate(); err != nil {
				return nil, nil, err
			}
		}
	}

	u := fmt.Sprintf("bulk_imports/%d/entities", importID)
	req, err := s.client.NewRequest(http.MethodGet, u, opts, options)
	if err != nil {
		return nil, nil, err
	}

	var entities []*BulkImportEntity
	resp, err := s.client.Do(req, &entities)
	if err != nil {
		return nil, resp, err
	}

	return entities, resp, nil
}

// GetMigrationEntityDetails retrieves details of a specific import entity by its ID within a bulk import.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-group-or-project-migration-entity-details
func (s *BulkImportsService) GetMigrationEntityDetails(importID, entityID int, options ...RequestOptionFunc) (*BulkImportEntity, *Response, error) {
	u := fmt.Sprintf("bulk_imports/%d/entities/%d", importID, entityID)
	req, err := s.client.NewRequest(http.MethodGet, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var entity *BulkImportEntity
	resp, err := s.client.Do(req, &entity)
	if err != nil {
		return nil, resp, err
	}

	return entity, resp, nil
}

// GetMigrationEntityFailures retrieves failure details for a specific import entity by its ID within a bulk import.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#get-list-of-failed-import-records-for-group-or-project-migration-entity
func (s *BulkImportsService) GetMigrationEntityFailures(importID int, entityID int, options ...RequestOptionFunc) (*BulkImportEntityFailure, *Response, error) {
	u := fmt.Sprintf("bulk_imports/%d/entities/%d/failures", importID, entityID)
	req, err := s.client.NewRequest(http.MethodGet, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var failures *BulkImportEntityFailure
	resp, err := s.client.Do(req, &failures)
	if err != nil {
		return nil, resp, err
	}

	return failures, resp, nil
}

// CancelMigration cancels an bulk import by its ID.
//
// GitLab API docs: https://docs.gitlab.com/api/bulk_imports/#cancel-a-migration
func (s *BulkImportsService) CancelMigration(importID int, options ...RequestOptionFunc) (*BulkImportRecord, *Response, error) {
	u := fmt.Sprintf("bulk_imports/%d/cancel", importID)
	req, err := s.client.NewRequest(http.MethodPost, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var result *BulkImportRecord
	resp, err := s.client.Do(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}
