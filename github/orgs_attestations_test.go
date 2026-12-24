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

func TestOrganizationsService_ListAttestations(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/attestations/digest", func(w http.ResponseWriter, r *http.Request) {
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
	attestations, _, err := client.Organizations.ListAttestations(ctx, "o", "digest", &ListCursorOptions{After: "a", PerPage: 1})
	if err != nil {
		t.Errorf("Organizations.ListAttestations returned error: %v", err)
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
		t.Errorf("Organizations.ListAttestations = %+v, want %+v", attestations, want)
	}
	const methodName = "ListAttestations"

	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListAttestations(ctx, "\n", "\n", &ListCursorOptions{})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListAttestations(ctx, "o", "digest", nil)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_ListAttestationsBySubjectDigests(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := AttestationsBySubjectDigestsRequest{SubjectDigests: []string{"sha256:abc", "sha256:def"}, PredicateType: new("sbom")}

	mux.HandleFunc("/orgs/o/attestations/bulk-list", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testFormValues(t, r, values{"per_page": "2", "after": "c"})
		testJSONBodyRaw(t, r, `{"subject_digests":["sha256:abc","sha256:def"],"predicate_type":"sbom"}`)
		fmt.Fprint(w, `{"attestations_subject_digests":{"sha256:abc":[{"repository_id":1,"bundle_url":"b"}],"sha256:def":null},"page_info":{"has_next":true,"has_previous":false,"next":"n","previous":"p"}}`)
	})

	ctx := t.Context()
	opts := &ListCursorOptions{PerPage: 2, After: "c"}
	attestations, _, err := client.Organizations.ListAttestationsBySubjectDigests(ctx, "o", input, opts)
	if err != nil {
		t.Errorf("Organizations.ListAttestationsBySubjectDigests returned error: %v", err)
	}

	want := &AttestationsBySubjectDigestsResponse{
		AttestationsSubjectDigests: map[string][]*Attestation{
			"sha256:abc": {{RepositoryID: 1, BundleURL: new("b")}},
			"sha256:def": nil,
		},
		PageInfo: &AttestationsPageInfo{HasNext: new(true), HasPrevious: new(false), Next: new("n"), Previous: new("p")},
	}
	if diff := cmp.Diff(want, attestations); diff != "" {
		t.Errorf("Organizations.ListAttestationsBySubjectDigests mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListAttestationsBySubjectDigests"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListAttestationsBySubjectDigests(ctx, "\n", input, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListAttestationsBySubjectDigests(ctx, "o", input, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_DeleteAttestations(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := DeleteAttestationsRequest{AttestationIDs: []int64{1, 2}}

	mux.HandleFunc("/orgs/o/attestations/delete-request", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"attestation_ids":[1,2]}`)
		w.WriteHeader(http.StatusOK)
	})

	ctx := t.Context()
	_, err := client.Organizations.DeleteAttestations(ctx, "o", input)
	if err != nil {
		t.Errorf("Organizations.DeleteAttestations returned error: %v", err)
	}

	const methodName = "DeleteAttestations"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.DeleteAttestations(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.DeleteAttestations(ctx, "o", input)
	})
}

func TestOrganizationsService_DeleteAttestationsBySubjectDigest(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/attestations/digest/sha256:abc", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.DeleteAttestationsBySubjectDigest(ctx, "o", "sha256:abc")
	if err != nil {
		t.Errorf("Organizations.DeleteAttestationsBySubjectDigest returned error: %v", err)
	}

	const methodName = "DeleteAttestationsBySubjectDigest"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.DeleteAttestationsBySubjectDigest(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.DeleteAttestationsBySubjectDigest(ctx, "o", "sha256:abc")
	})
}

func TestOrganizationsService_DeleteAttestation(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/attestations/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.DeleteAttestation(ctx, "o", 1)
	if err != nil {
		t.Errorf("Organizations.DeleteAttestation returned error: %v", err)
	}

	const methodName = "DeleteAttestation"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.DeleteAttestation(ctx, "\n", 1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.DeleteAttestation(ctx, "o", 1)
	})
}

func TestOrganizationsService_ListAttestationRepositories(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/attestations/repositories", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"predicate_type": "sbom", "after": "c"})
		fmt.Fprint(w, `[{"id":123,"name":"foo"}]`)
	})

	ctx := t.Context()
	opts := &ListAttestationRepositoriesOptions{PredicateType: "sbom", ListCursorOptions: ListCursorOptions{After: "c"}}
	repos, _, err := client.Organizations.ListAttestationRepositories(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.ListAttestationRepositories returned error: %v", err)
	}

	want := []*AttestationRepository{{ID: new(int64(123)), Name: new("foo")}}
	if diff := cmp.Diff(want, repos); diff != "" {
		t.Errorf("Organizations.ListAttestationRepositories mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListAttestationRepositories"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListAttestationRepositories(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListAttestationRepositories(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
