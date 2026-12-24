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

func TestIssuesService_ListIssueFieldValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"page": "2"})
		fmt.Fprint(w, `[{"issue_field_id":2,"issue_field_name":"Priority","node_id":"n2","data_type":"single_select","value":"High","single_select_option":{"id":1,"name":"High","color":"red"}},{"issue_field_id":5,"issue_field_name":"Areas","node_id":"n5","data_type":"multi_select","value":"API,Docs","multi_select_options":[{"id":3,"name":"API","color":"blue"},{"id":4,"name":"Docs","color":"green"}]}]`)
	})

	ctx := t.Context()
	opts := &ListOptions{Page: 2}
	values, _, err := client.Issues.ListIssueFieldValues(ctx, "o", "r", 1, opts)
	if err != nil {
		t.Errorf("Issues.ListIssueFieldValues returned error: %v", err)
	}

	want := []*IssueFieldValue{
		{
			IssueFieldID:       2,
			IssueFieldName:     new("Priority"),
			NodeID:             "n2",
			DataType:           "single_select",
			Value:              "High",
			SingleSelectOption: &IssueFieldValueSingleSelectOption{ID: 1, Name: "High", Color: "red"},
		},
		{
			IssueFieldID:   5,
			IssueFieldName: new("Areas"),
			NodeID:         "n5",
			DataType:       "multi_select",
			Value:          "API,Docs",
			MultiSelectOptions: []*IssueFieldValueMultiSelectOption{
				{ID: 3, Name: "API", Color: "blue"},
				{ID: 4, Name: "Docs", Color: "green"},
			},
		},
	}
	if diff := cmp.Diff(want, values); diff != "" {
		t.Errorf("Issues.ListIssueFieldValues mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListIssueFieldValues"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.ListIssueFieldValues(ctx, "\n", "\n", -1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.ListIssueFieldValues(ctx, "o", "r", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_AddIssueFieldValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := IssueFieldValuesRequest{IssueFieldValues: []*IssueRequestFieldValue{
		{FieldID: 2, Value: "High"},
		{FieldID: 5, Value: []string{"API", "Docs"}},
	}}

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		testJSONBodyRaw(t, r, `{"issue_field_values":[{"field_id":2,"value":"High"},{"field_id":5,"value":["API","Docs"]}]}`)
		fmt.Fprint(w, `[{"issue_field_id":2,"issue_field_name":"Priority","node_id":"n2","data_type":"single_select","value":"High","single_select_option":{"id":1,"name":"High","color":"red"}},{"issue_field_id":5,"issue_field_name":"Areas","node_id":"n5","data_type":"multi_select","value":"API,Docs","multi_select_options":[{"id":3,"name":"API","color":"blue"},{"id":4,"name":"Docs","color":"green"}]}]`)
	})

	ctx := t.Context()
	values, _, err := client.Issues.AddIssueFieldValues(ctx, "o", "r", 1, input)
	if err != nil {
		t.Errorf("Issues.AddIssueFieldValues returned error: %v", err)
	}

	want := []*IssueFieldValue{
		{
			IssueFieldID:       2,
			IssueFieldName:     new("Priority"),
			NodeID:             "n2",
			DataType:           "single_select",
			Value:              "High",
			SingleSelectOption: &IssueFieldValueSingleSelectOption{ID: 1, Name: "High", Color: "red"},
		},
		{
			IssueFieldID:   5,
			IssueFieldName: new("Areas"),
			NodeID:         "n5",
			DataType:       "multi_select",
			Value:          "API,Docs",
			MultiSelectOptions: []*IssueFieldValueMultiSelectOption{
				{ID: 3, Name: "API", Color: "blue"},
				{ID: 4, Name: "Docs", Color: "green"},
			},
		},
	}
	if diff := cmp.Diff(want, values); diff != "" {
		t.Errorf("Issues.AddIssueFieldValues mismatch (-want +got):\n%v", diff)
	}

	const methodName = "AddIssueFieldValues"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.AddIssueFieldValues(ctx, "\n", "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.AddIssueFieldValues(ctx, "o", "r", 1, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_SetIssueFieldValues(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	input := IssueFieldValuesRequest{IssueFieldValues: []*IssueRequestFieldValue{}}

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		testJSONBodyRaw(t, r, `{"issue_field_values":[]}`)
		fmt.Fprint(w, `[{"issue_field_id":2,"issue_field_name":"Priority","node_id":"n2","data_type":"single_select","value":"High","single_select_option":{"id":1,"name":"High","color":"red"}},{"issue_field_id":5,"issue_field_name":"Areas","node_id":"n5","data_type":"multi_select","value":"API,Docs","multi_select_options":[{"id":3,"name":"API","color":"blue"},{"id":4,"name":"Docs","color":"green"}]}]`)
	})

	ctx := t.Context()
	values, _, err := client.Issues.SetIssueFieldValues(ctx, "o", "r", 1, input)
	if err != nil {
		t.Errorf("Issues.SetIssueFieldValues returned error: %v", err)
	}

	want := []*IssueFieldValue{
		{
			IssueFieldID:       2,
			IssueFieldName:     new("Priority"),
			NodeID:             "n2",
			DataType:           "single_select",
			Value:              "High",
			SingleSelectOption: &IssueFieldValueSingleSelectOption{ID: 1, Name: "High", Color: "red"},
		},
		{
			IssueFieldID:   5,
			IssueFieldName: new("Areas"),
			NodeID:         "n5",
			DataType:       "multi_select",
			Value:          "API,Docs",
			MultiSelectOptions: []*IssueFieldValueMultiSelectOption{
				{ID: 3, Name: "API", Color: "blue"},
				{ID: 4, Name: "Docs", Color: "green"},
			},
		},
	}
	if diff := cmp.Diff(want, values); diff != "" {
		t.Errorf("Issues.SetIssueFieldValues mismatch (-want +got):\n%v", diff)
	}

	const methodName = "SetIssueFieldValues"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Issues.SetIssueFieldValues(ctx, "\n", "\n", -1, input)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Issues.SetIssueFieldValues(ctx, "o", "r", 1, input)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestIssuesService_DeleteIssueFieldValue(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/repos/o/r/issues/1/issue-field-values/512", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	ctx := t.Context()
	_, err := client.Issues.DeleteIssueFieldValue(ctx, "o", "r", 1, 512)
	if err != nil {
		t.Errorf("Issues.DeleteIssueFieldValue returned error: %v", err)
	}

	const methodName = "DeleteIssueFieldValue"
	testBadOptions(t, methodName, func() (err error) {
		_, err = client.Issues.DeleteIssueFieldValue(ctx, "\n", "\n", -1, -1)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		return client.Issues.DeleteIssueFieldValue(ctx, "o", "r", 1, 512)
	})
}
