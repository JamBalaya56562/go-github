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

// dryRunBeingStopped is the status that GitHub returns when a dry run is being stopped.
const dryRunBeingStopped = "cancelling" //nolint:misspell // GitHub uses this spelling.

func TestSecretScanningService_StartCustomPatternsDryRunForRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := StartCustomPatternsDryRunForRepoRequest{
		Patterns: []*SecretScanningCustomPatternToDryRun{
			{PatternID: 2, CustomPatternVersion: new("v2")},
			{PatternID: 3},
		},
	}

	mux.HandleFunc("/repos/o/r/secret-scanning/custom-patterns/dry-runs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"patterns":[{"pattern_id":2,"custom_pattern_version":"v2"},{"pattern_id":3,"custom_pattern_version":null}]}`)
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"dry_run_id": 42}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.StartCustomPatternsDryRunForRepo(ctx, "o", "r", body)
	if err != nil {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForRepo returned error: %v", err)
	}

	want := &StartCustomPatternsDryRunResponse{DryRunID: 42}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForRepo mismatch (-want +got):\n%v", diff)
	}

	const methodName = "StartCustomPatternsDryRunForRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.StartCustomPatternsDryRunForRepo(ctx, "\n", "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.StartCustomPatternsDryRunForRepo(ctx, "o", "r", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_GetCustomPatternsDryRunForRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/secret-scanning/custom-patterns/dry-runs/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"dry_run_id": 42,
			"status": "in_progress",
			"total_repos": 30,
			"started_at": `+referenceTimeStr+`,
			"finished_at": null,
			"patterns": [
				{"id": 2, "name": "A", "custom_pattern_version": "v2", "status": "completed", "match_count": 1000, "reason": "result_cap_reached"},
				{"id": 3, "name": "B", "custom_pattern_version": null, "status": "in_progress", "match_count": 42, "reason": null}
			]
		}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.GetCustomPatternsDryRunForRepo(ctx, "o", "r", 42)
	if err != nil {
		t.Errorf("SecretScanning.GetCustomPatternsDryRunForRepo returned error: %v", err)
	}

	want := &SecretScanningCustomPatternsDryRun{
		DryRunID:   42,
		Status:     "in_progress",
		TotalRepos: 30,
		StartedAt:  &referenceTimestamp,
		Patterns: []*SecretScanningCustomPatternDryRunResult{
			{ID: 2, Name: "A", CustomPatternVersion: new("v2"), Status: "completed", MatchCount: 1000, Reason: new("result_cap_reached")},
			{ID: 3, Name: "B", Status: "in_progress", MatchCount: 42},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.GetCustomPatternsDryRunForRepo mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetCustomPatternsDryRunForRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.GetCustomPatternsDryRunForRepo(ctx, "\n", "\n", 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.GetCustomPatternsDryRunForRepo(ctx, "o", "r", 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_CancelCustomPatternsDryRunForRepo(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/secret-scanning/custom-patterns/dry-runs/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"dry_run_id": 42, "status": "`+dryRunBeingStopped+`"}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.CancelCustomPatternsDryRunForRepo(ctx, "o", "r", 42)
	if err != nil {
		t.Errorf("SecretScanning.CancelCustomPatternsDryRunForRepo returned error: %v", err)
	}

	want := &CancelCustomPatternsDryRunResponse{DryRunID: 42, Status: dryRunBeingStopped}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.CancelCustomPatternsDryRunForRepo mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CancelCustomPatternsDryRunForRepo"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.CancelCustomPatternsDryRunForRepo(ctx, "\n", "\n", 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.CancelCustomPatternsDryRunForRepo(ctx, "o", "r", 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_StartCustomPatternsDryRunForOrg(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := StartCustomPatternsDryRunForOrgRequest{
		Patterns: []*SecretScanningCustomPatternToDryRun{
			{PatternID: 2, CustomPatternVersion: new("v2")},
			{PatternID: 3},
		},
		SelectedRepositoryIDs: []int64{10, 11},
	}

	mux.HandleFunc("/orgs/o/secret-scanning/custom-patterns/dry-runs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"patterns":[{"pattern_id":2,"custom_pattern_version":"v2"},{"pattern_id":3,"custom_pattern_version":null}],"selected_repository_ids":[10,11]}`)
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"dry_run_id": 42}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.StartCustomPatternsDryRunForOrg(ctx, "o", body)
	if err != nil {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForOrg returned error: %v", err)
	}

	want := &StartCustomPatternsDryRunResponse{DryRunID: 42}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForOrg mismatch (-want +got):\n%v", diff)
	}

	const methodName = "StartCustomPatternsDryRunForOrg"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.StartCustomPatternsDryRunForOrg(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.StartCustomPatternsDryRunForOrg(ctx, "o", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_GetCustomPatternsDryRunForOrg(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/secret-scanning/custom-patterns/dry-runs/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"dry_run_id": 42,
			"status": "in_progress",
			"total_repos": 30,
			"started_at": `+referenceTimeStr+`,
			"finished_at": null,
			"patterns": [
				{"id": 2, "name": "A", "custom_pattern_version": "v2", "status": "completed", "match_count": 1000, "reason": "result_cap_reached"},
				{"id": 3, "name": "B", "custom_pattern_version": null, "status": "in_progress", "match_count": 42, "reason": null}
			]
		}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.GetCustomPatternsDryRunForOrg(ctx, "o", 42)
	if err != nil {
		t.Errorf("SecretScanning.GetCustomPatternsDryRunForOrg returned error: %v", err)
	}

	want := &SecretScanningCustomPatternsDryRun{
		DryRunID:   42,
		Status:     "in_progress",
		TotalRepos: 30,
		StartedAt:  &referenceTimestamp,
		Patterns: []*SecretScanningCustomPatternDryRunResult{
			{ID: 2, Name: "A", CustomPatternVersion: new("v2"), Status: "completed", MatchCount: 1000, Reason: new("result_cap_reached")},
			{ID: 3, Name: "B", Status: "in_progress", MatchCount: 42},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.GetCustomPatternsDryRunForOrg mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetCustomPatternsDryRunForOrg"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.GetCustomPatternsDryRunForOrg(ctx, "\n", 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.GetCustomPatternsDryRunForOrg(ctx, "o", 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_CancelCustomPatternsDryRunForOrg(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/secret-scanning/custom-patterns/dry-runs/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"dry_run_id": 42, "status": "`+dryRunBeingStopped+`"}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.CancelCustomPatternsDryRunForOrg(ctx, "o", 42)
	if err != nil {
		t.Errorf("SecretScanning.CancelCustomPatternsDryRunForOrg returned error: %v", err)
	}

	want := &CancelCustomPatternsDryRunResponse{DryRunID: 42, Status: dryRunBeingStopped}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.CancelCustomPatternsDryRunForOrg mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CancelCustomPatternsDryRunForOrg"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.CancelCustomPatternsDryRunForOrg(ctx, "\n", 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.CancelCustomPatternsDryRunForOrg(ctx, "o", 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_StartCustomPatternsDryRunForEnterprise(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := StartCustomPatternsDryRunForEnterpriseRequest{
		Patterns: []*SecretScanningCustomPatternToDryRun{
			{PatternID: 2, CustomPatternVersion: new("v2")},
			{PatternID: 3},
		},
		SelectedRepositoryIDs: []int64{10, 11},
	}

	mux.HandleFunc("/enterprises/e/secret-scanning/custom-patterns/dry-runs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"patterns":[{"pattern_id":2,"custom_pattern_version":"v2"},{"pattern_id":3,"custom_pattern_version":null}],"selected_repository_ids":[10,11]}`)
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"dry_run_id": 42}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.StartCustomPatternsDryRunForEnterprise(ctx, "e", body)
	if err != nil {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForEnterprise returned error: %v", err)
	}

	want := &StartCustomPatternsDryRunResponse{DryRunID: 42}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForEnterprise mismatch (-want +got):\n%v", diff)
	}

	const methodName = "StartCustomPatternsDryRunForEnterprise"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.StartCustomPatternsDryRunForEnterprise(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.StartCustomPatternsDryRunForEnterprise(ctx, "e", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_GetCustomPatternsDryRunForEnterprise(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/secret-scanning/custom-patterns/dry-runs/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{
			"dry_run_id": 42,
			"status": "in_progress",
			"total_repos": 30,
			"started_at": `+referenceTimeStr+`,
			"finished_at": null,
			"patterns": [
				{"id": 2, "name": "A", "custom_pattern_version": "v2", "status": "completed", "match_count": 1000, "reason": "result_cap_reached"},
				{"id": 3, "name": "B", "custom_pattern_version": null, "status": "in_progress", "match_count": 42, "reason": null}
			]
		}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.GetCustomPatternsDryRunForEnterprise(ctx, "e", 42)
	if err != nil {
		t.Errorf("SecretScanning.GetCustomPatternsDryRunForEnterprise returned error: %v", err)
	}

	want := &SecretScanningCustomPatternsDryRun{
		DryRunID:   42,
		Status:     "in_progress",
		TotalRepos: 30,
		StartedAt:  &referenceTimestamp,
		Patterns: []*SecretScanningCustomPatternDryRunResult{
			{ID: 2, Name: "A", CustomPatternVersion: new("v2"), Status: "completed", MatchCount: 1000, Reason: new("result_cap_reached")},
			{ID: 3, Name: "B", Status: "in_progress", MatchCount: 42},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.GetCustomPatternsDryRunForEnterprise mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetCustomPatternsDryRunForEnterprise"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.GetCustomPatternsDryRunForEnterprise(ctx, "\n", 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.GetCustomPatternsDryRunForEnterprise(ctx, "e", 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_CancelCustomPatternsDryRunForEnterprise(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/secret-scanning/custom-patterns/dry-runs/42", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"dry_run_id": 42, "status": "`+dryRunBeingStopped+`"}`)
	})

	ctx := t.Context()
	got, _, err := client.SecretScanning.CancelCustomPatternsDryRunForEnterprise(ctx, "e", 42)
	if err != nil {
		t.Errorf("SecretScanning.CancelCustomPatternsDryRunForEnterprise returned error: %v", err)
	}

	want := &CancelCustomPatternsDryRunResponse{DryRunID: 42, Status: dryRunBeingStopped}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("SecretScanning.CancelCustomPatternsDryRunForEnterprise mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CancelCustomPatternsDryRunForEnterprise"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.SecretScanning.CancelCustomPatternsDryRunForEnterprise(ctx, "\n", 42)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.SecretScanning.CancelCustomPatternsDryRunForEnterprise(ctx, "e", 42)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestSecretScanningService_StartCustomPatternsDryRunForOrg_allRepositories(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/secret-scanning/custom-patterns/dry-runs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"patterns":[{"pattern_id":2,"custom_pattern_version":"v2"}]}`)
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"dry_run_id": 42}`)
	})

	body := StartCustomPatternsDryRunForOrgRequest{
		Patterns: []*SecretScanningCustomPatternToDryRun{{PatternID: 2, CustomPatternVersion: new("v2")}},
	}
	if _, _, err := client.SecretScanning.StartCustomPatternsDryRunForOrg(t.Context(), "o", body); err != nil {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForOrg returned error: %v", err)
	}
}

func TestSecretScanningService_StartCustomPatternsDryRunForRepo_invalidJSON(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/secret-scanning/custom-patterns/dry-runs", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{`)
	})

	got, _, err := client.SecretScanning.StartCustomPatternsDryRunForRepo(t.Context(), "o", "r", StartCustomPatternsDryRunForRepoRequest{})
	if err == nil {
		t.Error("SecretScanning.StartCustomPatternsDryRunForRepo returned nil error, want a JSON error")
	}
	if got != nil {
		t.Errorf("SecretScanning.StartCustomPatternsDryRunForRepo = %#v, want nil", got)
	}
}
