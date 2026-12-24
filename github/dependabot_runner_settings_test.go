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

func TestDependabotService_GetRunnerSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/runner-settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"runner_type":"standard","runner_labels":[],"runner_group":null}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.GetRunnerSettings(ctx, "o", "r")
	if err != nil {
		t.Errorf("Dependabot.GetRunnerSettings returned error: %v", err)
	}

	want := &DependabotRunnerSettings{RunnerType: "standard", RunnerLabels: []string{}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.GetRunnerSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetRunnerSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.GetRunnerSettings(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.GetRunnerSettings(ctx, "o", "r")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_SetRunnerSettings(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := SetDependabotRunnerSettingsRequest{
		RunnerType:   "labeled",
		RunnerLabels: []string{"dependabot"},
		RunnerGroup:  new("dependabot-runners"),
	}

	mux.HandleFunc("/repos/o/r/dependabot/runner-settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"runner_type":"labeled","runner_labels":["dependabot"],"runner_group":"dependabot-runners"}`)
		fmt.Fprint(w, `{"runner_type":"labeled","runner_labels":["dependabot"],"runner_group":"dependabot-runners"}`)
	})

	ctx := t.Context()
	got, _, err := client.Dependabot.SetRunnerSettings(ctx, "o", "r", body)
	if err != nil {
		t.Errorf("Dependabot.SetRunnerSettings returned error: %v", err)
	}

	want := &DependabotRunnerSettings{
		RunnerType:   "labeled",
		RunnerLabels: []string{"dependabot"},
		RunnerGroup:  new("dependabot-runners"),
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Dependabot.SetRunnerSettings mismatch (-want +got):\n%v", diff)
	}

	const methodName = "SetRunnerSettings"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.SetRunnerSettings(ctx, "\n", "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.SetRunnerSettings(ctx, "o", "r", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_SetRunnerSettings_standard(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/dependabot/runner-settings", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"runner_type":"standard"}`)
		fmt.Fprint(w, `{"runner_type":"standard","runner_labels":[],"runner_group":null}`)
	})

	_, _, err := client.Dependabot.SetRunnerSettings(t.Context(), "o", "r", SetDependabotRunnerSettingsRequest{RunnerType: "standard"})
	if err != nil {
		t.Errorf("Dependabot.SetRunnerSettings returned error: %v", err)
	}
}
