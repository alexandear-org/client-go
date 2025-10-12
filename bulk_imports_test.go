package gitlab

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBulkImportsService_StartMigration(t *testing.T) {
	t.Parallel()
	startMigrationOptions := &BulkImportStartMigrationOptions{
		Configuration: &BulkImportStartMigrationConfiguration{
			URL:         Ptr("https://source-gitlab-instance.example.com"),
			AccessToken: Ptr("source-gitlab-instance-access-token"),
		},
		Entities: []BulkImportStartMigrationEntity{
			{
				SourceType:           Ptr("group_entity"),
				SourceFullPath:       Ptr("gitlab-org/gitlab"),
				DestinationSlug:      Ptr("destination_slug"),
				DestinationNamespace: Ptr("destination/namespace/path"),
				MigrateProjects:      Ptr(true),
				MigrateMemberships:   Ptr(true),
			},
		},
	}
	wantStartMigrationResponse := &BulkImportStartMigrationResponse{
		ID:          1337,
		Status:      "created",
		SourceType:  "group_entity",
		SourceURL:   "https://source-gitlab-instance.example.com",
		CreatedAt:   time.Date(2021, time.June, 18, 9, 45, 55, 358000000, time.UTC),
		UpdatedAt:   time.Date(2021, time.June, 18, 9, 46, 27, 3000000, time.UTC),
		HasFailures: false,
	}
	mux, client := setup(t)
	mux.HandleFunc("/api/v4/bulk_imports", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		gotBody, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		wantBody, err := os.ReadFile("testdata/post_bulk_imports_request.json")
		require.NoError(t, err)
		assert.JSONEq(t, string(wantBody), string(gotBody))
		mustWriteHTTPResponse(t, w, "testdata/post_bulk_imports_response.json")
	})

	gotStartMigrationResponse, _, err := client.BulkImports.StartMigration(startMigrationOptions, nil)

	require.NoError(t, err)
	assert.Equal(t, wantStartMigrationResponse, gotStartMigrationResponse)
}

func TestBulkImportStatusValidate(t *testing.T) {
	tests := []struct {
		name    string
		status  BulkImportStatus
		wantErr bool
	}{
		{"Valid - created", BulkImportStatusCreated, false},
		{"Valid - started", BulkImportStatusStarted, false},
		{"Valid - finished", BulkImportStatusFinished, false},
		{"Valid - failed", BulkImportStatusFailed, false},
		{"Invalid - random", BulkImportStatus("invalid_status"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.status.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSortOrderValidate(t *testing.T) {
	tests := []struct {
		name    string
		order   SortOrder
		wantErr bool
	}{
		{"Valid - asc", SortAscending, false},
		{"Valid - desc", SortDescending, false},
		{"Invalid - up", SortOrder("up"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestListAllMigrations(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/bulk_imports", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		testURL(t, r, "/api/v4/bulk_imports?page=2&per_page=3&sort=asc&status=created")

		fmt.Fprint(w, `[{
			"id": 101,
			"status": "finished",
			"source_type": "group",
			"source_url": "https://gitlab.example.com",
			"created_at": "2021-01-01T00:00:00Z",
			"updated_at": "2021-01-02T00:00:00Z",
			"has_failures": false
		}]`)
	})

	status := BulkImportStatusCreated
	sort := SortAscending
	opts := &BulkImportListOptions{
		Page:    Ptr(2),
		PerPage: Ptr(3),
		Status:  &status,
		Sort:    &sort,
	}

	imports, resp, err := client.BulkImports.ListAllMigrations(opts)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Len(t, imports, 1)

	want := []*BulkImportRecord{
		{
			ID:          101,
			Status:      "finished",
			SourceType:  "group",
			SourceURL:   "https://gitlab.example.com",
			CreatedAt:   *mustParseTime("2021-01-01T00:00:00Z"),
			UpdatedAt:   *mustParseTime("2021-01-02T00:00:00Z"),
			HasFailures: false,
		},
	}
	assert.Equal(t, want, imports)
}

func TestListAllMigrationEntities(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/bulk_imports/entities", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[{
			"id": 201,
			"bulk_import_id": 101,
			"status": "finished",
			"entity_type": "project",
			"source_full_path": "group/project",
			"destination_full_path": "dest/group/project",
			"destination_name": "project",
			"destination_slug": "project",
			"destination_namespace": "dest/group",
			"created_at": "2021-01-01T00:00:00Z",
			"updated_at": "2021-01-02T00:00:00Z",
			"migrate_projects": true,
			"migrate_memberships": false,
			"has_failures": false,
			"stats": { "labels": {"done": 5}, "milestones": {"total": 3} }
		}]`)
	})

	entities, resp, err := client.BulkImports.ListAllMigrationEntities(nil)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Len(t, entities, 1)
	assert.Equal(t, int64(201), entities[0].ID)
	assert.False(t, entities[0].HasFailures)
	assert.Equal(t, map[string]int{"done": 5}, entities[0].Stats.Labels)
}

func TestGetMigrationDetails(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/bulk_imports/101", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"id": 101,
			"status": "finished",
			"source_type": "group",
			"source_url": "https://gitlab.example.com",
			"created_at": "2021-01-01T00:00:00Z",
			"updated_at": "2021-01-02T00:00:00Z"
		}`)
	})

	detail, resp, err := client.BulkImports.GetMigrationDetails(101)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(101), detail.ID)
	assert.Equal(t, "finished", detail.Status)
}

func TestListMigrationEntities(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/bulk_imports/101/entities", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `[{"id":301,"status":"finished","entity_type":"group"}]`)
	})

	entities, resp, err := client.BulkImports.ListMigrationEntities(101, nil)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(301), entities[0].ID)
}

func TestGetMigrationEntityDetails(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/bulk_imports/101/entities/501", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"id":501,"bulk_import_id":101,"status":"finished","entity_type":"project"}`)
	})

	entity, resp, err := client.BulkImports.GetMigrationEntityDetails(101, 501)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(501), entity.ID)
	assert.Equal(t, "project", entity.EntityType)
}

func TestGetMigrationEntityFailures(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/bulk_imports/101/entities/501/failures", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{"relation":"users","exception_message":"timeout","exception_class":"TimeoutError"}`)
	})

	failures, resp, err := client.BulkImports.GetMigrationEntityFailures(101, 501)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, "users", failures.Relation)
	assert.Equal(t, "timeout", failures.ExceptionMessage)
}

func TestCancelMigration(t *testing.T) {
	t.Parallel()
	mux, client := setup(t)

	mux.HandleFunc("/api/v4/bulk_imports/101/cancel", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{"id":101,"status":"canceled"}`)
	})

	record, resp, err := client.BulkImports.CancelMigration(101)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, int64(101), record.ID)
	assert.Equal(t, "canceled", record.Status)
}
