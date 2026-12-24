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

func TestDependabotService_ListOrgRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "10"})
		fmt.Fprint(w, `{"default_level":"public","accessible_repositories":[{"id":123456,"name":"example-repo"}]}`)
	})

	ctx := t.Context()
	opts := &ListOptions{Page: 2, PerPage: 10}
	access, _, err := client.Dependabot.ListOrgRepositoryAccess(ctx, "o", opts)
	if err != nil {
		t.Errorf("Dependabot.ListOrgRepositoryAccess returned error: %v", err)
	}

	want := &DependabotRepositoryAccess{
		DefaultLevel:           new("public"),
		AccessibleRepositories: []*Repository{{ID: new(int64(123456)), Name: new("example-repo")}},
	}
	if diff := cmp.Diff(want, access); diff != "" {
		t.Errorf("Dependabot.ListOrgRepositoryAccess mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListOrgRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.ListOrgRepositoryAccess(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.ListOrgRepositoryAccess(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_UpdateOrgRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateDependabotRepositoryAccessRequest{RepositoryIDsToAdd: []int64{123, 456}, RepositoryIDsToRemove: []int64{789}}

	mux.HandleFunc("/orgs/o/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"repository_ids_to_add":[123,456],"repository_ids_to_remove":[789]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.UpdateOrgRepositoryAccess(ctx, "o", input)
	if err != nil {
		t.Errorf("Dependabot.UpdateOrgRepositoryAccess returned error: %v", err)
	}

	const methodName = "UpdateOrgRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.UpdateOrgRepositoryAccess(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.UpdateOrgRepositoryAccess(ctx, "o", input)
	})
}

func TestDependabotService_SetOrgDefaultRepositoryAccessLevel(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := SetDependabotDefaultRepositoryAccessLevelRequest{DefaultLevel: "internal"}

	mux.HandleFunc("/orgs/o/dependabot/repository-access/default-level", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"default_level":"internal"}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.SetOrgDefaultRepositoryAccessLevel(ctx, "o", input)
	if err != nil {
		t.Errorf("Dependabot.SetOrgDefaultRepositoryAccessLevel returned error: %v", err)
	}

	const methodName = "SetOrgDefaultRepositoryAccessLevel"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.SetOrgDefaultRepositoryAccessLevel(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.SetOrgDefaultRepositoryAccessLevel(ctx, "o", input)
	})
}

func TestDependabotService_ListEnterpriseRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/enterprises/e/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2", "per_page": "10"})
		fmt.Fprint(w, `{"default_level":"public","accessible_repositories":[{"id":123456,"name":"example-repo"}]}`)
	})

	ctx := t.Context()
	opts := &ListOptions{Page: 2, PerPage: 10}
	access, _, err := client.Dependabot.ListEnterpriseRepositoryAccess(ctx, "e", opts)
	if err != nil {
		t.Errorf("Dependabot.ListEnterpriseRepositoryAccess returned error: %v", err)
	}

	want := &DependabotRepositoryAccess{
		DefaultLevel:           new("public"),
		AccessibleRepositories: []*Repository{{ID: new(int64(123456)), Name: new("example-repo")}},
	}
	if diff := cmp.Diff(want, access); diff != "" {
		t.Errorf("Dependabot.ListEnterpriseRepositoryAccess mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListEnterpriseRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Dependabot.ListEnterpriseRepositoryAccess(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Dependabot.ListEnterpriseRepositoryAccess(ctx, "e", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestDependabotService_UpdateEnterpriseRepositoryAccess(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateDependabotRepositoryAccessRequest{RepositoryIDsToAdd: []int64{123, 456}, RepositoryIDsToRemove: []int64{789}}

	mux.HandleFunc("/enterprises/e/dependabot/repository-access", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"repository_ids_to_add":[123,456],"repository_ids_to_remove":[789]}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.UpdateEnterpriseRepositoryAccess(ctx, "e", input)
	if err != nil {
		t.Errorf("Dependabot.UpdateEnterpriseRepositoryAccess returned error: %v", err)
	}

	const methodName = "UpdateEnterpriseRepositoryAccess"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.UpdateEnterpriseRepositoryAccess(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.UpdateEnterpriseRepositoryAccess(ctx, "e", input)
	})
}

func TestDependabotService_SetEnterpriseDefaultRepositoryAccessLevel(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := SetDependabotDefaultRepositoryAccessLevelRequest{DefaultLevel: "internal"}

	mux.HandleFunc("/enterprises/e/dependabot/repository-access/default-level", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"default_level":"internal"}`)
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Dependabot.SetEnterpriseDefaultRepositoryAccessLevel(ctx, "e", input)
	if err != nil {
		t.Errorf("Dependabot.SetEnterpriseDefaultRepositoryAccessLevel returned error: %v", err)
	}

	const methodName = "SetEnterpriseDefaultRepositoryAccessLevel"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Dependabot.SetEnterpriseDefaultRepositoryAccessLevel(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Dependabot.SetEnterpriseDefaultRepositoryAccessLevel(ctx, "e", input)
	})
}
