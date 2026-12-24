// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// RequestCopilotCodeReviewRequest represents a request for a Copilot code review.
type RequestCopilotCodeReviewRequest struct {
	// ReviewEffort is the effort level to use for the review. If it is nil, the default effort level is used.
	ReviewEffort *string `json:"review_effort,omitempty"`
}

// RequestCopilotCodeReviewResponse represents the review request that was created for Copilot.
type RequestCopilotCodeReviewResponse struct {
	// NodeID is the global node ID of the review request.
	NodeID string `json:"node_id"`
	// State is the state of the review request. It is always "PENDING".
	State string `json:"state"`
}

// RequestCopilotCodeReview requests a Copilot code review for a pull request. If a review has already completed,
// a new review is requested. If a request is already pending, GitHub responds with 409 Conflict.
//
// GitHub API docs: https://docs.github.com/rest/pulls/copilot-code-review?apiVersion=2022-11-28#request-a-copilot-code-review-for-a-pull-request
//
//meta:operation POST /repos/{owner}/{repo}/pulls/{pull_number}/copilot-code-review
func (s *PullRequestsService) RequestCopilotCodeReview(ctx context.Context, owner, repo string, number int, body RequestCopilotCodeReviewRequest) (*RequestCopilotCodeReviewResponse, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/pulls/%v/copilot-code-review", owner, repo, number)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var result *RequestCopilotCodeReviewResponse
	resp, err := s.client.Do(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}
