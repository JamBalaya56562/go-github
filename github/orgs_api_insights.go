// Copyright 2026 The go-github AUTHORS. All rights reserved.
//
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package github

import (
	"context"
	"fmt"
	"time"
)

// APIInsightsSummaryStats represents the overall statistics of API requests made within an organization.
type APIInsightsSummaryStats struct {
	TotalRequestCount       *int64 `json:"total_request_count,omitempty"`
	RateLimitedRequestCount *int64 `json:"rate_limited_request_count,omitempty"`
}

// APIInsightsTimeStats represents the statistics of API requests made within
// an organization during one increment of time.
type APIInsightsTimeStats struct {
	Timestamp               *Timestamp `json:"timestamp,omitempty"`
	TotalRequestCount       *int64     `json:"total_request_count,omitempty"`
	RateLimitedRequestCount *int64     `json:"rate_limited_request_count,omitempty"`
}

// APIInsightsSubjectStats represents the statistics of API requests made by a subject within an organization.
// A subject is a user or a GitHub App.
type APIInsightsSubjectStats struct {
	SubjectType              *string    `json:"subject_type,omitempty"`
	SubjectName              *string    `json:"subject_name,omitempty"`
	SubjectID                *int64     `json:"subject_id,omitempty"`
	TotalRequestCount        *int64     `json:"total_request_count,omitempty"`
	RateLimitedRequestCount  *int64     `json:"rate_limited_request_count,omitempty"`
	LastRateLimitedTimestamp *Timestamp `json:"last_rate_limited_timestamp,omitempty"`
	LastRequestTimestamp     *Timestamp `json:"last_request_timestamp,omitempty"`
}

// APIInsightsUserStats represents the statistics of API requests made by a user
// within an organization with one type of access.
type APIInsightsUserStats struct {
	ActorType                *string    `json:"actor_type,omitempty"`
	ActorName                *string    `json:"actor_name,omitempty"`
	ActorID                  *int64     `json:"actor_id,omitempty"`
	IntegrationID            *int64     `json:"integration_id,omitempty"`
	OAuthApplicationID       *int64     `json:"oauth_application_id,omitempty"`
	TotalRequestCount        *int64     `json:"total_request_count,omitempty"`
	RateLimitedRequestCount  *int64     `json:"rate_limited_request_count,omitempty"`
	LastRateLimitedTimestamp *Timestamp `json:"last_rate_limited_timestamp,omitempty"`
	LastRequestTimestamp     *Timestamp `json:"last_request_timestamp,omitempty"`
}

// APIInsightsRouteStats represents the statistics of API requests made by an actor to one route.
type APIInsightsRouteStats struct {
	HTTPMethod *string `json:"http_method,omitempty"`
	// APIRoute is the route template of the API path.
	APIRoute                 *string    `json:"api_route,omitempty"`
	TotalRequestCount        *int64     `json:"total_request_count,omitempty"`
	RateLimitedRequestCount  *int64     `json:"rate_limited_request_count,omitempty"`
	LastRateLimitedTimestamp *Timestamp `json:"last_rate_limited_timestamp,omitempty"`
	LastRequestTimestamp     *Timestamp `json:"last_request_timestamp,omitempty"`
}

// APIInsightsSummaryStatsOptions specifies the parameters to the
// OrganizationsService.GetAPIInsightsSummaryStats, OrganizationsService.GetAPIInsightsSummaryStatsByUser
// and OrganizationsService.GetAPIInsightsSummaryStatsByActor methods.
type APIInsightsSummaryStatsOptions struct {
	// MinTimestamp is the start of the time frame to query. It is required.
	MinTimestamp time.Time `url:"min_timestamp"`
	// MaxTimestamp is the end of the time frame to query.
	MaxTimestamp *time.Time `url:"max_timestamp,omitempty"`
}

// APIInsightsTimeStatsOptions specifies the parameters to the
// OrganizationsService.GetAPIInsightsTimeStats, OrganizationsService.GetAPIInsightsTimeStatsByUser
// and OrganizationsService.GetAPIInsightsTimeStatsByActor methods.
type APIInsightsTimeStatsOptions struct {
	// MinTimestamp is the start of the time frame to query. It is required.
	MinTimestamp time.Time `url:"min_timestamp"`
	// MaxTimestamp is the end of the time frame to query.
	MaxTimestamp *time.Time `url:"max_timestamp,omitempty"`
	// TimestampIncrement is the increment of time used to break down the results,
	// such as 5m, 10m or 1h. It is required.
	TimestampIncrement string `url:"timestamp_increment"`
}

// ListAPIInsightsSubjectStatsOptions specifies the parameters to the
// OrganizationsService.ListAPIInsightsSubjectStats method.
type ListAPIInsightsSubjectStatsOptions struct {
	// MinTimestamp is the start of the time frame to query. It is required.
	MinTimestamp time.Time `url:"min_timestamp"`
	// MaxTimestamp is the end of the time frame to query.
	MaxTimestamp *time.Time `url:"max_timestamp,omitempty"`
	// Sort specifies the properties to sort the results by.
	// Possible values are: last_rate_limited_timestamp, last_request_timestamp, rate_limited_request_count,
	// subject_name, total_request_count. Default: total_request_count.
	Sort []string `url:"sort,omitempty"`
	// Direction specifies the direction to sort the results by. Possible values are: asc, desc. Default: desc.
	Direction string `url:"direction,omitempty"`
	// SubjectNameSubstring filters the results to those whose subject name contains the substring. It is case-insensitive.
	SubjectNameSubstring string `url:"subject_name_substring,omitempty"`

	ListOptions
}

// ListAPIInsightsUserStatsOptions specifies the parameters to the
// OrganizationsService.ListAPIInsightsUserStats method.
type ListAPIInsightsUserStatsOptions struct {
	// MinTimestamp is the start of the time frame to query. It is required.
	MinTimestamp time.Time `url:"min_timestamp"`
	// MaxTimestamp is the end of the time frame to query.
	MaxTimestamp *time.Time `url:"max_timestamp,omitempty"`
	// Sort specifies the properties to sort the results by.
	// Possible values are: last_rate_limited_timestamp, last_request_timestamp, rate_limited_request_count,
	// subject_name, total_request_count. Default: total_request_count.
	Sort []string `url:"sort,omitempty"`
	// Direction specifies the direction to sort the results by. Possible values are: asc, desc. Default: desc.
	Direction string `url:"direction,omitempty"`
	// ActorNameSubstring filters the results to those whose actor name contains the substring. It is case-insensitive.
	ActorNameSubstring string `url:"actor_name_substring,omitempty"`

	ListOptions
}

// ListAPIInsightsRouteStatsByActorOptions specifies the parameters to the
// OrganizationsService.ListAPIInsightsRouteStatsByActor method.
type ListAPIInsightsRouteStatsByActorOptions struct {
	// MinTimestamp is the start of the time frame to query. It is required.
	MinTimestamp time.Time `url:"min_timestamp"`
	// MaxTimestamp is the end of the time frame to query.
	MaxTimestamp *time.Time `url:"max_timestamp,omitempty"`
	// Sort specifies the properties to sort the results by.
	// Possible values are: last_rate_limited_timestamp, last_request_timestamp, rate_limited_request_count,
	// http_method, api_route, total_request_count. Default: total_request_count.
	Sort []string `url:"sort,omitempty"`
	// Direction specifies the direction to sort the results by. Possible values are: asc, desc. Default: desc.
	Direction string `url:"direction,omitempty"`
	// APIRouteSubstring filters the results to those whose API route contains the substring. It is case-insensitive.
	APIRouteSubstring string `url:"api_route_substring,omitempty"`

	ListOptions
}

// GetAPIInsightsSummaryStats gets the overall statistics of API requests made within an organization
// by all users and apps.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-summary-stats
//
//meta:operation GET /orgs/{org}/insights/api/summary-stats
func (s *OrganizationsService) GetAPIInsightsSummaryStats(ctx context.Context, org string, opts *APIInsightsSummaryStatsOptions) (*APIInsightsSummaryStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/summary-stats", org)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats *APIInsightsSummaryStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// GetAPIInsightsSummaryStatsByUser gets the overall statistics of API requests made within an organization by a user.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-summary-stats-by-user
//
//meta:operation GET /orgs/{org}/insights/api/summary-stats/users/{user_id}
func (s *OrganizationsService) GetAPIInsightsSummaryStatsByUser(ctx context.Context, org string, userID int64, opts *APIInsightsSummaryStatsOptions) (*APIInsightsSummaryStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/summary-stats/users/%v", org, userID)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats *APIInsightsSummaryStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// GetAPIInsightsSummaryStatsByActor gets the overall statistics of API requests made within an organization
// by a specific actor.
//
// Possible values for actorType are: installation, classic_pat, fine_grained_pat, oauth_app, github_app_user_to_server.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-summary-stats-by-actor
//
//meta:operation GET /orgs/{org}/insights/api/summary-stats/{actor_type}/{actor_id}
func (s *OrganizationsService) GetAPIInsightsSummaryStatsByActor(ctx context.Context, org, actorType string, actorID int64, opts *APIInsightsSummaryStatsOptions) (*APIInsightsSummaryStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/summary-stats/%v/%v", org, actorType, actorID)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats *APIInsightsSummaryStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// GetAPIInsightsTimeStats gets the statistics of API requests made within an organization,
// broken down by time.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-time-stats
//
//meta:operation GET /orgs/{org}/insights/api/time-stats
func (s *OrganizationsService) GetAPIInsightsTimeStats(ctx context.Context, org string, opts *APIInsightsTimeStatsOptions) ([]*APIInsightsTimeStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/time-stats", org)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats []*APIInsightsTimeStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// GetAPIInsightsTimeStatsByUser gets the statistics of API requests made within an organization
// by a user, broken down by time.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-time-stats-by-user
//
//meta:operation GET /orgs/{org}/insights/api/time-stats/users/{user_id}
func (s *OrganizationsService) GetAPIInsightsTimeStatsByUser(ctx context.Context, org string, userID int64, opts *APIInsightsTimeStatsOptions) ([]*APIInsightsTimeStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/time-stats/users/%v", org, userID)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats []*APIInsightsTimeStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// GetAPIInsightsTimeStatsByActor gets the statistics of API requests made within an organization
// by a specific actor, broken down by time.
//
// Possible values for actorType are: installation, classic_pat, fine_grained_pat, oauth_app, github_app_user_to_server.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-time-stats-by-actor
//
//meta:operation GET /orgs/{org}/insights/api/time-stats/{actor_type}/{actor_id}
func (s *OrganizationsService) GetAPIInsightsTimeStatsByActor(ctx context.Context, org, actorType string, actorID int64, opts *APIInsightsTimeStatsOptions) ([]*APIInsightsTimeStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/time-stats/%v/%v", org, actorType, actorID)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats []*APIInsightsTimeStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListAPIInsightsSubjectStats lists the statistics of API requests made within an organization
// for all subjects. Subjects can be users or GitHub Apps.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-subject-stats
//
//meta:operation GET /orgs/{org}/insights/api/subject-stats
func (s *OrganizationsService) ListAPIInsightsSubjectStats(ctx context.Context, org string, opts *ListAPIInsightsSubjectStatsOptions) ([]*APIInsightsSubjectStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/subject-stats", org)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats []*APIInsightsSubjectStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListAPIInsightsUserStats lists the statistics of API requests made within an organization
// by a user, broken down by the type of access.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-user-stats
//
//meta:operation GET /orgs/{org}/insights/api/user-stats/{user_id}
func (s *OrganizationsService) ListAPIInsightsUserStats(ctx context.Context, org string, userID int64, opts *ListAPIInsightsUserStatsOptions) ([]*APIInsightsUserStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/user-stats/%v", org, userID)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats []*APIInsightsUserStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}

// ListAPIInsightsRouteStatsByActor lists the statistics of API requests made within an organization
// by a specific actor, broken down by route.
//
// Possible values for actorType are: installation, classic_pat, fine_grained_pat, oauth_app, github_app_user_to_server.
//
// GitHub API docs: https://docs.github.com/rest/orgs/api-insights?apiVersion=2022-11-28#get-route-stats-by-actor
//
//meta:operation GET /orgs/{org}/insights/api/route-stats/{actor_type}/{actor_id}
func (s *OrganizationsService) ListAPIInsightsRouteStatsByActor(ctx context.Context, org, actorType string, actorID int64, opts *ListAPIInsightsRouteStatsByActorOptions) ([]*APIInsightsRouteStats, *Response, error) {
	u := fmt.Sprintf("orgs/%v/insights/api/route-stats/%v/%v", org, actorType, actorID)

	u, err := addOptions(u, opts)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, nil, err
	}

	var stats []*APIInsightsRouteStats
	resp, err := s.client.Do(req, &stats)
	if err != nil {
		return nil, resp, err
	}

	return stats, resp, nil
}
