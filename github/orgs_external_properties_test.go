// Copyright 2026 The go-github AUTHORS. All rights reserved.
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

func TestOrganizationsService_ListExternalCustomPropertyInstallations(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/properties/installations", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"display_name":"Acme","installation":{"id":1}}]`)
	})

	ctx := t.Context()
	got, _, err := client.Organizations.ListExternalCustomPropertyInstallations(ctx, "o")
	if err != nil {
		t.Errorf("Organizations.ListExternalCustomPropertyInstallations returned error: %v", err)
	}

	want := []*ExternalCustomPropertyInstallation{{DisplayName: "Acme", Installation: &Installation{ID: new(int64(1))}}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Organizations.ListExternalCustomPropertyInstallations mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListExternalCustomPropertyInstallations"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListExternalCustomPropertyInstallations(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListExternalCustomPropertyInstallations(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_RegisterExternalCustomPropertyInstallation(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := RegisterExternalCustomPropertyInstallationRequest{InstallationID: new(int64(1)), DisplayName: "Acme"}

	mux.HandleFunc("/orgs/o/properties/installations", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"installation_id":1,"display_name":"Acme"}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"display_name":"Acme","installation":{"id":1}}`)
	})

	ctx := t.Context()
	got, _, err := client.Organizations.RegisterExternalCustomPropertyInstallation(ctx, "o", body)
	if err != nil {
		t.Errorf("Organizations.RegisterExternalCustomPropertyInstallation returned error: %v", err)
	}

	want := &ExternalCustomPropertyInstallation{DisplayName: "Acme", Installation: &Installation{ID: new(int64(1))}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Organizations.RegisterExternalCustomPropertyInstallation mismatch (-want +got):\n%v", diff)
	}

	const methodName = "RegisterExternalCustomPropertyInstallation"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.RegisterExternalCustomPropertyInstallation(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.RegisterExternalCustomPropertyInstallation(ctx, "o", body)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_ListExternalCustomProperties(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/properties/installations/schema", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"property_name":"environment"},{"property_name":"team"}]`)
	})

	ctx := t.Context()
	got, _, err := client.Organizations.ListExternalCustomProperties(ctx, "o")
	if err != nil {
		t.Errorf("Organizations.ListExternalCustomProperties returned error: %v", err)
	}

	want := []*ExternalCustomProperty{{PropertyName: "environment"}, {PropertyName: "team"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Organizations.ListExternalCustomProperties mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListExternalCustomProperties"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListExternalCustomProperties(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListExternalCustomProperties(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_CreateOrUpdateExternalCustomPropertyValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := CreateOrUpdateExternalCustomPropertyValuesRequest{
		RepositoryNames: []string{"a", "b"},
		Properties: []*CustomPropertyValue{
			{PropertyName: "environment", Value: "production"},
			{PropertyName: "languages", Value: []string{"go", "c"}},
			{PropertyName: "team"},
		},
	}

	mux.HandleFunc("/orgs/o/properties/installations/values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"repository_names":["a","b"],"properties":[{"property_name":"environment","value":"production"},{"property_name":"languages","value":["go","c"]},{"property_name":"team","value":null}]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.CreateOrUpdateExternalCustomPropertyValues(ctx, "o", body)
	if err != nil {
		t.Errorf("Organizations.CreateOrUpdateExternalCustomPropertyValues returned error: %v", err)
	}

	const methodName = "CreateOrUpdateExternalCustomPropertyValues"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.CreateOrUpdateExternalCustomPropertyValues(ctx, "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.CreateOrUpdateExternalCustomPropertyValues(ctx, "o", body)
	})
}

func TestOrganizationsService_CreateOrUpdateExternalCustomPropertyRepoValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	body := CreateOrUpdateExternalCustomPropertyRepoValuesRequest{
		RepositoryValues: []*ExternalCustomPropertyRepoValue{
			{RepositoryName: "a", Value: new("production")},
			{RepositoryName: "b"},
		},
	}

	mux.HandleFunc("/orgs/o/properties/installations/values/{property}", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		if got, want := r.PathValue("property"), "a/50%"; got != want {
			t.Errorf("property name = %q, want %q", got, want)
		}
		testJSONBodyRaw(t, r, `{"repository_values":[{"repository_name":"a","value":"production"},{"repository_name":"b","value":null}]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.CreateOrUpdateExternalCustomPropertyRepoValues(ctx, "o", "a/50%", body)
	if err != nil {
		t.Errorf("Organizations.CreateOrUpdateExternalCustomPropertyRepoValues returned error: %v", err)
	}

	const methodName = "CreateOrUpdateExternalCustomPropertyRepoValues"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.CreateOrUpdateExternalCustomPropertyRepoValues(ctx, "\n", "\n", body)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.CreateOrUpdateExternalCustomPropertyRepoValues(ctx, "o", "a/50%", body)
	})
}

func TestOrganizationsService_RemoveExternalCustomPropertyValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/properties/installations/values/{property}", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		if got, want := r.PathValue("property"), "a/50%"; got != want {
			t.Errorf("property name = %q, want %q", got, want)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.RemoveExternalCustomPropertyValues(ctx, "o", "a/50%")
	if err != nil {
		t.Errorf("Organizations.RemoveExternalCustomPropertyValues returned error: %v", err)
	}

	const methodName = "RemoveExternalCustomPropertyValues"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.RemoveExternalCustomPropertyValues(ctx, "\n", "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.RemoveExternalCustomPropertyValues(ctx, "o", "a/50%")
	})
}
