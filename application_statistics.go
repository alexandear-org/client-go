//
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

import "net/http"

type (
	ApplicationStatisticsServiceInterface interface {
		GetApplicationStatistics(options ...RequestOptionFunc) (*ApplicationStatistics, *Response, error)
	}

	ApplicationStatisticsService struct {
		client *Client
	}
)

var _ ApplicationStatisticsServiceInterface = (*ApplicationStatisticsService)(nil)

type ApplicationStatistics struct {
	Forks         string `json:"forks"`
	Issues        string `json:"issues"`
	MergeRequests string `json:"merge_requests"`
	Notes         string `json:"notes"`
	Snippets      string `json:"snippets"`
	SSHKeys       string `json:"ssh_keys"`
	Milestones    string `json:"milestones"`
	Users         string `json:"users"`
	Groups        string `json:"groups"`
	Projects      string `json:"projects"`
	ActiveUsers   string `json:"active_users"`
}

func (s *ApplicationStatisticsService) GetApplicationStatistics(options ...RequestOptionFunc) (*ApplicationStatistics, *Response, error) {
	req, err := s.client.NewRequest(http.MethodGet, "application/statistics", nil, options)
	if err != nil {
		return nil, nil, err
	}

	statistics := new(ApplicationStatistics)
	resp, err := s.client.Do(req, statistics)
	if err != nil {
		return nil, resp, err
	}
	return statistics, resp, nil
}
