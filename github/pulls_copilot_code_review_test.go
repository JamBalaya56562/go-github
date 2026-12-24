// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestPullRequestsService_RequestCopilotCodeReview(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := RequestCopilotCodeReviewRequest{ReviewEffort: new("balanced")}

	mux.HandleFunc("/repos/o/r/pulls/1/copilot-code-review", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"review_effort":"balanced"}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"node_id":"n","state":"PENDING"}`)
	})

	ctx := t.Context()
	got, _, err := client.PullRequests.RequestCopilotCodeReview(ctx, "o", "r", 1, body)
	if err != nil {
		t.Errorf("PullRequests.RequestCopilotCodeReview returned error: %v", err)
	}

	want := &RequestCopilotCodeReviewResponse{NodeID: "n", State: "PENDING"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("PullRequests.RequestCopilotCodeReview mismatch (-want +got):\n%v", diff)
	}

	const methodName = "RequestCopilotCodeReview"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.PullRequests.RequestCopilotCodeReview(ctx, "\n", "\n", 1, body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.PullRequests.RequestCopilotCodeReview(ctx, "o", "r", 1, body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
