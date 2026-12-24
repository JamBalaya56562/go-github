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

func TestOrganizationsService_GetAPIInsightsSummaryStats(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/summary-stats", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"min_timestamp": "2024-09-01T00:00:00Z", "max_timestamp": "2024-09-02T00:00:00Z"})
		fmt.Fprint(w, `{"total_request_count":5,"rate_limited_request_count":2}`)
	})

	ctx := t.Context()
	opts := &APIInsightsSummaryStatsOptions{
		MinTimestamp: time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		MaxTimestamp: new(time.Date(2024, time.September, 2, 0, 0, 0, 0, time.UTC)),
	}
	stats, _, err := client.Organizations.GetAPIInsightsSummaryStats(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.GetAPIInsightsSummaryStats returned error: %v", err)
	}

	want := &APIInsightsSummaryStats{TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2))}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.GetAPIInsightsSummaryStats mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetAPIInsightsSummaryStats"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.GetAPIInsightsSummaryStats(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.GetAPIInsightsSummaryStats(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_GetAPIInsightsSummaryStatsByUser(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/summary-stats/users/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"min_timestamp": "2024-09-01T00:00:00Z", "max_timestamp": "2024-09-02T00:00:00Z"})
		fmt.Fprint(w, `{"total_request_count":5,"rate_limited_request_count":2}`)
	})

	ctx := t.Context()
	opts := &APIInsightsSummaryStatsOptions{
		MinTimestamp: time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		MaxTimestamp: new(time.Date(2024, time.September, 2, 0, 0, 0, 0, time.UTC)),
	}
	stats, _, err := client.Organizations.GetAPIInsightsSummaryStatsByUser(ctx, "o", 1, opts)
	if err != nil {
		t.Errorf("Organizations.GetAPIInsightsSummaryStatsByUser returned error: %v", err)
	}

	want := &APIInsightsSummaryStats{TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2))}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.GetAPIInsightsSummaryStatsByUser mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetAPIInsightsSummaryStatsByUser"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.GetAPIInsightsSummaryStatsByUser(ctx, "\n", 1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.GetAPIInsightsSummaryStatsByUser(ctx, "o", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_GetAPIInsightsSummaryStatsByActor(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/summary-stats/oauth_app/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"min_timestamp": "2024-09-01T00:00:00Z", "max_timestamp": "2024-09-02T00:00:00Z"})
		fmt.Fprint(w, `{"total_request_count":5,"rate_limited_request_count":2}`)
	})

	ctx := t.Context()
	opts := &APIInsightsSummaryStatsOptions{
		MinTimestamp: time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		MaxTimestamp: new(time.Date(2024, time.September, 2, 0, 0, 0, 0, time.UTC)),
	}
	stats, _, err := client.Organizations.GetAPIInsightsSummaryStatsByActor(ctx, "o", "oauth_app", 1, opts)
	if err != nil {
		t.Errorf("Organizations.GetAPIInsightsSummaryStatsByActor returned error: %v", err)
	}

	want := &APIInsightsSummaryStats{TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2))}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.GetAPIInsightsSummaryStatsByActor mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetAPIInsightsSummaryStatsByActor"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.GetAPIInsightsSummaryStatsByActor(ctx, "\n", "\n", 1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.GetAPIInsightsSummaryStatsByActor(ctx, "o", "oauth_app", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_GetAPIInsightsTimeStats(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/time-stats", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"min_timestamp": "2024-09-01T00:00:00Z", "max_timestamp": "2024-09-02T00:00:00Z", "timestamp_increment": "1h"})
		fmt.Fprint(w, `[{"timestamp":"2024-09-18T15:43:03Z","total_request_count":5,"rate_limited_request_count":2}]`)
	})

	ctx := t.Context()
	opts := &APIInsightsTimeStatsOptions{
		MinTimestamp:       time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		MaxTimestamp:       new(time.Date(2024, time.September, 2, 0, 0, 0, 0, time.UTC)),
		TimestampIncrement: "1h",
	}
	stats, _, err := client.Organizations.GetAPIInsightsTimeStats(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.GetAPIInsightsTimeStats returned error: %v", err)
	}

	want := []*APIInsightsTimeStats{{Timestamp: &Timestamp{time.Date(2024, time.September, 18, 15, 43, 3, 0, time.UTC)}, TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2))}}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.GetAPIInsightsTimeStats mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetAPIInsightsTimeStats"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.GetAPIInsightsTimeStats(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.GetAPIInsightsTimeStats(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_GetAPIInsightsTimeStatsByUser(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/time-stats/users/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"min_timestamp": "2024-09-01T00:00:00Z", "max_timestamp": "2024-09-02T00:00:00Z", "timestamp_increment": "1h"})
		fmt.Fprint(w, `[{"timestamp":"2024-09-18T15:43:03Z","total_request_count":5,"rate_limited_request_count":2}]`)
	})

	ctx := t.Context()
	opts := &APIInsightsTimeStatsOptions{
		MinTimestamp:       time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		MaxTimestamp:       new(time.Date(2024, time.September, 2, 0, 0, 0, 0, time.UTC)),
		TimestampIncrement: "1h",
	}
	stats, _, err := client.Organizations.GetAPIInsightsTimeStatsByUser(ctx, "o", 1, opts)
	if err != nil {
		t.Errorf("Organizations.GetAPIInsightsTimeStatsByUser returned error: %v", err)
	}

	want := []*APIInsightsTimeStats{{Timestamp: &Timestamp{time.Date(2024, time.September, 18, 15, 43, 3, 0, time.UTC)}, TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2))}}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.GetAPIInsightsTimeStatsByUser mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetAPIInsightsTimeStatsByUser"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.GetAPIInsightsTimeStatsByUser(ctx, "\n", 1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.GetAPIInsightsTimeStatsByUser(ctx, "o", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_GetAPIInsightsTimeStatsByActor(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/time-stats/oauth_app/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"min_timestamp": "2024-09-01T00:00:00Z", "max_timestamp": "2024-09-02T00:00:00Z", "timestamp_increment": "1h"})
		fmt.Fprint(w, `[{"timestamp":"2024-09-18T15:43:03Z","total_request_count":5,"rate_limited_request_count":2}]`)
	})

	ctx := t.Context()
	opts := &APIInsightsTimeStatsOptions{
		MinTimestamp:       time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		MaxTimestamp:       new(time.Date(2024, time.September, 2, 0, 0, 0, 0, time.UTC)),
		TimestampIncrement: "1h",
	}
	stats, _, err := client.Organizations.GetAPIInsightsTimeStatsByActor(ctx, "o", "oauth_app", 1, opts)
	if err != nil {
		t.Errorf("Organizations.GetAPIInsightsTimeStatsByActor returned error: %v", err)
	}

	want := []*APIInsightsTimeStats{{Timestamp: &Timestamp{time.Date(2024, time.September, 18, 15, 43, 3, 0, time.UTC)}, TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2))}}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.GetAPIInsightsTimeStatsByActor mismatch (-want +got):\n%v", diff)
	}

	const methodName = "GetAPIInsightsTimeStatsByActor"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.GetAPIInsightsTimeStatsByActor(ctx, "\n", "\n", 1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.GetAPIInsightsTimeStatsByActor(ctx, "o", "oauth_app", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_ListAPIInsightsSubjectStats(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/subject-stats", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		want := "direction=asc&min_timestamp=2024-09-01T00%3A00%3A00Z&page=2&sort=subject_name&sort=total_request_count&subject_name_substring=x"
		if got := r.URL.Query().Encode(); got != want {
			t.Errorf("Request query = %v, want %v", got, want)
		}
		fmt.Fprint(w, `[{"subject_type":"installation","subject_name":"n","subject_id":3,"total_request_count":5,"rate_limited_request_count":2,"last_rate_limited_timestamp":null,"last_request_timestamp":"2024-09-18T15:43:03Z"}]`)
	})

	ctx := t.Context()
	opts := &ListAPIInsightsSubjectStatsOptions{
		MinTimestamp:         time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		Sort:                 []string{"subject_name", "total_request_count"},
		Direction:            "asc",
		SubjectNameSubstring: "x",
		ListOptions:          ListOptions{Page: 2},
	}
	stats, _, err := client.Organizations.ListAPIInsightsSubjectStats(ctx, "o", opts)
	if err != nil {
		t.Errorf("Organizations.ListAPIInsightsSubjectStats returned error: %v", err)
	}

	want := []*APIInsightsSubjectStats{{SubjectType: new("installation"), SubjectName: new("n"), SubjectID: new(int64(3)), TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2)), LastRequestTimestamp: &Timestamp{time.Date(2024, time.September, 18, 15, 43, 3, 0, time.UTC)}}}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.ListAPIInsightsSubjectStats mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListAPIInsightsSubjectStats"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListAPIInsightsSubjectStats(ctx, "\n", opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListAPIInsightsSubjectStats(ctx, "o", opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_ListAPIInsightsUserStats(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/user-stats/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		want := "actor_name_substring=x&direction=asc&min_timestamp=2024-09-01T00%3A00%3A00Z&page=2&sort=subject_name&sort=total_request_count"
		if got := r.URL.Query().Encode(); got != want {
			t.Errorf("Request query = %v, want %v", got, want)
		}
		fmt.Fprint(w, `[{"actor_type":"oauth_app","actor_name":"n","actor_id":3,"integration_id":null,"oauth_application_id":4,"total_request_count":5,"rate_limited_request_count":2,"last_rate_limited_timestamp":null,"last_request_timestamp":"2024-09-18T15:43:03Z"}]`)
	})

	ctx := t.Context()
	opts := &ListAPIInsightsUserStatsOptions{
		MinTimestamp:       time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		Sort:               []string{"subject_name", "total_request_count"},
		Direction:          "asc",
		ActorNameSubstring: "x",
		ListOptions:        ListOptions{Page: 2},
	}
	stats, _, err := client.Organizations.ListAPIInsightsUserStats(ctx, "o", 1, opts)
	if err != nil {
		t.Errorf("Organizations.ListAPIInsightsUserStats returned error: %v", err)
	}

	want := []*APIInsightsUserStats{{ActorType: new("oauth_app"), ActorName: new("n"), ActorID: new(int64(3)), OAuthApplicationID: new(int64(4)), TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2)), LastRequestTimestamp: &Timestamp{time.Date(2024, time.September, 18, 15, 43, 3, 0, time.UTC)}}}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.ListAPIInsightsUserStats mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListAPIInsightsUserStats"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListAPIInsightsUserStats(ctx, "\n", 1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListAPIInsightsUserStats(ctx, "o", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}

func TestOrganizationsService_ListAPIInsightsRouteStatsByActor(t *testing.T) {
	t.Parallel()
	client, mux, _ := setup(t)

	mux.HandleFunc("/orgs/o/insights/api/route-stats/oauth_app/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		want := "api_route_substring=x&direction=asc&min_timestamp=2024-09-01T00%3A00%3A00Z&page=2&sort=api_route&sort=total_request_count"
		if got := r.URL.Query().Encode(); got != want {
			t.Errorf("Request query = %v, want %v", got, want)
		}
		fmt.Fprint(w, `[{"http_method":"GET","api_route":"/user","total_request_count":5,"rate_limited_request_count":2,"last_rate_limited_timestamp":null,"last_request_timestamp":"2024-09-18T15:43:03Z"}]`)
	})

	ctx := t.Context()
	opts := &ListAPIInsightsRouteStatsByActorOptions{
		MinTimestamp:      time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC),
		Sort:              []string{"api_route", "total_request_count"},
		Direction:         "asc",
		APIRouteSubstring: "x",
		ListOptions:       ListOptions{Page: 2},
	}
	stats, _, err := client.Organizations.ListAPIInsightsRouteStatsByActor(ctx, "o", "oauth_app", 1, opts)
	if err != nil {
		t.Errorf("Organizations.ListAPIInsightsRouteStatsByActor returned error: %v", err)
	}

	want := []*APIInsightsRouteStats{{HTTPMethod: new("GET"), APIRoute: new("/user"), TotalRequestCount: new(int64(5)), RateLimitedRequestCount: new(int64(2)), LastRequestTimestamp: &Timestamp{time.Date(2024, time.September, 18, 15, 43, 3, 0, time.UTC)}}}
	if diff := cmp.Diff(want, stats); diff != "" {
		t.Errorf("Organizations.ListAPIInsightsRouteStatsByActor mismatch (-want +got):\n%v", diff)
	}

	const methodName = "ListAPIInsightsRouteStatsByActor"
	testBadOptions(t, methodName, func() (err error) {
		_, _, err = client.Organizations.ListAPIInsightsRouteStatsByActor(ctx, "\n", "\n", 1, opts)
		return err
	})

	testNewRequestAndDoFailure(t, methodName, client, func() (*Response, error) {
		got, resp, err := client.Organizations.ListAPIInsightsRouteStatsByActor(ctx, "o", "oauth_app", 1, opts)
		if got != nil {
			t.Errorf("testNewRequestAndDoFailure %v = %#v, want nil", methodName, got)
		}
		return resp, err
	})
}
