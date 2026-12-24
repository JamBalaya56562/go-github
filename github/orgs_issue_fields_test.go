// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestOrganizationsService_ListIssueFields(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/issue-fields", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `[{"id":512,"node_id":"n","name":"Priority","description":"d","data_type":"single_select","visibility":"all","options":[{"id":1,"name":"High","description":"o","color":"red","priority":1,"created_at":"2025-01-15T10:30:15Z","updated_at":"2025-01-15T10:30:15Z"}],"created_at":"2025-01-15T10:30:15Z","updated_at":"2025-01-15T10:30:15Z"}]`)
	})

	ctx := t.Context()
	fields, _, err := client.Organizations.ListIssueFields(ctx, "o")
	if err != nil {
		t.Errorf("Organizations.ListIssueFields returned error: %v", err)
	}

	want := []*IssueField{{
		ID:          512,
		NodeID:      "n",
		Name:        "Priority",
		Description: new("d"),
		DataType:    "single_select",
		Visibility:  new("all"),
		Options: []*IssueFieldOption{{
			ID:          1,
			Name:        "High",
			Description: new("o"),
			Color:       new("red"),
			Priority:    new(1),
			CreatedAt:   &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
			UpdatedAt:   &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
		}},
		CreatedAt: &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
		UpdatedAt: &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
	}}
	if diff := cmp.Diff(want, fields); diff != "" {
		t.Errorf("Organizations.ListIssueFields mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListIssueFields"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListIssueFields(ctx, "\n")
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListIssueFields(ctx, "o")
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_CreateIssueField(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := CreateIssueFieldRequest{
		Name:     "Priority",
		DataType: "single_select",
		Options:  []*CreateIssueFieldOption{{Name: "High", Color: "red", Priority: 0}},
	}

	mux.HandleFunc("/orgs/o/issue-fields", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"name":"Priority","data_type":"single_select","options":[{"name":"High","color":"red","priority":0}]}`)
		fmt.Fprint(w, `{"id":512,"node_id":"n","name":"Priority","description":"d","data_type":"single_select","visibility":"all","options":[{"id":1,"name":"High","description":"o","color":"red","priority":1,"created_at":"2025-01-15T10:30:15Z","updated_at":"2025-01-15T10:30:15Z"}],"created_at":"2025-01-15T10:30:15Z","updated_at":"2025-01-15T10:30:15Z"}`)
	})

	ctx := t.Context()
	field, _, err := client.Organizations.CreateIssueField(ctx, "o", input)
	if err != nil {
		t.Errorf("Organizations.CreateIssueField returned error: %v", err)
	}

	want := &IssueField{
		ID:          512,
		NodeID:      "n",
		Name:        "Priority",
		Description: new("d"),
		DataType:    "single_select",
		Visibility:  new("all"),
		Options: []*IssueFieldOption{{
			ID:          1,
			Name:        "High",
			Description: new("o"),
			Color:       new("red"),
			Priority:    new(1),
			CreatedAt:   &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
			UpdatedAt:   &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
		}},
		CreatedAt: &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
		UpdatedAt: &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
	}
	if diff := cmp.Diff(want, field); diff != "" {
		t.Errorf("Organizations.CreateIssueField mismatch (-want +got):\n%v", diff)
	}

	const methodName = "CreateIssueField"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.CreateIssueField(ctx, "\n", input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.CreateIssueField(ctx, "o", input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_UpdateIssueField(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := UpdateIssueFieldRequest{
		Visibility: new("restricted"),
		Options: []*UpdateIssueFieldOption{
			{ID: new(int64(1)), Name: "High", Color: "red", Priority: 1},
			{Name: "Low", Color: "green", Priority: 2},
		},
	}

	mux.HandleFunc("/orgs/o/issue-fields/512", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PATCH")
		testJSONBodyRaw(t, r, `{"visibility":"restricted","options":[{"id":1,"name":"High","color":"red","priority":1},{"name":"Low","color":"green","priority":2}]}`)
		fmt.Fprint(w, `{"id":512,"node_id":"n","name":"Priority","description":"d","data_type":"single_select","visibility":"all","options":[{"id":1,"name":"High","description":"o","color":"red","priority":1,"created_at":"2025-01-15T10:30:15Z","updated_at":"2025-01-15T10:30:15Z"}],"created_at":"2025-01-15T10:30:15Z","updated_at":"2025-01-15T10:30:15Z"}`)
	})

	ctx := t.Context()
	field, _, err := client.Organizations.UpdateIssueField(ctx, "o", 512, input)
	if err != nil {
		t.Errorf("Organizations.UpdateIssueField returned error: %v", err)
	}

	want := &IssueField{
		ID:          512,
		NodeID:      "n",
		Name:        "Priority",
		Description: new("d"),
		DataType:    "single_select",
		Visibility:  new("all"),
		Options: []*IssueFieldOption{{
			ID:          1,
			Name:        "High",
			Description: new("o"),
			Color:       new("red"),
			Priority:    new(1),
			CreatedAt:   &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
			UpdatedAt:   &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
		}},
		CreatedAt: &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
		UpdatedAt: &Timestamp{time.Date(2025, time.January, 15, 10, 30, 15, 0, time.UTC)},
	}
	if diff := cmp.Diff(want, field); diff != "" {
		t.Errorf("Organizations.UpdateIssueField mismatch (-want +got):\n%v", diff)
	}

	const methodName = "UpdateIssueField"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.UpdateIssueField(ctx, "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.UpdateIssueField(ctx, "o", 512, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_DeleteIssueField(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/issue-fields/512", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Organizations.DeleteIssueField(ctx, "o", 512)
	if err != nil {
		t.Errorf("Organizations.DeleteIssueField returned error: %v", err)
	}

	const methodName = "DeleteIssueField"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Organizations.DeleteIssueField(ctx, "\n", -1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Organizations.DeleteIssueField(ctx, "o", 512)
	})
}
