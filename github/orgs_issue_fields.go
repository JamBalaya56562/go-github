// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// IssueField represents a custom field that an organization or a user defines for issues.
type IssueField struct {
	ID          int64   `json:"id"`
	NodeID      string  `json:"node_id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	// DataType is the data type of the field. Possible values are: text, date, single_select, multi_select, number.
	DataType string `json:"data_type"`
	// Visibility is who can see the field. Possible values are: organization_members_only, all, restricted.
	Visibility *string `json:"visibility,omitempty"`
	// Options are the available options of single_select and multi_select fields.
	Options   []*IssueFieldOption `json:"options,omitempty"`
	CreatedAt *Timestamp          `json:"created_at,omitempty"`
	UpdatedAt *Timestamp          `json:"updated_at,omitempty"`
}

// IssueFieldOption represents an option of a single_select or multi_select [IssueField].
type IssueFieldOption struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Color       *string    `json:"color,omitempty"`
	Priority    *int       `json:"priority,omitempty"`
	CreatedAt   *Timestamp `json:"created_at,omitempty"`
	UpdatedAt   *Timestamp `json:"updated_at,omitempty"`
}

// CreateIssueFieldRequest represents a request to create an issue field for an organization or a user.
type CreateIssueFieldRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	// DataType is the data type of the field. Possible values are: text, date, single_select, multi_select, number.
	DataType string `json:"data_type"`
	// Visibility is who can see the field. Possible values are: restricted, all.
	Visibility *string `json:"visibility,omitempty"`
	// Options is required when DataType is single_select or multi_select.
	Options []*CreateIssueFieldOption `json:"options,omitzero"`
}

// CreateIssueFieldOption represents an option in a [CreateIssueFieldRequest].
type CreateIssueFieldOption struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	// Color is the color of the option. Possible values are: gray, blue, green, yellow, orange, red, pink, purple.
	Color string `json:"color"`
	// Priority is the priority of the option for ordering.
	Priority int `json:"priority"`
}

// UpdateIssueFieldRequest represents a request to update an issue field of an organization or a user.
type UpdateIssueFieldRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	// Visibility is who can see the field. Possible values are: restricted, all.
	Visibility *string `json:"visibility,omitempty"`
	// Options replaces all existing options of a single_select or multi_select field.
	// To keep an existing option, include it with its ID.
	Options []*UpdateIssueFieldOption `json:"options,omitzero"`
}

// UpdateIssueFieldOption represents an option in an [UpdateIssueFieldRequest].
type UpdateIssueFieldOption struct {
	// ID is the ID of the existing option to keep or update. Omit it to create a new option.
	ID          *int64  `json:"id,omitempty"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	// Color is the color of the option. Possible values are: gray, blue, green, yellow, orange, red, pink, purple.
	Color string `json:"color"`
	// Priority is the priority of the option for ordering.
	Priority int `json:"priority"`
}

// ListIssueFields lists all issue fields for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#list-issue-fields-for-an-organization
//
//meta:operation GET /orgs/{org}/issue-fields
func (s *OrganizationsService) ListIssueFields(ctx context.Context, org string) ([]*IssueField, *Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields", org)

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var fields []*IssueField
	resp, err := s.client.Do(req, &fields)
	if err != nil {
		return nil, resp, err
	}

	return fields, resp, nil
}

// CreateIssueField creates an issue field for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#create-issue-field-for-an-organization
//
//meta:operation POST /orgs/{org}/issue-fields
func (s *OrganizationsService) CreateIssueField(ctx context.Context, org string, body CreateIssueFieldRequest) (*IssueField, *Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields", org)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var field *IssueField
	resp, err := s.client.Do(req, &field)
	if err != nil {
		return nil, resp, err
	}

	return field, resp, nil
}

// UpdateIssueField updates an issue field for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#update-issue-field-for-an-organization
//
//meta:operation PATCH /orgs/{org}/issue-fields/{issue_field_id}
func (s *OrganizationsService) UpdateIssueField(ctx context.Context, org string, issueFieldID int64, body UpdateIssueFieldRequest) (*IssueField, *Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields/%v", org, issueFieldID)

	req, err := s.client.NewRequest(ctx, "PATCH", u, body)
	if err != nil {
		return nil, nil, err
	}

	var field *IssueField
	resp, err := s.client.Do(req, &field)
	if err != nil {
		return nil, resp, err
	}

	return field, resp, nil
}

// DeleteIssueField deletes an issue field for an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/issue-fields?apiVersion=2022-11-28#delete-issue-field-for-an-organization
//
//meta:operation DELETE /orgs/{org}/issue-fields/{issue_field_id}
func (s *OrganizationsService) DeleteIssueField(ctx context.Context, org string, issueFieldID int64) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/issue-fields/%v", org, issueFieldID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
