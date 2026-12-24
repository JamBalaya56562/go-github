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
// owned by a user.
//
// GitHub API docs: https://docs.github.com/rest/users/attestations?apiVersion=2022-11-28#list-attestations
//
//meta:operation GET /users/{username}/attestations/{subject_digest}
func (s *UsersService) ListAttestations(ctx context.Context, user, subjectDigest string, opts *ListCursorOptions) (*AttestationsResponse, *Response, error) {
	u := fmt.Sprintf("users/%v/attestations/%v", user, subjectDigest)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var attestations *AttestationsResponse
	res, err := s.client.Do(req, &attestations)
	if err != nil {
		return nil, res, err
	}

	return attestations, res, nil
}

// ListAttestationsBySubjectDigests lists the attestations that are associated with
// any of the given subject digests and with repositories owned by a user.
//
// GitHub API docs: https://docs.github.com/rest/users/attestations?apiVersion=2022-11-28#list-attestations-by-bulk-subject-digests
//
//meta:operation POST /users/{username}/attestations/bulk-list
func (s *UsersService) ListAttestationsBySubjectDigests(ctx context.Context, user string, body AttestationsBySubjectDigestsRequest, opts *ListCursorOptions) (*AttestationsBySubjectDigestsResponse, *Response, error) {
	u := fmt.Sprintf("users/%v/attestations/bulk-list", user)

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

// DeleteAttestations deletes attestations of a user in bulk, by either subject digests or IDs.
//
// GitHub API docs: https://docs.github.com/rest/users/attestations?apiVersion=2022-11-28#delete-attestations-in-bulk
//
//meta:operation POST /users/{username}/attestations/delete-request
func (s *UsersService) DeleteAttestations(ctx context.Context, user string, body DeleteAttestationsRequest) (*Response, error) {
	u := fmt.Sprintf("users/%v/attestations/delete-request", user)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// DeleteAttestationsBySubjectDigest deletes the attestations of a user that have the given subject digest.
//
// GitHub API docs: https://docs.github.com/rest/users/attestations?apiVersion=2022-11-28#delete-attestations-by-subject-digest
//
//meta:operation DELETE /users/{username}/attestations/digest/{subject_digest}
func (s *UsersService) DeleteAttestationsBySubjectDigest(ctx context.Context, user, subjectDigest string) (*Response, error) {
	u := fmt.Sprintf("users/%v/attestations/digest/%v", user, subjectDigest)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}

// DeleteAttestation deletes an attestation that is associated with a repository owned by a user.
//
// GitHub API docs: https://docs.github.com/rest/users/attestations?apiVersion=2022-11-28#delete-attestations-by-id
//
//meta:operation DELETE /users/{username}/attestations/{attestation_id}
func (s *UsersService) DeleteAttestation(ctx context.Context, user string, attestationID int64) (*Response, error) {
	u := fmt.Sprintf("users/%v/attestations/%v", user, attestationID)

	req, err := s.client.NewRequest(ctx, "DELETE", u, nil)
	if err != nil {
		return nil, err
	}

	return s.client.Do(req, nil)
}
