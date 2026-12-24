// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// DependabotRunnerSettings represents the runner that Dependabot uses for a repository.
type DependabotRunnerSettings struct {
	// RunnerType is the type of the runner. Possible values are: "standard", "labeled".
	RunnerType string `json:"runner_type"`
	// RunnerLabels is the runner labels that Dependabot uses. It is empty for "standard".
	RunnerLabels []string `json:"runner_labels"`
	// RunnerGroup is the runner group that Dependabot uses. It is nil for no group.
	RunnerGroup *string `json:"runner_group,omitempty"`
}

// SetDependabotRunnerSettingsRequest represents a request to set the runner that Dependabot uses for a repository.
type SetDependabotRunnerSettingsRequest struct {
	// RunnerType is the type of the runner. Possible values are: "standard", "labeled".
	RunnerType string `json:"runner_type"`
	// RunnerLabels is required for "labeled", with exactly one runner label. It is not allowed for "standard".
	RunnerLabels []string `json:"runner_labels,omitempty"`
	// RunnerGroup is optional for "labeled". If it is omitted, no group is used. It is not allowed for "standard".
	RunnerGroup *string `json:"runner_group,omitempty"`
}

// GetRunnerSettings gets the runner that Dependabot uses for a repository.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/runner-settings?apiVersion=2022-11-28#get-repository-dependabot-runner-settings
//
//meta:operation GET /repos/{owner}/{repo}/dependabot/runner-settings
func (s *DependabotService) GetRunnerSettings(ctx context.Context, owner, repo string) (*DependabotRunnerSettings, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/runner-settings", owner, repo)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var settings *DependabotRunnerSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}

// SetRunnerSettings sets the runner that Dependabot uses for a repository.
//
// Labeled runners are only available for private and internal repositories with GitHub Actions enabled.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/runner-settings?apiVersion=2022-11-28#set-repository-dependabot-runner-settings
//
//meta:operation PUT /repos/{owner}/{repo}/dependabot/runner-settings
func (s *DependabotService) SetRunnerSettings(ctx context.Context, owner, repo string, body SetDependabotRunnerSettingsRequest) (*DependabotRunnerSettings, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/runner-settings", owner, repo)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, nil, err
	}

	var settings *DependabotRunnerSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}
