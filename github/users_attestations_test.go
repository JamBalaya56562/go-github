// Copyright 2024 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestUsersService_ListAttestations(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/users/u/attestations/digest", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"after": "a", "per_page": "1"})
		fmt.Fprint(w, `{
			"attestations": [
				{
					"repository_id": 1,
					"bundle_url": "https://example.com/bundle.json",
					"initiator": "octocat"
				},
				{
					"repository_id": 2,
					"bundle": {}
				}
			]
		}`)
	})
	ctx := t.Context()
	attestations, _, err := client.Users.ListAttestations(ctx, "u", "digest", &ListCursorOptions{After: "a", PerPage: 1})
	if err != nil {
		t.Errorf("Users.ListAttestations returned error: %v", err)
	}

	want := &AttestationsResponse{
		Attestations: []*Attestation{
			{
				RepositoryID: 1,
				BundleURL:    new("https://example.com/bundle.json"),
				Initiator:    new("octocat"),
			},
			{
				RepositoryID: 2,
				Bundle:       []byte(`{}`),
			},
		},
	}

	if !cmp.Equal(attestations, want) {
		t.Errorf("Users.ListAttestations = %+v, want %+v", attestations, want)
	}
	const methodName = "ListAttestations"

	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Users.ListAttestations(ctx, "\n", "\n", &ListCursorOptions{})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Users.ListAttestations(ctx, "u", "digest", nil)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestUsersService_ListAttestationsBySubjectDigests(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := AttestationsBySubjectDigestsRequest{SubjectDigests: []string{"sha256:abc", "sha256:def"}, PredicateType: new("sbom")}

	mux.HandleFunc("/users/u/attestations/bulk-list", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testFormValues(t, r, values{"per_page": "2", "after": "c"})
		testJSONBodyRaw(t, r, `{"subject_digests":["sha256:abc","sha256:def"],"predicate_type":"sbom"}`)
		fmt.Fprint(w, `{"attestations_subject_digests":{"sha256:abc":[{"repository_id":1,"bundle_url":"b"}],"sha256:def":null},"page_info":{"has_next":true,"has_previous":false,"next":"n","previous":"p"}}`)
	})

	ctx := t.Context()
	opts := &ListCursorOptions{PerPage: 2, After: "c"}
	attestations, _, err := client.Users.ListAttestationsBySubjectDigests(ctx, "u", input, opts)
	if err != nil {
		t.Errorf("Users.ListAttestationsBySubjectDigests returned error: %v", err)
	}

	want := &AttestationsBySubjectDigestsResponse{
		AttestationsSubjectDigests: map[string][]*Attestation{
			"sha256:abc": {{RepositoryID: 1, BundleURL: new("b")}},
			"sha256:def": nil,
		},
		PageInfo: &AttestationsPageInfo{HasNext: new(true), HasPrevious: new(false), Next: new("n"), Previous: new("p")},
	}
	if diff := cmp.Diff(want, attestations); diff != "" {
		t.Errorf("Users.ListAttestationsBySubjectDigests mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListAttestationsBySubjectDigests"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Users.ListAttestationsBySubjectDigests(ctx, "\n", input, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Users.ListAttestationsBySubjectDigests(ctx, "u", input, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestUsersService_DeleteAttestations(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := DeleteAttestationsRequest{SubjectDigests: []string{"sha256:abc"}}

	mux.HandleFunc("/users/u/attestations/delete-request", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"subject_digests":["sha256:abc"]}`)
		w.WriteHeader(http.StatusOK)
	})

	ctx := t.Context()
	_, err := client.Users.DeleteAttestations(ctx, "u", input)
	if err != nil {
		t.Errorf("Users.DeleteAttestations returned error: %v", err)
	}

	const methodName = "DeleteAttestations"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Users.DeleteAttestations(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Users.DeleteAttestations(ctx, "u", input)
	})
}

func TestUsersService_DeleteAttestationsBySubjectDigest(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/users/u/attestations/digest/sha256:abc", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Users.DeleteAttestationsBySubjectDigest(ctx, "u", "sha256:abc")
	if err != nil {
		t.Errorf("Users.DeleteAttestationsBySubjectDigest returned error: %v", err)
	}

	const methodName = "DeleteAttestationsBySubjectDigest"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Users.DeleteAttestationsBySubjectDigest(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Users.DeleteAttestationsBySubjectDigest(ctx, "u", "sha256:abc")
	})
}

func TestUsersService_DeleteAttestation(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/users/u/attestations/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Users.DeleteAttestation(ctx, "u", 1)
	if err != nil {
		t.Errorf("Users.DeleteAttestation returned error: %v", err)
	}

	const methodName = "DeleteAttestation"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Users.DeleteAttestation(ctx, "\n", 1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Users.DeleteAttestation(ctx, "u", 1)
	})
}
