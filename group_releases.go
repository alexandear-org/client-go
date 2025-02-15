// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package gitlab

import (
	"fmt"
	"net/http"
	"time"
)

// GroupReleasesService handles communication with the group
// releases related methods of the GitLab API.
//
// GitLab API docs:
// https://docs.gitlab.com/ee/api/group_releases.html
type GroupReleasesService struct {
	client *Client
}

// GroupRelease represents a GitLab group release.
//
// GitLab API docs:
// https://docs.gitlab.com/ee/api/group_releases.html
type GroupRelease struct {
	Name            string              `json:"name"`
	TagName         string              `json:"tag_name"`
	Description     string              `json:"description"`
	CreatedAt       *time.Time          `json:"created_at"`
	ReleasedAt      *time.Time          `json:"released_at"`
	Author          *GroupReleaseAuthor `json:"author"`
	Commit          *GroupReleaseCommit `json:"commit"`
	UpcomingRelease bool                `json:"upcoming_release"`
	CommitPath      string              `json:"commit_path"`
	TagPath         string              `json:"tag_path"`
}

// GroupReleaseAuthor represents a GitLab group release author.
//
// GitLab API docs:
// https://docs.gitlab.com/ee/api/group_releases.html
type GroupReleaseAuthor struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	State     string `json:"state"`
	AvatarURL string `json:"avatar_url"`
	WebURL    string `json:"web_url"`
}

// GroupReleaseCommit represents a GitLab group release commit.
//
// GitLab API docs:
// https://docs.gitlab.com/ee/api/group_releases.html
type GroupReleaseCommit struct {
	ID             string     `json:"id"`
	ShortID        string     `json:"short_id"`
	CreatedAt      *time.Time `json:"created_at"`
	ParentIDs      []string   `json:"parent_ids"`
	Title          string     `json:"title"`
	Message        string     `json:"message"`
	AuthorName     string     `json:"author_name"`
	AuthorEmail    string     `json:"author_email"`
	AuthoredDate   *time.Time `json:"authored_date"`
	CommitterName  string     `json:"committer_name"`
	CommitterEmail string     `json:"committer_email"`
	CommittedDate  *time.Time `json:"committed_date"`
	WebURL         string     `json:"web_url"`
}

// ListGroupReleasesOptions represents the available ListGroupReleases() options.
//
// GitLab API docs:
// https://docs.gitlab.com/ee/api/group_releases.html#list-group-releases
type ListGroupReleasesOptions struct {
	ListOptions
	Simple *bool `url:"simple,omitempty" json:"simple,omitempty"`
}

// ListGroupReleases gets a list of releases for a group.
//
// GitLab API docs:
// https://docs.gitlab.com/ee/api/group_releases.html#list-group-releases
func (s *GroupReleasesService) ListGroupReleases(gid interface{}, opts *ListGroupReleasesOptions, options ...RequestOptionFunc) ([]*GroupRelease, *Response, error) {
	group, err := parseID(gid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("groups/%s/releases", PathEscape(group))

	req, err := s.client.NewRequest(http.MethodGet, u, opts, options)
	if err != nil {
		return nil, nil, err
	}

	var releases []*GroupRelease
	resp, err := s.client.Do(req, &releases)
	if err != nil {
		return nil, resp, err
	}
	return releases, resp, nil
}
