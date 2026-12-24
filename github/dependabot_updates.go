// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// DependabotUpdateJob represents a Dependabot version update job.
type DependabotUpdateJob struct {
	JobID int64 `json:"job_id"`
	// UpdateConfigID is the ID of the dependabot.yml entry the job ran.
	UpdateConfigID int64 `json:"update_config_id"`
	// Status is the status of the job. Possible values are: "queued", "in_progress", "completed",
	// "completed_with_errors", "failed", "cancelled".
	Status string `json:"status"`
	// FinishedAt is the time the job finished. It is nil if the job has not finished.
	FinishedAt *Timestamp `json:"finished_at,omitempty"`
	// Trigger is what started the job. Possible values are: "api", "schedule", "button", "config_change", "unknown".
	Trigger string `json:"trigger"`
	// PackageEcosystem is the package-ecosystem of the dependabot.yml entry, for example "npm".
	PackageEcosystem *string `json:"package_ecosystem,omitempty"`
	// Directories is the directories the job checked.
	Directories []string `json:"directories"`
	// TargetBranch is the branch the job checked.
	TargetBranch string `json:"target_branch"`
	// MultiEcosystemGroup is the name of the multi-ecosystem group, if the job ran as part of a group run.
	MultiEcosystemGroup *string `json:"multi_ecosystem_group,omitempty"`
	// PullRequests is the numbers of the pull requests the job published.
	PullRequests []int `json:"pull_requests"`
	// Errors is the errors the job reported.
	Errors  []*DependabotUpdateJobError `json:"errors"`
	HTMLURL string                      `json:"html_url"`
}

// DependabotUpdateJobError represents an error reported by a Dependabot version update job.
type DependabotUpdateJobError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// DependabotMultiEcosystemGroupUpdate represents the Dependabot version update jobs for a multi-ecosystem group.
type DependabotMultiEcosystemGroupUpdate struct {
	// MultiEcosystemGroup is the name of the multi-ecosystem group.
	MultiEcosystemGroup string `json:"multi_ecosystem_group"`
	// Jobs has one job per member of the group.
	Jobs []*DependabotUpdateJob `json:"jobs"`
}

// TriggerDependabotUpdateRequest represents a request to start a Dependabot version update for one dependabot.yml entry.
type TriggerDependabotUpdateRequest struct {
	// PackageEcosystem is the package-ecosystem of the entry, for example "npm" or "github-actions".
	PackageEcosystem string `json:"package_ecosystem"`
	// Directory is a directory the entry covers. Use "/" for the repository root.
	Directory string `json:"directory"`
	// TargetBranch is the target-branch of the entry. It defaults to the default branch of the repository.
	TargetBranch *string `json:"target_branch,omitempty"`
}

// TriggerUpdate starts a Dependabot version update for one dependabot.yml entry.
//
// If the latest job of the entry is unfinished or started in the last minute, GitHub returns that job instead of
// starting a new one. The status code of the response is 201 if a new job was started, 202 if the returned job is
// unfinished, and 200 if it has finished. This method returns the job without an error in all of these cases.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/updates?apiVersion=2022-11-28#trigger-a-dependabot-version-update
//
//meta:operation POST /repos/{owner}/{repo}/dependabot/updates
func (s *DependabotService) TriggerUpdate(ctx context.Context, owner, repo string, body TriggerDependabotUpdateRequest) (*DependabotUpdateJob, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/updates", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var job *DependabotUpdateJob
	resp, err := s.doTrigger(req, &job)
	if err != nil {
		return nil, resp, err
	}

	return job, resp, nil
}

// TriggerMultiEcosystemGroupUpdate starts Dependabot version updates for every member of a multi-ecosystem group
// in dependabot.yml.
//
// If the latest jobs of the group are unfinished or started in the last minute, GitHub returns those jobs instead of
// starting new ones. The status code of the response is 201 if new jobs were started, 202 if any of the returned jobs
// is unfinished, and 200 if all of them have finished. This method returns the jobs without an error in all of these cases.
//
// Note: the group name is URL path escaped for you. See: https://pkg.go.dev/net/url#PathEscape .
//
// GitHub API docs: https://docs.github.com/rest/dependabot/updates?apiVersion=2022-11-28#trigger-dependabot-version-updates-for-a-multi-ecosystem-group
//
//meta:operation POST /repos/{owner}/{repo}/dependabot/updates/multi-ecosystem-groups/{group_name}
func (s *DependabotService) TriggerMultiEcosystemGroupUpdate(ctx context.Context, owner, repo, groupName string) (*DependabotMultiEcosystemGroupUpdate, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/updates/multi-ecosystem-groups/%v", owner, repo, url.PathEscape(groupName))

	req, err := s.client.NewRequest(ctx, "POST", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var update *DependabotMultiEcosystemGroupUpdate
	resp, err := s.doTrigger(req, &update)
	if err != nil {
		return nil, resp, err
	}

	return update, resp, nil
}

// GetUpdateJob gets a Dependabot version update job.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/updates?apiVersion=2022-11-28#get-a-dependabot-version-update-job
//
//meta:operation GET /repos/{owner}/{repo}/dependabot/updates/{update_job_id}
func (s *DependabotService) GetUpdateJob(ctx context.Context, owner, repo string, updateJobID int64) (*DependabotUpdateJob, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/dependabot/updates/%v", owner, repo, updateJobID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var job *DependabotUpdateJob
	resp, err := s.client.Do(req, &job)
	if err != nil {
		return nil, resp, err
	}

	return job, resp, nil
}

// doTrigger sends req and decodes the response body into v, including the body of a 202 Accepted response.
func (s *DependabotService) doTrigger(req *http.Request, v any) (*Response, error) {
	resp, err := s.client.Do(req, v)
	if acceptedError, ok := errors.AsType[*AcceptedError](err); ok {
		err = json.Unmarshal(acceptedError.Raw, v)
	}
	return resp, err
}
