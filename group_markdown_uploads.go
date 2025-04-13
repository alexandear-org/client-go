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

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"
)

type (
	GroupMarkdownUploadsServiceInterface interface {
		ListGroupMarkdownUploads(gid interface{}, opt *ListGroupMarkdownUploadsOptions, options ...RequestOptionFunc) ([]*GroupMarkdownUpload, *Response, error)
		DownloadGroupMarkdownUploadByID(gid interface{}, uploadID int, options ...RequestOptionFunc) (io.Reader, *Response, error)
		DownloadGroupMarkdownUploadBySecretAndFilename(gid interface{}, secret string, filename string, options ...RequestOptionFunc) (io.Reader, *Response, error)
		DeleteGroupMarkdownUploadByID(gid interface{}, uploadID int, options ...RequestOptionFunc) (*Response, error)
		DeleteGroupMarkdownUploadBySecretAndFilename(gid interface{}, secret string, filename string, options ...RequestOptionFunc) (*Response, error)
	}

	// GroupMarkdownUploadsService handles communication with the group markdown uploads
	// related methods of the GitLab API.
	//
	// Gitlab API docs: https://docs.gitlab.com/api/group_markdown_uploads/
	GroupMarkdownUploadsService struct {
		client *Client
	}
)

var _ GroupMarkdownUploadsServiceInterface = (*GroupMarkdownUploadsService)(nil)

// GroupMarkdownUpload represents a single group markdown upload.
//
// Gitlab API docs: https://docs.gitlab.com/api/group_markdown_uploads/
type GroupMarkdownUpload struct {
	ID         int        `json:"id"`
	Size       int        `json:"size"`
	Filename   string     `json:"filename"`
	CreatedAt  *time.Time `json:"created_at"`
	UploadedBy *User      `json:"uploaded_by"`
}

// Gets a string representation of a GroupMarkdownUpload.
//
// GitLab API docs: https://docs.gitlab.com/api/group_markdown_uploads/
func (m GroupMarkdownUpload) String() string {
	return Stringify(m)
}

type ListGroupMarkdownUploadsOptions struct {
	ListOptions
}

// ListGroupMarkdownUploads gets all markdown uploads for a group.
//
// GitLab API Docs:
// https://docs.gitlab.com/api/group_markdown_uploads/#list-uploads
func (s *GroupMarkdownUploadsService) ListGroupMarkdownUploads(gid interface{}, opt *ListGroupMarkdownUploadsOptions, options ...RequestOptionFunc) ([]*GroupMarkdownUpload, *Response, error) {
	group, err := parseID(gid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("groups/%s/uploads", PathEscape(group))

	req, err := s.client.NewRequest(http.MethodGet, u, opt, options)
	if err != nil {
		return nil, nil, err
	}

	var uploads []*GroupMarkdownUpload
	resp, err := s.client.Do(req, &uploads)
	if err != nil {
		return nil, resp, err
	}

	return uploads, resp, err
}

// DownloadGroupMarkdownUploadByID downloads a specific upload by ID.
//
// GitLab API Docs:
// https://docs.gitlab.com/api/group_markdown_uploads/#download-an-uploaded-file-by-id
func (s *GroupMarkdownUploadsService) DownloadGroupMarkdownUploadByID(gid interface{}, uploadID int, options ...RequestOptionFunc) (io.Reader, *Response, error) {
	group, err := parseID(gid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("groups/%s/uploads/%d", PathEscape(group), uploadID)

	req, err := s.client.NewRequest(http.MethodGet, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var file bytes.Buffer
	resp, err := s.client.Do(req, &file)
	if err != nil {
		return nil, resp, err
	}

	return &file, resp, err
}

// DownloadGroupMarkdownUploadBySecretAndFilename downloads a specific upload
// by secret and filename.
//
// GitLab API Docs:
// https://docs.gitlab.com/api/group_markdown_uploads/#download-an-uploaded-file-by-secret-and-filename
func (s *GroupMarkdownUploadsService) DownloadGroupMarkdownUploadBySecretAndFilename(gid interface{}, secret string, filename string, options ...RequestOptionFunc) (io.Reader, *Response, error) {
	group, err := parseID(gid)
	if err != nil {
		return nil, nil, err
	}
	u := fmt.Sprintf("groups/%s/uploads/%s/%s", PathEscape(group), PathEscape(secret), PathEscape(filename))

	req, err := s.client.NewRequest(http.MethodGet, u, nil, options)
	if err != nil {
		return nil, nil, err
	}

	var file bytes.Buffer
	resp, err := s.client.Do(req, &file)
	if err != nil {
		return nil, resp, err
	}

	return &file, resp, err
}

// DeleteGroupMarkdownUploadByID deletes an upload by ID.
//
// GitLab API Docs:
// https://docs.gitlab.com/api/group_markdown_uploads/#delete-an-uploaded-file-by-id
func (s *GroupMarkdownUploadsService) DeleteGroupMarkdownUploadByID(gid interface{}, uploadID int, options ...RequestOptionFunc) (*Response, error) {
	group, err := parseID(gid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("groups/%s/uploads/%d", PathEscape(group), uploadID)

	req, err := s.client.NewRequest(http.MethodDelete, u, nil, options)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// DeleteGroupMarkdownUploadBySecretAndFilename deletes an upload
// by secret and filename.
//
// GitLab API Docs:
// https://docs.gitlab.com/api/group_markdown_uploads/#delete-an-uploaded-file-by-secret-and-filename
func (s *GroupMarkdownUploadsService) DeleteGroupMarkdownUploadBySecretAndFilename(gid interface{}, secret string, filename string, options ...RequestOptionFunc) (*Response, error) {
	group, err := parseID(gid)
	if err != nil {
		return nil, err
	}
	u := fmt.Sprintf("groups/%s/uploads/%s/%s",
		PathEscape(group), PathEscape(secret), PathEscape(filename))

	req, err := s.client.NewRequest(http.MethodDelete, u, nil, options)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
