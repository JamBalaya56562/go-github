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

func TestCopilotService_GetEnterpriseCodeReviewPolicy(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/copilot/policies/code-review", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"policy_state":"enabled_for_all_organizations"}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.GetEnterpriseCodeReviewPolicy(ctx, "e")
	if err != nil {
		t.Errorf("Copilot.GetEnterpriseCodeReviewPolicy returned error: %v", err)
	}

	want := &CopilotEnterpriseCodeReviewPolicy{PolicyState: new("enabled_for_all_organizations")}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.GetEnterpriseCodeReviewPolicy mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetEnterpriseCodeReviewPolicy"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.GetEnterpriseCodeReviewPolicy(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.GetEnterpriseCodeReviewPolicy(ctx, "e")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCopilotService_SetEnterpriseCodeReviewPolicy(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := SetCopilotEnterpriseCodeReviewPolicyRequest{PolicyState: "configured_by_organization_admins"}

	mux.HandleFunc("/enterprises/e/copilot/policies/code-review", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"policy_state":"configured_by_organization_admins"}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Copilot.SetEnterpriseCodeReviewPolicy(ctx, "e", body)
	if err != nil {
		t.Errorf("Copilot.SetEnterpriseCodeReviewPolicy returned error: %v", err)
	}

	const methodName = "SetEnterpriseCodeReviewPolicy"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Copilot.SetEnterpriseCodeReviewPolicy(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Copilot.SetEnterpriseCodeReviewPolicy(ctx, "e", body)
	})
}

func TestCopilotService_GetOrganizationCodeReviewPolicy(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/copilot/policies/code-review", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"configured_state":null,"effective_state":"enabled","editable":false,"managed_by":"enterprise"}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.GetOrganizationCodeReviewPolicy(ctx, "o")
	if err != nil {
		t.Errorf("Copilot.GetOrganizationCodeReviewPolicy returned error: %v", err)
	}

	want := &CopilotOrganizationCodeReviewPolicy{EffectiveState: "enabled", ManagedBy: "enterprise"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.GetOrganizationCodeReviewPolicy mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetOrganizationCodeReviewPolicy"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.GetOrganizationCodeReviewPolicy(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.GetOrganizationCodeReviewPolicy(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCopilotService_SetOrganizationCodeReviewPolicy(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := SetCopilotOrganizationCodeReviewPolicyRequest{State: "enabled"}

	mux.HandleFunc("/orgs/o/copilot/policies/code-review", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"state":"enabled"}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Copilot.SetOrganizationCodeReviewPolicy(ctx, "o", body)
	if err != nil {
		t.Errorf("Copilot.SetOrganizationCodeReviewPolicy returned error: %v", err)
	}

	const methodName = "SetOrganizationCodeReviewPolicy"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Copilot.SetOrganizationCodeReviewPolicy(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Copilot.SetOrganizationCodeReviewPolicy(ctx, "o", body)
	})
}

func TestCopilotService_GetOrganizationCodeReviewRunner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/copilot/code-review/runner", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"runner_type":"standard","runner_labels":[],"runner_group_name":null,"allow_repository_customization":true,"configured_by":"coding_agent"}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.GetOrganizationCodeReviewRunner(ctx, "o")
	if err != nil {
		t.Errorf("Copilot.GetOrganizationCodeReviewRunner returned error: %v", err)
	}

	want := &CopilotCodeReviewRunner{
		RunnerType:                   "standard",
		RunnerLabels:                 []string{},
		AllowRepositoryCustomization: true,
		ConfiguredBy:                 "coding_agent",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.GetOrganizationCodeReviewRunner mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetOrganizationCodeReviewRunner"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.GetOrganizationCodeReviewRunner(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.GetOrganizationCodeReviewRunner(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCopilotService_SetOrganizationCodeReviewRunner(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := SetCopilotCodeReviewRunnerRequest{
		RunnerType:                   "labeled",
		RunnerLabels:                 []string{"l"},
		RunnerGroupName:              new("g"),
		AllowRepositoryCustomization: new(false),
	}

	mux.HandleFunc("/orgs/o/copilot/code-review/runner", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"runner_type":"labeled","runner_labels":["l"],"runner_group_name":"g","allow_repository_customization":false}`)
		fmt.Fprint(w, `{"runner_type":"labeled","runner_labels":["l"],"runner_group_name":"g","allow_repository_customization":false,"configured_by":"code_review"}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.SetOrganizationCodeReviewRunner(ctx, "o", body)
	if err != nil {
		t.Errorf("Copilot.SetOrganizationCodeReviewRunner returned error: %v", err)
	}

	want := &CopilotCodeReviewRunner{
		RunnerType:      "labeled",
		RunnerLabels:    []string{"l"},
		RunnerGroupName: new("g"),
		ConfiguredBy:    "code_review",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.SetOrganizationCodeReviewRunner mismatch (-want +got):\n%v", diff)
	}

	const methodName = "SetOrganizationCodeReviewRunner"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.SetOrganizationCodeReviewRunner(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.SetOrganizationCodeReviewRunner(ctx, "o", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCopilotService_GetOrganizationCodeReviewSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/copilot/code-review/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"default_review_effort":{"configured":null,"effective":"balanced","github_default":"balanced","editable":true,"managed_by":"organization"},"available_review_efforts":["lite","balanced"]}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.GetOrganizationCodeReviewSettings(ctx, "o")
	if err != nil {
		t.Errorf("Copilot.GetOrganizationCodeReviewSettings returned error: %v", err)
	}

	want := &CopilotOrganizationCodeReviewSettings{
		DefaultReviewEffort: &CopilotOrganizationReviewEffort{
			Effective:     "balanced",
			GithubDefault: "balanced",
			Editable:      true,
			ManagedBy:     "organization",
		},
		AvailableReviewEfforts: []string{"lite", "balanced"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.GetOrganizationCodeReviewSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetOrganizationCodeReviewSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.GetOrganizationCodeReviewSettings(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.GetOrganizationCodeReviewSettings(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCopilotService_UpdateOrganizationCodeReviewSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := UpdateCopilotOrganizationCodeReviewSettingsRequest{DefaultReviewEffort: new("balanced")}

	mux.HandleFunc("/orgs/o/copilot/code-review/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"default_review_effort":"balanced"}`)
		fmt.Fprint(w, `{"default_review_effort":{"configured":"balanced","effective":"balanced","github_default":"balanced","editable":true,"managed_by":"organization"},"available_review_efforts":["lite","balanced"]}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.UpdateOrganizationCodeReviewSettings(ctx, "o", body)
	if err != nil {
		t.Errorf("Copilot.UpdateOrganizationCodeReviewSettings returned error: %v", err)
	}

	want := &CopilotOrganizationCodeReviewSettings{
		DefaultReviewEffort: &CopilotOrganizationReviewEffort{
			Configured:    new("balanced"),
			Effective:     "balanced",
			GithubDefault: "balanced",
			Editable:      true,
			ManagedBy:     "organization",
		},
		AvailableReviewEfforts: []string{"lite", "balanced"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.UpdateOrganizationCodeReviewSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateOrganizationCodeReviewSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.UpdateOrganizationCodeReviewSettings(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.UpdateOrganizationCodeReviewSettings(ctx, "o", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCopilotService_GetRepositoryCodeReviewSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/copilot/code-review/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"review_effort":{"configured":null,"effective":"balanced"},"available_review_efforts":["lite","balanced"],"severity_filter":"no_filter","custom_instructions_enabled":true,"mcp_enabled":true,"cross_repo_context_enabled":true}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.GetRepositoryCodeReviewSettings(ctx, "o", "r")
	if err != nil {
		t.Errorf("Copilot.GetRepositoryCodeReviewSettings returned error: %v", err)
	}

	want := &CopilotRepositoryCodeReviewSettings{
		ReviewEffort:              &CopilotRepositoryReviewEffort{Effective: "balanced"},
		AvailableReviewEfforts:    []string{"lite", "balanced"},
		SeverityFilter:            "no_filter",
		CustomInstructionsEnabled: true,
		MCPEnabled:                true,
		CrossRepoContextEnabled:   true,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.GetRepositoryCodeReviewSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetRepositoryCodeReviewSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.GetRepositoryCodeReviewSettings(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.GetRepositoryCodeReviewSettings(ctx, "o", "r")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestCopilotService_UpdateRepositoryCodeReviewSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := UpdateCopilotRepositoryCodeReviewSettingsRequest{
		ReviewEffort:              new("balanced"),
		SeverityFilter:            new("low"),
		CustomInstructionsEnabled: new(true),
		MCPEnabled:                new(true),
		CrossRepoContextEnabled:   new(true),
	}

	mux.HandleFunc("/repos/o/r/copilot/code-review/settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"review_effort":"balanced","severity_filter":"low","custom_instructions_enabled":true,"mcp_enabled":true,"cross_repo_context_enabled":true}`)
		fmt.Fprint(w, `{"review_effort":{"configured":"balanced","effective":"balanced"},"available_review_efforts":["lite","balanced"],"severity_filter":"low","custom_instructions_enabled":true,"mcp_enabled":true,"cross_repo_context_enabled":true}`)
	})

	ctx := t.Context()
	got, _, err := client.Copilot.UpdateRepositoryCodeReviewSettings(ctx, "o", "r", body)
	if err != nil {
		t.Errorf("Copilot.UpdateRepositoryCodeReviewSettings returned error: %v", err)
	}

	want := &CopilotRepositoryCodeReviewSettings{
		ReviewEffort:              &CopilotRepositoryReviewEffort{Configured: new("balanced"), Effective: "balanced"},
		AvailableReviewEfforts:    []string{"lite", "balanced"},
		SeverityFilter:            "low",
		CustomInstructionsEnabled: true,
		MCPEnabled:                true,
		CrossRepoContextEnabled:   true,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Copilot.UpdateRepositoryCodeReviewSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateRepositoryCodeReviewSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Copilot.UpdateRepositoryCodeReviewSettings(ctx, "\n", "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Copilot.UpdateRepositoryCodeReviewSettings(ctx, "o", "r", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
