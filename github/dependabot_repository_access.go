// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// DependabotRepositoryAccess represents the repositories that Dependabot can access
// when updating dependencies in an organization or an enterprise.
type DependabotRepositoryAccess struct {
	// DefaultLevel is the default repository access level for Dependabot updates. Possible values are: public, internal.
	DefaultLevel           *string       `json:"default_level,omitempty"`
	AccessibleRepositories []*Repository `json:"accessible_repositories,omitempty"`
}

// UpdateDependabotRepositoryAccessRequest represents a request to update
// the list of repositories that Dependabot can access.
type UpdateDependabotRepositoryAccessRequest struct {
	RepositoryIDsToAdd    []int64 `json:"repository_ids_to_add,omitempty"`
	RepositoryIDsToRemove []int64 `json:"repository_ids_to_remove,omitempty"`
}

// SetDependabotDefaultRepositoryAccessLevelRequest represents a request to set
// the default repository access level for Dependabot.
type SetDependabotDefaultRepositoryAccessLevelRequest struct {
	// DefaultLevel is the default repository access level for Dependabot updates. Possible values are: public, internal.
	DefaultLevel string `json:"default_level"`
}

// ListOrgRepositoryAccess lists the repositories that Dependabot can access in an organization.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#lists-the-repositories-dependabot-can-access-in-an-organization
//
//meta:operation GET /orgs/{org}/dependabot/repository-access
func (s *DependabotService) ListOrgRepositoryAccess(ctx context.Context, org string, opts *ListOptions) (*DependabotRepositoryAccess, *Response, error) {
	u := fmt.Sprintf("orgs/%v/dependabot/repository-access", org)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var access *DependabotRepositoryAccess
	resp, err := s.client.Do(req, &access)
	if err != nil {
		return nil, resp, err
	}

	return access, resp, nil
}

// UpdateOrgRepositoryAccess adds repositories to and removes repositories from the list of
// repositories that Dependabot can access in an organization.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#updates-dependabots-repository-access-list-for-an-organization
//
//meta:operation PATCH /orgs/{org}/dependabot/repository-access
func (s *DependabotService) UpdateOrgRepositoryAccess(ctx context.Context, org string, body UpdateDependabotRepositoryAccessRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/dependabot/repository-access", org)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// SetOrgDefaultRepositoryAccessLevel sets the default repository access level for Dependabot in an organization.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#set-the-default-repository-access-level-for-dependabot
//
//meta:operation PUT /orgs/{org}/dependabot/repository-access/default-level
func (s *DependabotService) SetOrgDefaultRepositoryAccessLevel(ctx context.Context, org string, body SetDependabotDefaultRepositoryAccessLevelRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/dependabot/repository-access/default-level", org)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// ListEnterpriseRepositoryAccess lists the repositories that Dependabot can access in an enterprise.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#lists-the-repositories-dependabot-can-access-in-an-enterprise
//
//meta:operation GET /enterprises/{enterprise}/dependabot/repository-access
func (s *DependabotService) ListEnterpriseRepositoryAccess(ctx context.Context, enterprise string, opts *ListOptions) (*DependabotRepositoryAccess, *Response, error) {
	u := fmt.Sprintf("enterprises/%v/dependabot/repository-access", enterprise)
	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var access *DependabotRepositoryAccess
	resp, err := s.client.Do(req, &access)
	if err != nil {
		return nil, resp, err
	}

	return access, resp, nil
}

// UpdateEnterpriseRepositoryAccess adds repositories to and removes repositories from the list of
// repositories that Dependabot can access in an enterprise.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#updates-dependabots-repository-access-list-for-an-enterprise
//
//meta:operation PATCH /enterprises/{enterprise}/dependabot/repository-access
func (s *DependabotService) UpdateEnterpriseRepositoryAccess(ctx context.Context, enterprise string, body UpdateDependabotRepositoryAccessRequest) (*Response, error) {
	u := fmt.Sprintf("enterprises/%v/dependabot/repository-access", enterprise)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// SetEnterpriseDefaultRepositoryAccessLevel sets the default repository access level for Dependabot in an enterprise.
//
// GitHub API docs: https://docs.github.com/rest/dependabot/repository-access?apiVersion=2022-11-28#set-the-default-repository-access-level-for-dependabot-in-an-enterprise
//
//meta:operation PUT /enterprises/{enterprise}/dependabot/repository-access/default-level
func (s *DependabotService) SetEnterpriseDefaultRepositoryAccessLevel(ctx context.Context, enterprise string, body SetDependabotDefaultRepositoryAccessLevelRequest) (*Response, error) {
	u := fmt.Sprintf("enterprises/%v/dependabot/repository-access/default-level", enterprise)

	req, err := s.client.NewRequest(ctx, "PUT", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
