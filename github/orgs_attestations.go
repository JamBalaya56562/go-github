// Copyright 2024 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
)

// ListAttestations returns a collection of artifact attestations
// with a given subject digest that are associated with repositories
// owned by an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/attestations?apiVersion=2022-11-28#list-attestations
//
//meta:operation GET /orgs/{org}/attestations/{subject_digest}
func (s *OrganizationsService) ListAttestations(ctx context.Context, org, subjectDigest string, opts *ListCursorOptions) (*AttestationsResponse, *Response, error) {
	u := fmt.Sprintf("orgs/%v/attestations/%v", org, subjectDigest)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var attestations *AttestationsResponse
	resp, err := s.client.Do(req, &attestations)
	if err != nil {
		return nil, resp, err
	}

	return attestations, resp, nil
}

// AttestationRepository represents a repository that has created at least one attested artifact.
type AttestationRepository struct {
	ID   *int64  `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

// ListAttestationRepositoriesOptions specifies the optional parameters to the
// OrganizationsService.ListAttestationRepositories method.
type ListAttestationRepositoriesOptions struct {
	// PredicateType filters attestations by their predicate type.
	// Possible values are: provenance, sbom, release, or freeform text for custom predicate types.
	PredicateType string `url:"predicate_type,omitempty"`

	ListCursorOptions
}

// ListAttestationsBySubjectDigests lists the attestations that are associated with
// any of the given subject digests and with repositories owned by an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/attestations?apiVersion=2022-11-28#list-attestations-by-bulk-subject-digests
//
//meta:operation POST /orgs/{org}/attestations/bulk-list
func (s *OrganizationsService) ListAttestationsBySubjectDigests(ctx context.Context, org string, body AttestationsBySubjectDigestsRequest, opts *ListCursorOptions) (*AttestationsBySubjectDigestsResponse, *Response, error) {
	u := fmt.Sprintf("orgs/%v/attestations/bulk-list", org)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var attestations *AttestationsBySubjectDigestsResponse
	resp, err := s.client.Do(req, &attestations)
	if err != nil {
		return nil, resp, err
	}

	return attestations, resp, nil
}

// DeleteAttestations deletes attestations of an organization in bulk, by either subject digests or IDs.
//
// GitHub API docs: https://docs.github.com/rest/orgs/attestations?apiVersion=2022-11-28#delete-attestations-in-bulk
//
//meta:operation POST /orgs/{org}/attestations/delete-request
func (s *OrganizationsService) DeleteAttestations(ctx context.Context, org string, body DeleteAttestationsRequest) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/attestations/delete-request", org)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// DeleteAttestationsBySubjectDigest deletes the attestations of an organization that have the given subject digest.
//
// GitHub API docs: https://docs.github.com/rest/orgs/attestations?apiVersion=2022-11-28#delete-attestations-by-subject-digest
//
//meta:operation DELETE /orgs/{org}/attestations/digest/{subject_digest}
func (s *OrganizationsService) DeleteAttestationsBySubjectDigest(ctx context.Context, org, subjectDigest string) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/attestations/digest/%v", org, subjectDigest)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// DeleteAttestation deletes an attestation that is associated with a repository owned by an organization.
//
// GitHub API docs: https://docs.github.com/rest/orgs/attestations?apiVersion=2022-11-28#delete-attestations-by-id
//
//meta:operation DELETE /orgs/{org}/attestations/{attestation_id}
func (s *OrganizationsService) DeleteAttestation(ctx context.Context, org string, attestationID int64) (*Response, error) {
	u := fmt.Sprintf("orgs/%v/attestations/%v", org, attestationID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// ListAttestationRepositories lists the repositories owned by an organization
// that have created at least one attested artifact.
//
// GitHub API docs: https://docs.github.com/rest/orgs/attestations?apiVersion=2022-11-28#list-attestation-repositories
//
//meta:operation GET /orgs/{org}/attestations/repositories
func (s *OrganizationsService) ListAttestationRepositories(ctx context.Context, org string, opts *ListAttestationRepositoriesOptions) ([]*AttestationRepository, *Response, error) {
	u := fmt.Sprintf("orgs/%v/attestations/repositories", org)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var repos []*AttestationRepository
	resp, err := s.client.Do(req, &repos)
	if err != nil {
		return nil, resp, err
	}

	return repos, resp, nil
}
