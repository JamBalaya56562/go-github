// Copyright 2024 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"encoding/json"
	"fmt"
)

// ListAttestations returns a collection of artifact attestations
// with a given subject digest that are associated with a repository.
//
// GitHub API docs: https://docs.github.com/rest/repos/attestations?apiVersion=2022-11-28#list-attestations
//
//meta:operation GET /repos/{owner}/{repo}/attestations/{subject_digest}
func (s *RepositoriesService) ListAttestations(ctx context.Context, owner, repo, subjectDigest string, opts *ListCursorOptions) (*AttestationsResponse, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/attestations/%v", owner, repo, subjectDigest)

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

// CreateAttestationRequest represents a request to create an attestation.
type CreateAttestationRequest struct {
	// Bundle is the attestation's Sigstore Bundle.
	// Refer to the sigstore bundle specification for more info:
	// https://github.com/sigstore/protobuf-specs/blob/main/protos/sigstore_bundle.proto
	Bundle json.RawMessage `json:"bundle"`
}

// CreateAttestationResponse represents the response when creating an attestation.
type CreateAttestationResponse struct {
	// ID is the ID of the attestation.
	ID *int64 `json:"id,omitempty"`
}

// CreateAttestation creates an attestation and associates it with a repository.
//
// GitHub API docs: https://docs.github.com/rest/repos/attestations?apiVersion=2022-11-28#create-an-attestation
//
//meta:operation POST /repos/{owner}/{repo}/attestations
func (s *RepositoriesService) CreateAttestation(ctx context.Context, owner, repo string, body CreateAttestationRequest) (*CreateAttestationResponse, *Response, error) {
	u := fmt.Sprintf("repos/%v/%v/attestations", owner, repo)

	req, err := s.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, nil, err
	}

	var attestation *CreateAttestationResponse
	resp, err := s.client.Do(req, &attestation)
	if err != nil {
		return nil, resp, err
	}

	return attestation, resp, nil
}
