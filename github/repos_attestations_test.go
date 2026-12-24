// Copyright 2024 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRepositoriesService_ListAttestations(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/attestations/digest", func(w http.ResponseWriter, r *http.Request) {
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
	attestations, _, err := client.Repositories.ListAttestations(ctx, "o", "r", "digest", &ListCursorOptions{After: "a", PerPage: 1})
	if err != nil {
		t.Errorf("Repositories.ListAttestations returned error: %v", err)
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
		t.Errorf("Repositories.ListAttestations = %+v, want %+v", attestations, want)
	}
	const methodName = "ListAttestations"

	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.ListAttestations(ctx, "\n", "\n", "\n", &ListCursorOptions{})
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.ListAttestations(ctx, "o", "r", "digest", nil)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestRepositoriesService_CreateAttestation(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := CreateAttestationRequest{Bundle: json.RawMessage(`{"mediaType":"m"}`)}

	mux.HandleFunc("/repos/o/r/attestations", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"bundle":{"mediaType":"m"}}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":2}`)
	})

	ctx := t.Context()
	attestation, _, err := client.Repositories.CreateAttestation(ctx, "o", "r", input)
	if err != nil {
		t.Errorf("Repositories.CreateAttestation returned error: %v", err)
	}

	want := &CreateAttestationResponse{ID: new(int64(2))}
	if diff := cmp.Diff(want, attestation); diff != "" {
		t.Errorf("Repositories.CreateAttestation mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateAttestation"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Repositories.CreateAttestation(ctx, "\n", "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Repositories.CreateAttestation(ctx, "o", "r", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
