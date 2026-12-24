// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// CopilotEnterpriseCodeReviewPolicy represents the Copilot code review policy that is configured for an enterprise.
type CopilotEnterpriseCodeReviewPolicy struct {
	// PolicyState is the configured policy. It is nil if the enterprise has not configured a policy. Possible values are:
	// "enabled_for_all_organizations", "disabled_for_all_organizations", "configured_by_organization_admins".
	PolicyState *string `json:"policy_state,omitempty"`
}

// SetCopilotEnterpriseCodeReviewPolicyRequest represents a request to set the Copilot code review policy for an enterprise.
type SetCopilotEnterpriseCodeReviewPolicyRequest struct {
	// PolicyState is the policy to set. Possible values are:
	// "enabled_for_all_organizations", "disabled_for_all_organizations", "configured_by_organization_admins".
	PolicyState string `json:"policy_state"`
}

// CopilotOrganizationCodeReviewPolicy represents the Copilot code review policy for an organization.
type CopilotOrganizationCodeReviewPolicy struct {
	// ConfiguredState is the policy stored for the organization. It is nil if the organization has not configured
	// a policy. Possible values are: "enabled", "disabled".
	ConfiguredState *string `json:"configured_state,omitempty"`
	// EffectiveState is the policy that applies to the organization after the enterprise policy is considered.
	// Possible values are: "enabled", "disabled".
	EffectiveState string `json:"effective_state"`
	// Editable reports whether organization administrators can update the policy.
	Editable bool `json:"editable"`
	// ManagedBy is who controls the policy. Possible values are: "enterprise", "organization".
	ManagedBy string `json:"managed_by"`
}

// SetCopilotOrganizationCodeReviewPolicyRequest represents a request to set the Copilot code review policy for an organization.
type SetCopilotOrganizationCodeReviewPolicyRequest struct {
	// State is the policy to set. Possible values are: "enabled", "disabled".
	State string `json:"state"`
}

// CopilotCodeReviewRunner represents the runner configuration that Copilot code review uses for an organization.
type CopilotCodeReviewRunner struct {
	// RunnerType is the type of the runner. Possible values are: "standard", "labeled".
	RunnerType string `json:"runner_type"`
	// RunnerLabels is the runner labels used for a labeled runner.
	RunnerLabels []string `json:"runner_labels"`
	// RunnerGroupName is the runner group used for a labeled runner. It is nil when none is set.
	RunnerGroupName *string `json:"runner_group_name,omitempty"`
	// AllowRepositoryCustomization reports whether repositories can use their own runner configuration.
	AllowRepositoryCustomization bool `json:"allow_repository_customization"`
	// ConfiguredBy is which configuration the values come from. Possible values are: "code_review", "coding_agent".
	// "coding_agent" means that the values are inherited from the Copilot coding agent of the organization.
	ConfiguredBy string `json:"configured_by"`
}

// SetCopilotCodeReviewRunnerRequest represents a request to set the runner configuration that Copilot code review
// uses for an organization.
type SetCopilotCodeReviewRunnerRequest struct {
	// RunnerType is the type of the runner. Possible values are: "standard", "labeled".
	// "labeled" requires RunnerLabels or RunnerGroupName, and "standard" does not accept them.
	RunnerType      string   `json:"runner_type"`
	RunnerLabels    []string `json:"runner_labels,omitzero"`
	RunnerGroupName *string  `json:"runner_group_name,omitempty"`
	// AllowRepositoryCustomization specifies whether repositories can use their own runner configuration.
	// If it is nil, the current value is kept.
	AllowRepositoryCustomization *bool `json:"allow_repository_customization,omitempty"`
}

// CopilotOrganizationCodeReviewSettings represents the Copilot code review settings for an organization.
type CopilotOrganizationCodeReviewSettings struct {
	// DefaultReviewEffort is the review effort for repositories that do not choose their own.
	DefaultReviewEffort *CopilotOrganizationReviewEffort `json:"default_review_effort"`
	// AvailableReviewEfforts is the review efforts that can currently be set for the organization.
	AvailableReviewEfforts []string `json:"available_review_efforts"`
}

// CopilotOrganizationReviewEffort represents the default review effort of Copilot code review for an organization.
type CopilotOrganizationReviewEffort struct {
	// Configured is the review effort stored for the organization. It is nil if the organization inherits the default,
	// or has stored a value that is not currently available.
	Configured *string `json:"configured,omitempty"`
	// Effective is the review effort that repositories without their own setting use.
	Effective string `json:"effective"`
	// GithubDefault is the review effort that the organization inherits when it does not configure one.
	GithubDefault string `json:"github_default"`
	// Editable reports whether organization administrators can update the setting.
	Editable bool `json:"editable"`
	// ManagedBy is who controls the setting. Possible values are: "enterprise", "organization".
	ManagedBy string `json:"managed_by"`
}

// UpdateCopilotOrganizationCodeReviewSettingsRequest represents a request to update the Copilot code review settings
// for an organization. Settings that are nil are not changed.
type UpdateCopilotOrganizationCodeReviewSettingsRequest struct {
	// DefaultReviewEffort is one of the AvailableReviewEfforts of the settings.
	// Use "inherit" to clear the value of the organization.
	DefaultReviewEffort *string `json:"default_review_effort,omitempty"`
}

// CopilotRepositoryCodeReviewSettings represents the Copilot code review settings for a repository.
type CopilotRepositoryCodeReviewSettings struct {
	ReviewEffort *CopilotRepositoryReviewEffort `json:"review_effort"`
	// AvailableReviewEfforts is the review efforts that can currently be set for the repository.
	AvailableReviewEfforts []string `json:"available_review_efforts"`
	// SeverityFilter is the severities of the comments that are left out. Possible values are:
	// "no_filter", "low", "low_and_medium".
	SeverityFilter string `json:"severity_filter"`
	// CustomInstructionsEnabled reports whether reviews use the custom instructions of the repository.
	CustomInstructionsEnabled bool `json:"custom_instructions_enabled"`
	// MCPEnabled reports whether reviews can use MCP servers.
	MCPEnabled bool `json:"mcp_enabled"`
	// CrossRepoContextEnabled reports whether reviews can use public repository search.
	CrossRepoContextEnabled bool `json:"cross_repo_context_enabled"`
}

// CopilotRepositoryReviewEffort represents the review effort of Copilot code review for a repository.
type CopilotRepositoryReviewEffort struct {
	// Configured is the review effort stored for the repository. It is nil if the repository inherits the default,
	// or has stored a value that is not currently available.
	Configured *string `json:"configured,omitempty"`
	// Effective is the review effort that reviews use when the requester and the pull request do not choose one.
	Effective string `json:"effective"`
}

// UpdateCopilotRepositoryCodeReviewSettingsRequest represents a request to update the Copilot code review settings
// for a repository. Settings that are nil are not changed.
type UpdateCopilotRepositoryCodeReviewSettingsRequest struct {
	// ReviewEffort is one of the AvailableReviewEfforts of the settings.
	// Use "inherit" to clear the value of the repository.
	ReviewEffort *string `json:"review_effort,omitempty"`
	// SeverityFilter is the severities of the comments to leave out. Possible values are:
	// "no_filter", "low", "low_and_medium".
	SeverityFilter            *string `json:"severity_filter,omitempty"`
	CustomInstructionsEnabled *bool   `json:"custom_instructions_enabled,omitempty"`
	MCPEnabled                *bool   `json:"mcp_enabled,omitempty"`
	CrossRepoContextEnabled   *bool   `json:"cross_repo_context_enabled,omitempty"`
}

// GetEnterpriseCodeReviewPolicy gets the Copilot code review policy that is configured for an enterprise.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#get-the-copilot-code-review-policy-for-an-enterprise
//
//meta:operation GET /enterprises/{enterprise}/copilot/policies/code-review
func (s *CopilotService) GetEnterpriseCodeReviewPolicy(ctx context.Context, enterprise string) (*CopilotEnterpriseCodeReviewPolicy, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/copilot/policies/code-review", enterprise)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var policy *CopilotEnterpriseCodeReviewPolicy
	resp, err := s.client.Do(req, &policy)
	if err != nil {
		return nil, resp, err
	}

	return policy, resp, nil
}

// SetEnterpriseCodeReviewPolicy sets the Copilot code review policy for an enterprise.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#set-the-copilot-code-review-policy-for-an-enterprise
//
//meta:operation PUT /enterprises/{enterprise}/copilot/policies/code-review
func (s *CopilotService) SetEnterpriseCodeReviewPolicy(ctx context.Context, enterprise string, body SetCopilotEnterpriseCodeReviewPolicyRequest) (*Response, error) {
	u := fmt.Sprintf("enterprises/%v/copilot/policies/code-review", enterprise)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// GetOrganizationCodeReviewPolicy gets the configured and effective Copilot code review policy for an organization.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#get-the-copilot-code-review-policy-for-an-organization
//
//meta:operation GET /orgs/{org}/copilot/policies/code-review
func (s *CopilotService) GetOrganizationCodeReviewPolicy(ctx context.Context, org string) (*CopilotOrganizationCodeReviewPolicy, *Response, error) {
	u := fmt.Sprintf("orgs/%v/copilot/policies/code-review", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var policy *CopilotOrganizationCodeReviewPolicy
	resp, err := s.client.Do(req, &policy)
	if err != nil {
		return nil, resp, err
	}

	return policy, resp, nil
}

// SetOrganizationCodeReviewPolicy sets the Copilot code review policy for an organization.
// If the enterprise manages the policy, GitHub responds with 409 Conflict.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#set-the-copilot-code-review-policy-for-an-organization
//
//meta:operation PUT /orgs/{org}/copilot/policies/code-review
func (s *CopilotService) SetOrganizationCodeReviewPolicy(ctx context.Context, org string, body SetCopilotOrganizationCodeReviewPolicyRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/copilot/policies/code-review", org)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// GetOrganizationCodeReviewRunner gets the runner configuration that Copilot code review uses for an organization.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#get-the-copilot-code-review-runner-configuration-for-an-organization
//
//meta:operation GET /orgs/{org}/copilot/code-review/runner
func (s *CopilotService) GetOrganizationCodeReviewRunner(ctx context.Context, org string) (*CopilotCodeReviewRunner, *Response, error) {
	u := fmt.Sprintf("orgs/%v/copilot/code-review/runner", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var runner *CopilotCodeReviewRunner
	resp, err := s.client.Do(req, &runner)
	if err != nil {
		return nil, resp, err
	}

	return runner, resp, nil
}

// SetOrganizationCodeReviewRunner sets the runner configuration that Copilot code review uses for an organization.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#set-the-copilot-code-review-runner-configuration-for-an-organization
//
//meta:operation PUT /orgs/{org}/copilot/code-review/runner
func (s *CopilotService) SetOrganizationCodeReviewRunner(ctx context.Context, org string, body SetCopilotCodeReviewRunnerRequest) (*CopilotCodeReviewRunner, *Response, error) {
	u := fmt.Sprintf("orgs/%v/copilot/code-review/runner", org)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, nil, err
	}

	var runner *CopilotCodeReviewRunner
	resp, err := s.client.Do(req, &runner)
	if err != nil {
		return nil, resp, err
	}

	return runner, resp, nil
}

// GetOrganizationCodeReviewSettings gets the Copilot code review settings for an organization.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#get-copilot-code-review-settings-for-an-organization
//
//meta:operation GET /orgs/{org}/copilot/code-review/settings
func (s *CopilotService) GetOrganizationCodeReviewSettings(ctx context.Context, org string) (*CopilotOrganizationCodeReviewSettings, *Response, error) {
	u := fmt.Sprintf("orgs/%v/copilot/code-review/settings", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var settings *CopilotOrganizationCodeReviewSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}

// UpdateOrganizationCodeReviewSettings updates the Copilot code review settings for an organization.
// If the organization cannot change a setting, GitHub responds with 409 Conflict.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#update-copilot-code-review-settings-for-an-organization
//
//meta:operation PATCH /orgs/{org}/copilot/code-review/settings
func (s *CopilotService) UpdateOrganizationCodeReviewSettings(ctx context.Context, org string, body UpdateCopilotOrganizationCodeReviewSettingsRequest) (*CopilotOrganizationCodeReviewSettings, *Response, error) {
	u := fmt.Sprintf("orgs/%v/copilot/code-review/settings", org)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var settings *CopilotOrganizationCodeReviewSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}

// GetRepositoryCodeReviewSettings gets the Copilot code review settings for a repository.
// These settings tune reviews. They do not enable Copilot code review.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#get-copilot-code-review-settings-for-a-repository
//
//meta:operation GET /repos/{owner}/{repo}/copilot/code-review/settings
func (s *CopilotService) GetRepositoryCodeReviewSettings(ctx context.Context, owner, repo string) (*CopilotRepositoryCodeReviewSettings, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/copilot/code-review/settings", owner, repo)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var settings *CopilotRepositoryCodeReviewSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}

// UpdateRepositoryCodeReviewSettings updates the Copilot code review settings for a repository.
// These settings tune reviews. They do not enable Copilot code review.
//
// GitHub API docs: https://docs.github.com/rest/copilot/copilot-code-review?apiVersion=2022-11-28#update-copilot-code-review-settings-for-a-repository
//
//meta:operation PATCH /repos/{owner}/{repo}/copilot/code-review/settings
func (s *CopilotService) UpdateRepositoryCodeReviewSettings(ctx context.Context, owner, repo string, body UpdateCopilotRepositoryCodeReviewSettingsRequest) (*CopilotRepositoryCodeReviewSettings, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/copilot/code-review/settings", owner, repo)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var settings *CopilotRepositoryCodeReviewSettings
	resp, err := s.client.Do(req, &settings)
	if err != nil {
		return nil, resp, err
	}

	return settings, resp, nil
}
