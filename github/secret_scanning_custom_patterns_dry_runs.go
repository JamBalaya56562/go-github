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
)

// SecretScanningCustomPatternToDryRun identifies a single custom pattern to dry run.
type SecretScanningCustomPatternToDryRun struct {
	// PatternID is the ID of the custom pattern to dry run.
	PatternID int64 `json:"pattern_id"`
	// CustomPatternVersion is used to confirm that the current version of the pattern is dry run.
	// It is the CustomPatternVersion of the SecretScanningCustomPattern.
	CustomPatternVersion *string `json:"custom_pattern_version"`
}

// StartCustomPatternsDryRunForRepoRequest represents a request to start a dry run of custom patterns in a repository.
type StartCustomPatternsDryRunForRepoRequest struct {
	// Patterns is the list of custom patterns to dry run. It must have between 1 and 100 patterns.
	Patterns []*SecretScanningCustomPatternToDryRun `json:"patterns"`
}

// StartCustomPatternsDryRunForOrgRequest represents a request to start a dry run of custom patterns in an organization.
type StartCustomPatternsDryRunForOrgRequest struct {
	// Patterns is the list of custom patterns to dry run. It must have between 1 and 100 patterns.
	Patterns []*SecretScanningCustomPatternToDryRun `json:"patterns"`
	// SelectedRepositoryIDs is the IDs of the repositories to dry run the patterns against.
	// It must have between 1 and 10 IDs. If it is nil, the dry run covers all repositories in the organization.
	SelectedRepositoryIDs []int64 `json:"selected_repository_ids,omitzero"`
}

// StartCustomPatternsDryRunForEnterpriseRequest represents a request to start a dry run of custom patterns in an enterprise.
type StartCustomPatternsDryRunForEnterpriseRequest struct {
	// Patterns is the list of custom patterns to dry run. It must have between 1 and 100 patterns.
	Patterns []*SecretScanningCustomPatternToDryRun `json:"patterns"`
	// SelectedRepositoryIDs is the IDs of the repositories to dry run the patterns against.
	// It must have between 1 and 10 IDs.
	SelectedRepositoryIDs []int64 `json:"selected_repository_ids"`
}

// StartCustomPatternsDryRunResponse represents the response to a request to start a dry run of custom patterns.
type StartCustomPatternsDryRunResponse struct {
	// DryRunID is the ID of the dry run that was started.
	DryRunID int64 `json:"dry_run_id"`
}

// CancelCustomPatternsDryRunResponse represents the response to a request to cancel a dry run of custom patterns.
type CancelCustomPatternsDryRunResponse struct {
	// DryRunID is the ID of the dry run that is being cancelled.
	DryRunID int64 `json:"dry_run_id"`
	// Status is the status of the dry run. It shows that the dry run is being stopped,
	// and it differs from "cancelled", which is the status after the dry run was stopped.
	Status string `json:"status"`
}

// SecretScanningCustomPatternsDryRun represents the status of a dry run of custom patterns.
type SecretScanningCustomPatternsDryRun struct {
	DryRunID int64 `json:"dry_run_id"`
	// Status is the overall status of the dry run. Possible values are:
	// "pending", "in_progress", "completed", "failed", "cancelled".
	Status string `json:"status"`
	// TotalRepos is the number of repositories being scanned by the dry run.
	TotalRepos int `json:"total_repos"`
	// StartedAt is the time the dry run started. It is nil if the dry run has not started.
	StartedAt *Timestamp `json:"started_at,omitempty"`
	// FinishedAt is the time the dry run finished. It is nil if the dry run has not finished.
	FinishedAt *Timestamp `json:"finished_at,omitempty"`
	// Patterns is the results for each custom pattern in the dry run. Deleted patterns are not included.
	Patterns []*SecretScanningCustomPatternDryRunResult `json:"patterns"`
}

// SecretScanningCustomPatternDryRunResult represents the result of a dry run for a single custom pattern.
type SecretScanningCustomPatternDryRunResult struct {
	// ID is the ID of the custom pattern.
	ID int64 `json:"id"`
	// Name is the current name of the custom pattern.
	Name string `json:"name"`
	// CustomPatternVersion is the version of the custom pattern.
	CustomPatternVersion *string `json:"custom_pattern_version,omitempty"`
	// Status is the status of the dry run for this pattern. Possible values are:
	// "pending", "in_progress", "completed", "failed", "cancelled".
	Status string `json:"status"`
	// MatchCount is the number of matches found so far.
	MatchCount int `json:"match_count"`
	// Reason is why the dry run for this pattern finished early. "result_cap_reached" means that
	// the match count reached the maximum that is recorded.
	Reason *string `json:"reason,omitempty"`
}

// StartCustomPatternsDryRunForRepo starts a dry run of one or more unpublished secret scanning custom patterns in a repository.
// If any pattern cannot be dry run, no dry run is started.
//
// GitHub API docs: https://docs.github.com/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#bulk-dry-run-repository-custom-patterns
//
//meta:operation POST /repos/{owner}/{repo}/secret-scanning/custom-patterns/dry-runs
func (s *SecretScanningService) StartCustomPatternsDryRunForRepo(ctx context.Context, owner, repo string, body StartCustomPatternsDryRunForRepoRequest) (*StartCustomPatternsDryRunResponse, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/secret-scanning/custom-patterns/dry-runs", owner, repo)
	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var result *StartCustomPatternsDryRunResponse
	resp, err := s.doAccepted(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetCustomPatternsDryRunForRepo gets the status of a dry run of secret scanning custom patterns in a repository.
//
// GitHub API docs: https://docs.github.com/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#get-bulk-dry-run-status-for-repository-custom-patterns
//
//meta:operation GET /repos/{owner}/{repo}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}
func (s *SecretScanningService) GetCustomPatternsDryRunForRepo(ctx context.Context, owner, repo string, dryRunID int64) (*SecretScanningCustomPatternsDryRun, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/secret-scanning/custom-patterns/dry-runs/%v", owner, repo, dryRunID)
	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var dryRun *SecretScanningCustomPatternsDryRun
	resp, err := s.client.Do(req, &dryRun)
	if err != nil {
		return nil, resp, err
	}

	return dryRun, resp, nil
}

// CancelCustomPatternsDryRunForRepo cancels a dry run of secret scanning custom patterns in a repository.
// The dry run is stopped in the background. Use GetCustomPatternsDryRunForRepo to check its status.
//
// GitHub API docs: https://docs.github.com/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#cancel-bulk-dry-run-for-repository-custom-patterns
//
//meta:operation DELETE /repos/{owner}/{repo}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}
func (s *SecretScanningService) CancelCustomPatternsDryRunForRepo(ctx context.Context, owner, repo string, dryRunID int64) (*CancelCustomPatternsDryRunResponse, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/secret-scanning/custom-patterns/dry-runs/%v", owner, repo, dryRunID)
	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var result *CancelCustomPatternsDryRunResponse
	resp, err := s.doAccepted(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// StartCustomPatternsDryRunForOrg starts a dry run of one or more unpublished secret scanning custom patterns in an organization.
// If any pattern cannot be dry run, no dry run is started.
//
// GitHub API docs: https://docs.github.com/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#bulk-dry-run-organization-custom-patterns
//
//meta:operation POST /orgs/{org}/secret-scanning/custom-patterns/dry-runs
func (s *SecretScanningService) StartCustomPatternsDryRunForOrg(ctx context.Context, org string, body StartCustomPatternsDryRunForOrgRequest) (*StartCustomPatternsDryRunResponse, *Response, error) {
	u := fmt.Sprintf("orgs/%v/secret-scanning/custom-patterns/dry-runs", org)
	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var result *StartCustomPatternsDryRunResponse
	resp, err := s.doAccepted(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetCustomPatternsDryRunForOrg gets the status of a dry run of secret scanning custom patterns in an organization.
//
// GitHub API docs: https://docs.github.com/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#get-bulk-dry-run-status-for-organization-custom-patterns
//
//meta:operation GET /orgs/{org}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}
func (s *SecretScanningService) GetCustomPatternsDryRunForOrg(ctx context.Context, org string, dryRunID int64) (*SecretScanningCustomPatternsDryRun, *Response, error) {
	u := fmt.Sprintf("orgs/%v/secret-scanning/custom-patterns/dry-runs/%v", org, dryRunID)
	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var dryRun *SecretScanningCustomPatternsDryRun
	resp, err := s.client.Do(req, &dryRun)
	if err != nil {
		return nil, resp, err
	}

	return dryRun, resp, nil
}

// CancelCustomPatternsDryRunForOrg cancels a dry run of secret scanning custom patterns in an organization.
// The dry run is stopped in the background. Use GetCustomPatternsDryRunForOrg to check its status.
//
// GitHub API docs: https://docs.github.com/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#cancel-bulk-dry-run-for-organization-custom-patterns
//
//meta:operation DELETE /orgs/{org}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}
func (s *SecretScanningService) CancelCustomPatternsDryRunForOrg(ctx context.Context, org string, dryRunID int64) (*CancelCustomPatternsDryRunResponse, *Response, error) {
	u := fmt.Sprintf("orgs/%v/secret-scanning/custom-patterns/dry-runs/%v", org, dryRunID)
	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var result *CancelCustomPatternsDryRunResponse
	resp, err := s.doAccepted(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// StartCustomPatternsDryRunForEnterprise starts a dry run of one or more unpublished secret scanning custom patterns in an enterprise.
// If any pattern cannot be dry run, no dry run is started.
//
// Selected repositories that are not eligible are ignored. At least one of them must be eligible.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#bulk-dry-run-enterprise-custom-patterns
//
//meta:operation POST /enterprises/{enterprise}/secret-scanning/custom-patterns/dry-runs
func (s *SecretScanningService) StartCustomPatternsDryRunForEnterprise(ctx context.Context, enterprise string, body StartCustomPatternsDryRunForEnterpriseRequest) (*StartCustomPatternsDryRunResponse, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/secret-scanning/custom-patterns/dry-runs", enterprise)
	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var result *StartCustomPatternsDryRunResponse
	resp, err := s.doAccepted(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// GetCustomPatternsDryRunForEnterprise gets the status of a dry run of secret scanning custom patterns in an enterprise.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#get-bulk-dry-run-status-for-enterprise-custom-patterns
//
//meta:operation GET /enterprises/{enterprise}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}
func (s *SecretScanningService) GetCustomPatternsDryRunForEnterprise(ctx context.Context, enterprise string, dryRunID int64) (*SecretScanningCustomPatternsDryRun, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/secret-scanning/custom-patterns/dry-runs/%v", enterprise, dryRunID)
	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var dryRun *SecretScanningCustomPatternsDryRun
	resp, err := s.client.Do(req, &dryRun)
	if err != nil {
		return nil, resp, err
	}

	return dryRun, resp, nil
}

// CancelCustomPatternsDryRunForEnterprise cancels a dry run of secret scanning custom patterns in an enterprise.
// The dry run is stopped in the background. Use GetCustomPatternsDryRunForEnterprise to check its status.
//
// GitHub API docs: https://docs.github.com/enterprise-cloud@latest/rest/secret-scanning/custom-patterns?apiVersion=2022-11-28#cancel-bulk-dry-run-for-enterprise-custom-patterns
//
//meta:operation DELETE /enterprises/{enterprise}/secret-scanning/custom-patterns/dry-runs/{dry_run_id}
func (s *SecretScanningService) CancelCustomPatternsDryRunForEnterprise(ctx context.Context, enterprise string, dryRunID int64) (*CancelCustomPatternsDryRunResponse, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/secret-scanning/custom-patterns/dry-runs/%v", enterprise, dryRunID)
	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var result *CancelCustomPatternsDryRunResponse
	resp, err := s.doAccepted(req, &result)
	if err != nil {
		return nil, resp, err
	}

	return result, resp, nil
}

// doAccepted sends req and decodes the body of a 202 Accepted response into v.
func (s *SecretScanningService) doAccepted(req *http.Request, v any) (*Response, error) {
	resp, err := s.client.Do(req, v)
	if acceptedError, ok := errors.AsType[*AcceptedError](err); ok {
		err = json.Unmarshal(acceptedError.Raw, v)
	}
	return resp, err
}
