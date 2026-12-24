// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
	"net/url"
)

// ExternalCustomPropertyInstallation represents a GitHub App installation that is registered to read and write
// the external custom properties of an organization.
type ExternalCustomPropertyInstallation struct {
	// DisplayName is the display name of the external custom properties of the installation.
	DisplayName string `json:"display_name"`
	// Installation is the registered GitHub App installation. Only its ID is populated.
	Installation *Installation `json:"installation"`
}

// RegisterExternalCustomPropertyInstallationRequest represents a request to register a GitHub App installation
// for external custom properties.
type RegisterExternalCustomPropertyInstallationRequest struct {
	// InstallationID is the ID of the GitHub App installation to register. It defaults to the authenticated
	// installation when authenticating as a GitHub App installation, and is required otherwise.
	InstallationID *int64 `json:"installation_id,omitempty"`
	// DisplayName is the display name of the external custom properties of the installation.
	// It must have between 1 and 15 letters and numbers, and it cannot be changed later.
	DisplayName string `json:"display_name"`
}

// ExternalCustomProperty represents an external custom property that is defined for a GitHub App installation.
type ExternalCustomProperty struct {
	PropertyName string `json:"property_name"`
}

// CreateOrUpdateExternalCustomPropertyValuesRequest represents a request to create or update
// external custom property values for repositories.
type CreateOrUpdateExternalCustomPropertyValuesRequest struct {
	// RepositoryNames is the names of the repositories to apply the values to. It must have between 1 and 30 names.
	RepositoryNames []string `json:"repository_names"`
	// Properties is the values to apply. A nil Value removes the value from the repositories.
	Properties []*CustomPropertyValue `json:"properties"`
}

// ExternalCustomPropertyRepoValue represents the value of an external custom property for a repository.
type ExternalCustomPropertyRepoValue struct {
	RepositoryName string `json:"repository_name"`
	// Value is the value to set. If it is nil, the value is removed from the repository.
	Value *string `json:"value"`
}

// CreateOrUpdateExternalCustomPropertyRepoValuesRequest represents a request to create or update
// the values of a single external custom property across repositories.
type CreateOrUpdateExternalCustomPropertyRepoValuesRequest struct {
	// RepositoryValues must have between 1 and 100 values. Repositories that are not included are not changed.
	RepositoryValues []*ExternalCustomPropertyRepoValue `json:"repository_values"`
}

// ListExternalCustomPropertyInstallations lists the GitHub App installations that are registered for the external
// custom properties of an organization. A GitHub App installation can only see its own registration.
//
// GitHub API docs: https://docs.github.com/rest/orgs/custom-properties?apiVersion=2022-11-28#get-registered-app-installations-for-external-custom-properties
//
//meta:operation GET /orgs/{org}/properties/installations
func (s *OrganizationsService) ListExternalCustomPropertyInstallations(ctx context.Context, org string) ([]*ExternalCustomPropertyInstallation, *Response, error) {
	u := fmt.Sprintf("orgs/%v/properties/installations", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var installations []*ExternalCustomPropertyInstallation
	resp, err := s.client.Do(req, &installations)
	if err != nil {
		return nil, resp, err
	}

	return installations, resp, nil
}

// RegisterExternalCustomPropertyInstallation registers a GitHub App installation, so that it can read and write
// the external custom properties of an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/custom-properties?apiVersion=2022-11-28#register-an-app-installation-for-external-custom-properties
//
//meta:operation POST /orgs/{org}/properties/installations
func (s *OrganizationsService) RegisterExternalCustomPropertyInstallation(ctx context.Context, org string, body RegisterExternalCustomPropertyInstallationRequest) (*ExternalCustomPropertyInstallation, *Response, error) {
	u := fmt.Sprintf("orgs/%v/properties/installations", org)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var installation *ExternalCustomPropertyInstallation
	resp, err := s.client.Do(req, &installation)
	if err != nil {
		return nil, resp, err
	}

	return installation, resp, nil
}

// ListExternalCustomProperties lists the external custom properties that are defined for the authenticated
// GitHub App installation on an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/custom-properties?apiVersion=2022-11-28#get-all-external-custom-properties-for-a-github-app-installation-in-an-organization
//
//meta:operation GET /orgs/{org}/properties/installations/schema
func (s *OrganizationsService) ListExternalCustomProperties(ctx context.Context, org string) ([]*ExternalCustomProperty, *Response, error) {
	u := fmt.Sprintf("orgs/%v/properties/installations/schema", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var properties []*ExternalCustomProperty
	resp, err := s.client.Do(req, &properties)
	if err != nil {
		return nil, resp, err
	}

	return properties, resp, nil
}

// CreateOrUpdateExternalCustomPropertyValues creates or updates external custom property values for repositories
// of an organization. It must be called by a GitHub App.
//
// GitHub API docs: https://docs.github.com/rest/orgs/custom-properties?apiVersion=2022-11-28#create-or-update-external-custom-property-values-for-organization-repositories
//
//meta:operation PATCH /orgs/{org}/properties/installations/values
func (s *OrganizationsService) CreateOrUpdateExternalCustomPropertyValues(ctx context.Context, org string, body CreateOrUpdateExternalCustomPropertyValuesRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/properties/installations/values", org)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// CreateOrUpdateExternalCustomPropertyRepoValues creates or updates the values of a single external custom property
// across repositories of an organization. It must be called by a GitHub App.
//
// Note: the property name is URL path escaped for you. See: https://pkg.go.dev/net/url#PathEscape .
//
// GitHub API docs: https://docs.github.com/rest/orgs/custom-properties?apiVersion=2022-11-28#create-or-update-external-custom-property-values-for-a-property-across-organization-repositories
//
//meta:operation PATCH /orgs/{org}/properties/installations/values/{property_name}
func (s *OrganizationsService) CreateOrUpdateExternalCustomPropertyRepoValues(ctx context.Context, org, propertyName string, body CreateOrUpdateExternalCustomPropertyRepoValuesRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/properties/installations/values/%v", org, url.PathEscape(propertyName))

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// RemoveExternalCustomPropertyValues removes all values of an external custom property across all repositories
// of an organization. It must be called by a GitHub App.
//
// Note: the property name is URL path escaped for you. See: https://pkg.go.dev/net/url#PathEscape .
//
// GitHub API docs: https://docs.github.com/rest/orgs/custom-properties?apiVersion=2022-11-28#remove-all-external-custom-property-values-for-a-property-across-all-organization-repositories
//
//meta:operation DELETE /orgs/{org}/properties/installations/values/{property_name}
func (s *OrganizationsService) RemoveExternalCustomPropertyValues(ctx context.Context, org, propertyName string) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/properties/installations/values/%v", org, url.PathEscape(propertyName))

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
