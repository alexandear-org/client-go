//
// Copyright 2021, Sander van Harmelen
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

package main

import (
	"context"
	"log"
	"net/http"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func createMergeRequestAndSetAutoMerge() {
	git, err := gitlab.NewClient("yourtokengoeshere")
	if err != nil {
		log.Fatal(err)
	}

	projectName := "example/example"

	// Create a new Merge Request
	mr, _, err := git.MergeRequests.CreateMergeRequest(projectName, &gitlab.CreateMergeRequestOptions{
		SourceBranch:       gitlab.Ptr("my-topic-branch"),
		TargetBranch:       gitlab.Ptr("main"),
		Title:              gitlab.Ptr("New MergeRequest"),
		Description:        gitlab.Ptr("New MergeRequest"),
		RemoveSourceBranch: gitlab.Ptr(true),
	})
	if err != nil {
		log.Fatal(err)
	}

	// Set auto-merge to created Merge Request
	// c.f. https://docs.gitlab.com/user/project/merge_requests/auto_merge/
	_, _, err = git.MergeRequests.AcceptMergeRequest(
		projectName, mr.IID, &gitlab.AcceptMergeRequestOptions{MergeWhenPipelineSucceeds: gitlab.Ptr(true)},

		// RetryHTTPCheck retries when 429 and 5xx errors.
		gitlab.WithRequestRetry(git.RetryHTTPCheck(func(ctx context.Context, resp *http.Response) (bool, error) {
			// In addition to the above, further retries are made at 405 and 422 errors
			//
			// If AcceptMergeRequest is called immediately after CreateMergeRequest, 405 or 422 error will be returned.
			// c.f. https://docs.gitlab.com/api/merge_requests/#merge-a-merge-request
			if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusUnprocessableEntity {
				return true, nil
			}
			return false, nil
		})),
	)
	if err != nil {
		log.Fatal(err)
	}
}
