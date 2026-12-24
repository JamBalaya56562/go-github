// Copyright 2023 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// SecurityAdvisoriesService handles communication with the security advisories
// related methods of the GitHub API.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories?apiVersion=2022-11-28
type SecurityAdvisoriesService service

// SecurityAdvisorySubmission represents the Security Advisory Submission.
type SecurityAdvisorySubmission struct {
	// Accepted represents whether a private vulnerability report was accepted by the repository's administrators.
	Accepted *bool `json:"accepted,omitempty"`
}

// RepoAdvisoryCredit represents the credit object for a repository Security Advisory.
type RepoAdvisoryCredit struct {
	Login *string `json:"login,omitempty"`
	Type  *string `json:"type,omitempty"`
}

// RepoAdvisoryCreditDetailed represents a credit given to a user for a repository Security Advisory.
type RepoAdvisoryCreditDetailed struct {
	User  *User   `json:"user,omitempty"`
	Type  *string `json:"type,omitempty"`
	State *string `json:"state,omitempty"`
}

// ListRepositorySecurityAdvisoriesOptions specifies the optional parameters to list the repository security advisories.
type ListRepositorySecurityAdvisoriesOptions struct {
	ListCursorOptions

	// Direction in which to sort advisories. Possible values are: asc, desc.
	// Default is "asc".
	Direction string `url:"direction,omitempty"`

	// Sort specifies how to sort advisories. Possible values are: created, updated,
	// and published. Default value is "created".
	Sort string `url:"sort,omitempty"`

	// State filters advisories based on their state. Possible values are: triage, draft, published, closed.
	State string `url:"state,omitempty"`
}

// ListGlobalSecurityAdvisoriesOptions specifies the optional parameters to list the global security advisories.
type ListGlobalSecurityAdvisoriesOptions struct {
	ListCursorOptions

	// If specified, only advisories with this GHSA (GitHub Security Advisory) identifier will be returned.
	GHSAID *string `url:"ghsa_id,omitempty"`

	// If specified, only advisories of this type will be returned.
	// By default, a request with no other parameters defined will only return reviewed advisories that are not malware.
	// Default: reviewed
	// Can be one of: reviewed, malware, unreviewed
	Type *string `url:"type,omitempty"`

	// If specified, only advisories with this CVE (Common Vulnerabilities and Exposures) identifier will be returned.
	CVEID *string `url:"cve_id,omitempty"`

	// If specified, only advisories for these ecosystems will be returned.
	// Can be one of: actions, composer, erlang, go, maven, npm, nuget, other, pip, pub, rubygems, rust
	Ecosystem *string `url:"ecosystem,omitempty"`

	// If specified, only advisories with these severities will be returned.
	// Can be one of: unknown, low, medium, high, critical
	Severity *string `url:"severity,omitempty"`

	// If specified, only advisories with these Common Weakness Enumerations (CWEs) will be returned.
	// Example: cwes=79,284,22 or cwes[]=79&cwes[]=284&cwes[]=22
	CWEs []string `url:"cwes,omitempty"`

	// Whether to only return advisories that have been withdrawn.
	IsWithdrawn *bool `url:"is_withdrawn,omitempty"`

	// If specified, only return advisories that affect any of package or package@version.
	// A maximum of 1000 packages can be specified. If the query parameter causes
	// the URL to exceed the maximum URL length supported by your client, you must specify fewer packages.
	// Example: affects=package1,package2@1.0.0,package3@^2.0.0 or affects[]=package1&affects[]=package2@1.0.0
	Affects *string `url:"affects,omitempty"`

	// If specified, only return advisories that were published on a date or date range.
	Published *string `url:"published,omitempty"`

	// If specified, only return advisories that were updated on a date or date range.
	Updated *string `url:"updated,omitempty"`

	// If specified, only show advisories that were updated or published on a date or date range.
	Modified *string `url:"modified,omitempty"`
}

// GlobalSecurityAdvisory represents the global security advisory object response.
type GlobalSecurityAdvisory struct {
	SecurityAdvisory
	ID                    *int64                         `json:"id,omitempty"`
	RepositoryAdvisoryURL *string                        `json:"repository_advisory_url,omitempty"`
	Type                  *string                        `json:"type,omitempty"`
	SourceCodeLocation    *string                        `json:"source_code_location,omitempty"`
	References            []string                       `json:"references,omitempty"`
	Vulnerabilities       []*GlobalSecurityVulnerability `json:"vulnerabilities,omitempty"`
	GithubReviewedAt      *Timestamp                     `json:"github_reviewed_at,omitempty"`
	NVDPublishedAt        *Timestamp                     `json:"nvd_published_at,omitempty"`
	Credits               []*Credit                      `json:"credits,omitempty"`
}

// GlobalSecurityVulnerability represents a vulnerability for a global security advisory.
type GlobalSecurityVulnerability struct {
	Package                *VulnerabilityPackage `json:"package,omitempty"`
	FirstPatchedVersion    *string               `json:"first_patched_version,omitempty"`
	VulnerableVersionRange *string               `json:"vulnerable_version_range,omitempty"`
	VulnerableFunctions    []string              `json:"vulnerable_functions,omitempty"`
}

// Credit represents the credit object for a global security advisory.
type Credit struct {
	User *User   `json:"user,omitempty"`
	Type *string `json:"type,omitempty"`
}

// RepoAdvisoryPackageRequest represents the affected package of a [RepoAdvisoryVulnerabilityRequest].
type RepoAdvisoryPackageRequest struct {
	// Ecosystem is the package's language or package management ecosystem.
	// Possible values are: rubygems, npm, pip, maven, nuget, composer, go, rust, erlang, actions, pub, other, swift.
	Ecosystem string `json:"ecosystem"`
	// Name is the unique package name within its ecosystem.
	Name *string `json:"name,omitempty"`
}

// RepoAdvisoryVulnerabilityRequest represents a product affected by the vulnerability
// in a request to create, update or report a repository security advisory.
type RepoAdvisoryVulnerabilityRequest struct {
	Package RepoAdvisoryPackageRequest `json:"package"`
	// VulnerableVersionRange is the range of the package versions affected by the vulnerability.
	VulnerableVersionRange *string `json:"vulnerable_version_range,omitempty"`
	// PatchedVersions is the package version(s) that resolve the vulnerability.
	PatchedVersions *string `json:"patched_versions,omitempty"`
	// VulnerableFunctions are the functions in the package that are affected.
	VulnerableFunctions []string `json:"vulnerable_functions,omitzero"`
}

// RepoAdvisoryCreditRequest represents a user receiving credit
// in a request to create or update a repository security advisory.
type RepoAdvisoryCreditRequest struct {
	Login string `json:"login"`
	// Type is the type of credit the user is receiving. Possible values are: analyst, finder, reporter,
	// coordinator, remediation_developer, remediation_reviewer, remediation_verifier, tool, sponsor, other.
	Type string `json:"type"`
}

// CreateRepositorySecurityAdvisoryRequest represents a request to create a repository security advisory.
type CreateRepositorySecurityAdvisoryRequest struct {
	Summary         string                              `json:"summary"`
	Description     string                              `json:"description"`
	Vulnerabilities []*RepoAdvisoryVulnerabilityRequest `json:"vulnerabilities"`
	CVEID           *string                             `json:"cve_id,omitempty"`
	CWEIDs          []string                            `json:"cwe_ids,omitzero"`
	Credits         []*RepoAdvisoryCreditRequest        `json:"credits,omitzero"`
	// Severity is the severity of the advisory. Possible values are: critical, high, medium, low.
	// You must choose between setting this field or CVSSVectorString.
	Severity *string `json:"severity,omitempty"`
	// CVSSVectorString is the CVSS vector that calculates the severity of the advisory.
	// You must choose between setting this field or Severity.
	CVSSVectorString *string `json:"cvss_vector_string,omitempty"`
	// StartPrivateFork is whether to create a temporary private fork of the repository to collaborate on a fix.
	StartPrivateFork *bool `json:"start_private_fork,omitempty"`
}

// UpdateRepositorySecurityAdvisoryRequest represents a request to update a repository security advisory.
type UpdateRepositorySecurityAdvisoryRequest struct {
	Summary         *string                             `json:"summary,omitempty"`
	Description     *string                             `json:"description,omitempty"`
	Vulnerabilities []*RepoAdvisoryVulnerabilityRequest `json:"vulnerabilities,omitzero"`
	CVEID           *string                             `json:"cve_id,omitempty"`
	CWEIDs          []string                            `json:"cwe_ids,omitzero"`
	Credits         []*RepoAdvisoryCreditRequest        `json:"credits,omitzero"`
	// Severity is the severity of the advisory. Possible values are: critical, high, medium, low.
	// You must choose between setting this field or CVSSVectorString.
	Severity *string `json:"severity,omitempty"`
	// CVSSVectorString is the CVSS vector that calculates the severity of the advisory.
	// You must choose between setting this field or Severity.
	CVSSVectorString *string `json:"cvss_vector_string,omitempty"`
	// State is the state of the advisory. Possible values are: published, closed, draft.
	State *string `json:"state,omitempty"`
	// CollaboratingUsers are the usernames that have write access to the advisory.
	CollaboratingUsers []string `json:"collaborating_users,omitzero"`
	// CollaboratingTeams are the team slugs that have write access to the advisory.
	CollaboratingTeams []string `json:"collaborating_teams,omitzero"`
}

// CreatePrivateVulnerabilityReportRequest represents a request to privately report a security vulnerability.
type CreatePrivateVulnerabilityReportRequest struct {
	Summary         string                              `json:"summary"`
	Description     string                              `json:"description"`
	Vulnerabilities []*RepoAdvisoryVulnerabilityRequest `json:"vulnerabilities,omitzero"`
	CWEIDs          []string                            `json:"cwe_ids,omitzero"`
	// Severity is the severity of the advisory. Possible values are: critical, high, medium, low.
	// You must choose between setting this field or CVSSVectorString.
	Severity *string `json:"severity,omitempty"`
	// CVSSVectorString is the CVSS vector that calculates the severity of the advisory.
	// You must choose between setting this field or Severity.
	CVSSVectorString *string `json:"cvss_vector_string,omitempty"`
	// StartPrivateFork is whether to create a temporary private fork of the repository to collaborate on a fix.
	// It is ignored if you are not permitted to create one.
	StartPrivateFork *bool `json:"start_private_fork,omitempty"`
}

// RepoAdvisoryComment represents a comment on a repository security advisory.
type RepoAdvisoryComment struct {
	ID          int64     `json:"id"`
	NodeID      string    `json:"node_id"`
	URL         string    `json:"url"`
	HTMLURL     string    `json:"html_url"`
	AdvisoryURL string    `json:"advisory_url"`
	Body        string    `json:"body"`
	User        *User     `json:"user,omitempty"`
	CreatedAt   Timestamp `json:"created_at"`
	UpdatedAt   Timestamp `json:"updated_at"`
	// AuthorAssociation is the comment author's relationship to the repository.
	// Possible values are: COLLABORATOR, CONTRIBUTOR, FIRST_TIMER, FIRST_TIME_CONTRIBUTOR, MANNEQUIN, MEMBER, NONE, OWNER.
	AuthorAssociation string `json:"author_association"`
}

// RepoAdvisoryCommentRequest represents a request to create or update a comment on a repository security advisory.
type RepoAdvisoryCommentRequest struct {
	Body string `json:"body"`
}

// ListRepositorySecurityAdvisoryCommentsOptions specifies the optional parameters to list the comments on a repository security advisory.
type ListRepositorySecurityAdvisoryCommentsOptions struct {
	// Since only shows comments that were last updated after the given time.
	Since *time.Time `url:"since,omitempty"`

	ListOptions
}

// RequestCVE requests a Common Vulnerabilities and Exposures (CVE) for a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#request-a-cve-for-a-repository-security-advisory
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/{ghsa_id}/cve
func (s *SecurityAdvisoriesService) RequestCVE(ctx context.Context, owner, repo, ghsaID string) (*Response, error) {
	url := fmt.Sprintf("repos/%v/%v/security-advisories/%v/cve", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "POST", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.client.Do(req, nil)
	if err != nil {
		if errors.As(err, new(*AcceptedError)) {
			return resp, nil
		}

		return resp, err
	}

	return resp, nil
}

// CreateTemporaryPrivateFork creates a temporary private fork to collaborate on fixing a security vulnerability in your repository.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#create-a-temporary-private-fork
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/{ghsa_id}/forks
func (s *SecurityAdvisoriesService) CreateTemporaryPrivateFork(ctx context.Context, owner, repo, ghsaID string) (*Repository, *Response, error) {
	url := fmt.Sprintf("repos/%v/%v/security-advisories/%v/forks", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "POST", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var fork *Repository
	resp, err := s.client.Do(req, &fork)
	if err != nil {
		if aerr, ok := errors.AsType[*AcceptedError](err); ok {
			if err := json.Unmarshal(aerr.Raw, &fork); err != nil {
				return fork, resp, err
			}

			return fork, resp, err
		}
		return nil, resp, err
	}

	return fork, resp, nil
}

// ListRepositorySecurityAdvisoriesForOrg lists the repository security advisories for an organization.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#list-repository-security-advisories-for-an-organization
//
//meta:operation GET /orgs/{org}/security-advisories
func (s *SecurityAdvisoriesService) ListRepositorySecurityAdvisoriesForOrg(ctx context.Context, org string, opts *ListRepositorySecurityAdvisoriesOptions) ([]*SecurityAdvisory, *Response, error) {
	url := fmt.Sprintf("orgs/%v/security-advisories", org)
	url, err := addOptions(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisories []*SecurityAdvisory
	resp, err := s.client.Do(req, &advisories)
	if err != nil {
		return nil, resp, err
	}

	return advisories, resp, nil
}

// ListRepositorySecurityAdvisories lists the security advisories in a repository.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#list-repository-security-advisories
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories
func (s *SecurityAdvisoriesService) ListRepositorySecurityAdvisories(ctx context.Context, owner, repo string, opts *ListRepositorySecurityAdvisoriesOptions) ([]*SecurityAdvisory, *Response, error) {
	url := fmt.Sprintf("repos/%v/%v/security-advisories", owner, repo)
	url, err := addOptions(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisories []*SecurityAdvisory
	resp, err := s.client.Do(req, &advisories)
	if err != nil {
		return nil, resp, err
	}

	return advisories, resp, nil
}

// ListGlobalSecurityAdvisories lists all global security advisories.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/global-advisories?apiVersion=2022-11-28#list-global-security-advisories
//
//meta:operation GET /advisories
func (s *SecurityAdvisoriesService) ListGlobalSecurityAdvisories(ctx context.Context, opts *ListGlobalSecurityAdvisoriesOptions) ([]*GlobalSecurityAdvisory, *Response, error) {
	url := "advisories"
	url, err := addOptions(url, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisories []*GlobalSecurityAdvisory
	resp, err := s.client.Do(req, &advisories)
	if err != nil {
		return nil, resp, err
	}

	return advisories, resp, nil
}

// GetGlobalSecurityAdvisories gets a global security advisory using its GitHub Security Advisory (GHSA) identifier.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/global-advisories?apiVersion=2022-11-28#get-a-global-security-advisory
//
//meta:operation GET /advisories/{ghsa_id}
func (s *SecurityAdvisoriesService) GetGlobalSecurityAdvisories(ctx context.Context, ghsaID string) (*GlobalSecurityAdvisory, *Response, error) {
	url := fmt.Sprintf("advisories/%v", ghsaID)
	req, err := s.client.NewRequest(ctx, "GET", url, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisory *GlobalSecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// CreateRepositorySecurityAdvisory creates a repository security advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#create-a-repository-security-advisory
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories
func (s *SecurityAdvisoriesService) CreateRepositorySecurityAdvisory(ctx context.Context, owner, repo string, body CreateRepositorySecurityAdvisoryRequest) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// CreatePrivateVulnerabilityReport privately reports a security vulnerability to the maintainers of the repository.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#privately-report-a-security-vulnerability
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/reports
func (s *SecurityAdvisoriesService) CreatePrivateVulnerabilityReport(ctx context.Context, owner, repo string, body CreatePrivateVulnerabilityReportRequest) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/reports", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// GetRepositorySecurityAdvisory gets a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#get-a-repository-security-advisory
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}
func (s *SecurityAdvisoriesService) GetRepositorySecurityAdvisory(ctx context.Context, owner, repo, ghsaID string) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// UpdateRepositorySecurityAdvisory updates a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#update-a-repository-security-advisory
//
//meta:operation PATCH /repos/{owner}/{repo}/security-advisories/{ghsa_id}
func (s *SecurityAdvisoriesService) UpdateRepositorySecurityAdvisory(ctx context.Context, owner, repo, ghsaID string, body UpdateRepositorySecurityAdvisoryRequest) (*SecurityAdvisory, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var advisory *SecurityAdvisory
	resp, err := s.client.Do(req, &advisory)
	if err != nil {
		return nil, resp, err
	}

	return advisory, resp, nil
}

// ListRepositorySecurityAdvisoryComments lists the comments on a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#list-repository-security-advisory-comments
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments
func (s *SecurityAdvisoriesService) ListRepositorySecurityAdvisoryComments(ctx context.Context, owner, repo, ghsaID string, opts *ListRepositorySecurityAdvisoryCommentsOptions) ([]*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments", owner, repo, ghsaID)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var comments []*RepoAdvisoryComment
	resp, err := s.client.Do(req, &comments)
	if err != nil {
		return nil, resp, err
	}

	return comments, resp, nil
}

// CreateRepositorySecurityAdvisoryComment creates a comment on a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#create-a-repository-advisory-comment
//
//meta:operation POST /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments
func (s *SecurityAdvisoriesService) CreateRepositorySecurityAdvisoryComment(ctx context.Context, owner, repo, ghsaID string, body RepoAdvisoryCommentRequest) (*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments", owner, repo, ghsaID)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var comment *RepoAdvisoryComment
	resp, err := s.client.Do(req, &comment)
	if err != nil {
		return nil, resp, err
	}

	return comment, resp, nil
}

// GetRepositorySecurityAdvisoryComment gets a comment on a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#get-a-repository-advisory-comment
//
//meta:operation GET /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments/{comment_id}
func (s *SecurityAdvisoriesService) GetRepositorySecurityAdvisoryComment(ctx context.Context, owner, repo, ghsaID string, commentID int64) (*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments/%v", owner, repo, ghsaID, commentID)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var comment *RepoAdvisoryComment
	resp, err := s.client.Do(req, &comment)
	if err != nil {
		return nil, resp, err
	}

	return comment, resp, nil
}

// UpdateRepositorySecurityAdvisoryComment updates a comment on a repository security advisory.
// The ghsaID is the GitHub Security Advisory identifier of the advisory.
//
// GitHub API docs: https://docs.github.com/rest/security-advisories/repository-advisories?apiVersion=2022-11-28#update-a-repository-advisory-comment
//
//meta:operation PATCH /repos/{owner}/{repo}/security-advisories/{ghsa_id}/comments/{comment_id}
func (s *SecurityAdvisoriesService) UpdateRepositorySecurityAdvisoryComment(ctx context.Context, owner, repo, ghsaID string, commentID int64, body RepoAdvisoryCommentRequest) (*RepoAdvisoryComment, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/security-advisories/%v/comments/%v", owner, repo, ghsaID, commentID)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var comment *RepoAdvisoryComment
	resp, err := s.client.Do(req, &comment)
	if err != nil {
		return nil, resp, err
	}

	return comment, resp, nil
}
