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

const (
	finishedDependabotUpdateJobJSON = `{
		"job_id": 9001,
		"update_config_id": 42,
		"status": "completed_with_errors",
		"finished_at": ` + referenceTimeStr + `,
		"trigger": "api",
		"package_ecosystem": "npm",
		"directories": ["/"],
		"target_branch": "main",
		"multi_ecosystem_group": "frontend",
		"pull_requests": [412],
		"errors": [{"type": "dependency_file_not_found", "message": "No package.json in /"}],
		"html_url": "https://github.com/o/r/network/updates/9001"
	}`
	queuedDependabotUpdateJobJSON = `{
		"job_id": 9002,
		"update_config_id": 42,
		"status": "queued",
		"finished_at": null,
		"trigger": "api",
		"package_ecosystem": "npm",
		"directories": ["/"],
		"target_branch": "main",
		"multi_ecosystem_group": null,
		"pull_requests": [],
		"errors": [],
		"html_url": "https://github.com/o/r/network/updates/9002"
	}`
)

func finishedDependabotUpdateJob() *DependabotUpdateJob {
	return &DependabotUpdateJob{
		JobID:               9001,
		UpdateConfigID:      42,
		Status:              "completed_with_errors",
		FinishedAt:          &referenceTimestamp,
		Trigger:             "api",
		PackageEcosystem:    new("npm"),
		Directories:         []string{"/"},
		TargetBranch:        "main",
		MultiEcosystemGroup: new("frontend"),
		PullRequests:        []int{412},
		Errors:              []*DependabotUpdateJobError{{Type: "dependency_file_not_found", Message: "No package.json in /"}},
		HTMLURL:             "https://github.com/o/r/network/updates/9001",
	}
}

func queuedDependabotUpdateJob() *DependabotUpdateJob {
	return &DependabotUpdateJob{
		JobID:            9002,
		UpdateConfigID:   42,
		Status:           "queued",
		Trigger:          "api",
		PackageEcosystem: new("npm"),
		Directories:      []string{"/"},
		TargetBranch:     "main",
		PullRequests:     []int{},
		Errors:           []*DependabotUpdateJobError{},
		HTMLURL:          "https://github.com/o/r/network/updates/9002",
	}
}

func TestDependabotService_TriggerUpdate(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := TriggerDependabotUpdateRequest{
		PackageEcosystem: "npm",
		Directory:        "/",
		TargetBranch:     new("main"),
	}

	mux.HandleFunc("/repos/o/r/dependabot/updates", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"package_ecosystem":"npm","directory":"/","target_branch":"main"}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, queuedDependabotUpdateJobJSON)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.TriggerUpdate(ctx, "o", "r", body)
	if err != nil {
		t.Errorf("Dependabot.TriggerUpdate returned error: %v", err)
	}

	want := queuedDependabotUpdateJob()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerUpdate mismatch (-want +got):\n%v", diff)
	}

	const methodName = "TriggerUpdate"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.TriggerUpdate(ctx, "\n", "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.TriggerUpdate(ctx, "o", "r", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_TriggerUpdate_accepted(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"package_ecosystem":"npm","directory":"/"}`)
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, queuedDependabotUpdateJobJSON)
	})

	body := TriggerDependabotUpdateRequest{PackageEcosystem: "npm", Directory: "/"}
	got, resp, err := client.Dependabot.TriggerUpdate(t.Context(), "o", "r", body)
	if err != nil {
		t.Errorf("Dependabot.TriggerUpdate returned error: %v", err)
	}
	if resp.StatusCode != http.StatusAccepted {
		t.Errorf("Dependabot.TriggerUpdate returned status %v, want %v", resp.StatusCode, http.StatusAccepted)
	}

	want := queuedDependabotUpdateJob()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerUpdate mismatch (-want +got):\n%v", diff)
	}
}

func TestDependabotService_TriggerUpdate_acceptedInvalidJSON(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{`)
	})

	got, _, err := client.Dependabot.TriggerUpdate(t.Context(), "o", "r", TriggerDependabotUpdateRequest{})
	if err == nil {
		t.Error("Dependabot.TriggerUpdate returned nil error, want a JSON error")
	}
	if got != nil {
		t.Errorf("Dependabot.TriggerUpdate = %#v, want nil", got)
	}
}

func TestDependabotService_TriggerMultiEcosystemGroupUpdate(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates/multi-ecosystem-groups/{group}", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		if got, want := r.PathValue("group"), "front/end"; got != want {
			t.Errorf("group name = %q, want %q", got, want)
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"multi_ecosystem_group": "front/end", "jobs": [`+finishedDependabotUpdateJobJSON+`]}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "o", "r", "front/end")
	if err != nil {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate returned error: %v", err)
	}

	want := &DependabotMultiEcosystemGroupUpdate{
		MultiEcosystemGroup: "front/end",
		Jobs:                []*DependabotUpdateJob{finishedDependabotUpdateJob()},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate mismatch (-want +got):\n%v", diff)
	}

	const methodName = "TriggerMultiEcosystemGroupUpdate"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "\n", "\n", "front/end")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.TriggerMultiEcosystemGroupUpdate(ctx, "o", "r", "front/end")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_TriggerMultiEcosystemGroupUpdate_accepted(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates/multi-ecosystem-groups/frontend", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprint(w, `{"multi_ecosystem_group": "frontend", "jobs": [`+queuedDependabotUpdateJobJSON+`]}`)
	})

	got, _, err := client.Dependabot.TriggerMultiEcosystemGroupUpdate(t.Context(), "o", "r", "frontend")
	if err != nil {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate returned error: %v", err)
	}

	want := &DependabotMultiEcosystemGroupUpdate{
		MultiEcosystemGroup: "frontend",
		Jobs:                []*DependabotUpdateJob{queuedDependabotUpdateJob()},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.TriggerMultiEcosystemGroupUpdate mismatch (-want +got):\n%v", diff)
	}
}

func TestDependabotService_GetUpdateJob(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/updates/9001", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, finishedDependabotUpdateJobJSON)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.GetUpdateJob(ctx, "o", "r", 9001)
	if err != nil {
		t.Errorf("Dependabot.GetUpdateJob returned error: %v", err)
	}

	want := finishedDependabotUpdateJob()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.GetUpdateJob mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetUpdateJob"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.GetUpdateJob(ctx, "\n", "\n", 9001)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.GetUpdateJob(ctx, "o", "r", 9001)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
