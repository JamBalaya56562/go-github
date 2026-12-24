// Copyright 2024 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"encoding/json"
)

// Attestation represents an artifact attestation associated with a repository.
// The provided bundle can be used to verify the provenance of artifacts.
//
// https://docs.github.com/en/actions/security-for-github-actions/using-artifact-attestations/using-artifact-attestations-to-establish-provenance-for-builds
type Attestation struct {
	// The attestation's Sigstore Bundle.
	// Refer to the sigstore bundle specification for more info:
	// https://github.com/sigstore/protobuf-specs/blob/main/protos/sigstore_bundle.proto
	//
	// Deprecated: GitHub REST API version 2026-03-10 removes this field from attestation list responses. Use BundleURL instead.
	Bundle json.RawMessage `json:"bundle,omitempty"`
	// The download URL for the attestation's Sigstore Bundle.
	BundleURL *string `json:"bundle_url,omitempty"`
	// The entity that initiated the attestation.
	Initiator    *string `json:"initiator,omitempty"`
	RepositoryID int64   `json:"repository_id"`
}

// AttestationsResponse represents a collection of artifact attestations.
type AttestationsResponse struct {
	Attestations []*Attestation `json:"attestations"`
}

// AttestationsBySubjectDigestsRequest represents a request to list the attestations
// that are associated with any of the given subject digests.
type AttestationsBySubjectDigestsRequest struct {
	// SubjectDigests are the subject digests to fetch attestations for. A request can have at most 1024 digests.
	SubjectDigests []string `json:"subject_digests"`
	// PredicateType filters attestations by their predicate type.
	// Possible values are: provenance, sbom, release, or freeform text for custom predicate types.
	PredicateType *string `json:"predicate_type,omitempty"`
}

// AttestationsBySubjectDigestsResponse represents the attestations of multiple subject digests.
type AttestationsBySubjectDigestsResponse struct {
	// AttestationsSubjectDigests maps each subject digest to its attestations.
	AttestationsSubjectDigests map[string][]*Attestation `json:"attestations_subject_digests,omitempty"`
	PageInfo                   *AttestationsPageInfo     `json:"page_info,omitempty"`
}

// AttestationsPageInfo represents information about the current page of attestations.
type AttestationsPageInfo struct {
	HasNext     *bool `json:"has_next,omitempty"`
	HasPrevious *bool `json:"has_previous,omitempty"`
	// Next is the cursor to the next page. Use it as ListCursorOptions.After.
	Next *string `json:"next,omitempty"`
	// Previous is the cursor to the previous page. Use it as ListCursorOptions.Before.
	Previous *string `json:"previous,omitempty"`
}

// DeleteAttestationsRequest represents a request to delete attestations in bulk.
// Either SubjectDigests or AttestationIDs is required, but not both.
type DeleteAttestationsRequest struct {
	// SubjectDigests are the subject digests of the attestations to delete. A request can have at most 1024 digests.
	SubjectDigests []string `json:"subject_digests,omitempty"`
	// AttestationIDs are the IDs of the attestations to delete. A request can have at most 1024 IDs.
	AttestationIDs []int64 `json:"attestation_ids,omitempty"`
}
