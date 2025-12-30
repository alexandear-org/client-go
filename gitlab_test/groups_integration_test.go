//go:build integration

package gitlab_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

// Integration tests for the Groups API merge settings.
// These tests require a GitLab instance running on localhost:8095.
// They also require a valid admin token in GITLAB_TOKEN environment variable.

func Test_GroupsCreateGroupWithMergeSettings_Integration(t *testing.T) {
	client := SetupIntegrationClient(t)

	// Create a group with merge settings
	group := CreateTestGroupWithOptions(t, client, &gitlab.CreateGroupOptions{
		Name:       gitlab.Ptr("testgroup-merge"),
		Path:       gitlab.Ptr("testgroup-merge"),
		Visibility: gitlab.Ptr(gitlab.PublicVisibility),
		OnlyAllowMergeIfAllDiscussionsAreResolved: gitlab.Ptr(true),
		OnlyAllowMergeIfPipelineSucceeds:          gitlab.Ptr(true),
		AllowMergeOnSkippedPipeline:               gitlab.Ptr(false),
	})

	assert.NotNil(t, group)
	assert.True(t, group.OnlyAllowMergeIfAllDiscussionsAreResolved)
	assert.True(t, group.OnlyAllowMergeIfPipelineSucceeds)
	assert.False(t, group.AllowMergeOnSkippedPipeline)
}

func Test_GroupsGetGroupWithMergeSettings_Integration(t *testing.T) {
	client := SetupIntegrationClient(t)

	// Create a group with merge settings
	createdGroup := CreateTestGroupWithOptions(t, client, &gitlab.CreateGroupOptions{
		Name:       gitlab.Ptr("testgroup-get-merge"),
		Path:       gitlab.Ptr("testgroup-get-merge"),
		Visibility: gitlab.Ptr(gitlab.PublicVisibility),
		OnlyAllowMergeIfAllDiscussionsAreResolved: gitlab.Ptr(true),
		OnlyAllowMergeIfPipelineSucceeds:          gitlab.Ptr(false),
		AllowMergeOnSkippedPipeline:               gitlab.Ptr(true),
	})

	// Retrieve the group
	group, _, err := client.Groups.GetGroup(createdGroup.ID, &gitlab.GetGroupOptions{})
	require.NoError(t, err, "Failed to get group")

	assert.NotNil(t, group)
	assert.Equal(t, createdGroup.ID, group.ID)
	assert.True(t, group.OnlyAllowMergeIfAllDiscussionsAreResolved)
	assert.False(t, group.OnlyAllowMergeIfPipelineSucceeds)
	assert.True(t, group.AllowMergeOnSkippedPipeline)
}

func Test_GroupsUpdateGroupWithMergeSettings_Integration(t *testing.T) {
	client := SetupIntegrationClient(t)

	// Create a group with default merge settings
	group := CreateTestGroup(t, client)

	// Update the group with merge settings
	updatedGroup, _, err := client.Groups.UpdateGroup(group.ID, &gitlab.UpdateGroupOptions{
		OnlyAllowMergeIfAllDiscussionsAreResolved: gitlab.Ptr(true),
		OnlyAllowMergeIfPipelineSucceeds:          gitlab.Ptr(true),
		AllowMergeOnSkippedPipeline:               gitlab.Ptr(false),
	})
	require.NoError(t, err, "Failed to update group")

	assert.NotNil(t, updatedGroup)
	assert.Equal(t, group.ID, updatedGroup.ID)
	assert.True(t, updatedGroup.OnlyAllowMergeIfAllDiscussionsAreResolved)
	assert.True(t, updatedGroup.OnlyAllowMergeIfPipelineSucceeds)
	assert.False(t, updatedGroup.AllowMergeOnSkippedPipeline)

	// Verify the settings persist by getting the group again
	retrievedGroup, _, err := client.Groups.GetGroup(group.ID, &gitlab.GetGroupOptions{})
	require.NoError(t, err, "Failed to get updated group")
	assert.True(t, retrievedGroup.OnlyAllowMergeIfAllDiscussionsAreResolved)
	assert.True(t, retrievedGroup.OnlyAllowMergeIfPipelineSucceeds)
	assert.False(t, retrievedGroup.AllowMergeOnSkippedPipeline)
}

func Test_GroupsUpdateGroupToggleMergeSettings_Integration(t *testing.T) {
	client := SetupIntegrationClient(t)

	// Create a group with merge settings enabled
	group := CreateTestGroupWithOptions(t, client, &gitlab.CreateGroupOptions{
		Name:       gitlab.Ptr("testgroup-toggle"),
		Path:       gitlab.Ptr("testgroup-toggle"),
		Visibility: gitlab.Ptr(gitlab.PublicVisibility),
		OnlyAllowMergeIfAllDiscussionsAreResolved: gitlab.Ptr(true),
		OnlyAllowMergeIfPipelineSucceeds:          gitlab.Ptr(true),
		AllowMergeOnSkippedPipeline:               gitlab.Ptr(false),
	})

	// Toggle the settings to opposite values
	updatedGroup, _, err := client.Groups.UpdateGroup(group.ID, &gitlab.UpdateGroupOptions{
		OnlyAllowMergeIfAllDiscussionsAreResolved: gitlab.Ptr(false),
		OnlyAllowMergeIfPipelineSucceeds:          gitlab.Ptr(false),
		AllowMergeOnSkippedPipeline:               gitlab.Ptr(true),
	})
	require.NoError(t, err, "Failed to update group")

	assert.NotNil(t, updatedGroup)
	assert.False(t, updatedGroup.OnlyAllowMergeIfAllDiscussionsAreResolved)
	assert.False(t, updatedGroup.OnlyAllowMergeIfPipelineSucceeds)
	assert.True(t, updatedGroup.AllowMergeOnSkippedPipeline)
}
