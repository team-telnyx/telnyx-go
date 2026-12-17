// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// AIMissionService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAIMissionService] method instead.
type AIMissionService struct {
	Options        []option.RequestOption
	Runs           AIMissionRunService
	KnowledgeBases AIMissionKnowledgeBaseService
	McpServers     AIMissionMcpServerService
	Tools          AIMissionToolService
}

// NewAIMissionService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAIMissionService(opts ...option.RequestOption) (r AIMissionService) {
	r = AIMissionService{}
	r.Options = opts
	r.Runs = NewAIMissionRunService(opts...)
	r.KnowledgeBases = NewAIMissionKnowledgeBaseService(opts...)
	r.McpServers = NewAIMissionMcpServerService(opts...)
	r.Tools = NewAIMissionToolService(opts...)
	return
}

// Creates a new mission definition from the provided configuration and returns the
// created mission. Execute the mission by starting runs against it.
func (r *AIMissionService) New(ctx context.Context, body AIMissionNewParams, opts ...option.RequestOption) (res *MissionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "ai/missions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a mission by ID (includes tools, knowledge_bases, mcp_servers)
func (r *AIMissionService) Get(ctx context.Context, missionID string, opts ...option.RequestOption) (res *MissionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if missionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s", missionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a paginated list of all mission definitions in your organization.
// Missions describe a goal and the tools, knowledge bases, and MCP servers agents
// may use to accomplish it.
func (r *AIMissionService) List(ctx context.Context, query AIMissionListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[MissionData], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ai/missions"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Returns a paginated list of all mission definitions in your organization.
// Missions describe a goal and the tools, knowledge bases, and MCP servers agents
// may use to accomplish it.
func (r *AIMissionService) ListAutoPaging(ctx context.Context, query AIMissionListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[MissionData] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Creates a copy of the specified mission as a new mission definition, so you can
// iterate on its configuration without modifying the original.
func (r *AIMissionService) CloneMission(ctx context.Context, missionID string, opts ...option.RequestOption) (res *AIMissionCloneMissionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if missionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/clone", url.PathEscape(missionID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Permanently deletes the specified mission definition and returns no content on
// success.
func (r *AIMissionService) DeleteMission(ctx context.Context, missionID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if missionID == "" {
		err = errors.New("missing required mission_id parameter")
		return err
	}
	path := fmt.Sprintf("ai/missions/%s", missionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Returns a paginated list of recent events across every mission in your
// organization, optionally filtered by event type. Useful for building activity
// feeds or monitoring dashboards.
func (r *AIMissionService) ListEvents(ctx context.Context, query AIMissionListEventsParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[EventData], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ai/missions/events"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Returns a paginated list of recent events across every mission in your
// organization, optionally filtered by event type. Useful for building activity
// feeds or monitoring dashboards.
func (r *AIMissionService) ListEventsAutoPaging(ctx context.Context, query AIMissionListEventsParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[EventData] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.ListEvents(ctx, query, opts...))
}

// Replaces the specified mission's definition with the provided configuration and
// returns the updated mission.
func (r *AIMissionService) UpdateMission(ctx context.Context, missionID string, body AIMissionUpdateMissionParams, opts ...option.RequestOption) (res *MissionResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if missionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s", missionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

type EventsListResponse struct {
	Data []EventData           `json:"data" api:"required"`
	Meta InferenceMissionsMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r EventsListResponse) RawJSON() string { return r.JSON.raw }
func (r *EventsListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ExecutionMode string

const (
	ExecutionModeExternal ExecutionMode = "external"
	ExecutionModeManaged  ExecutionMode = "managed"
)

type InferenceMissionsMeta struct {
	PageNumber   int64 `json:"page_number" api:"required"`
	PageSize     int64 `json:"page_size" api:"required"`
	TotalPages   int64 `json:"total_pages" api:"required"`
	TotalResults int64 `json:"total_results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber   respjson.Field
		PageSize     respjson.Field
		TotalPages   respjson.Field
		TotalResults respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InferenceMissionsMeta) RawJSON() string { return r.JSON.raw }
func (r *InferenceMissionsMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MissionData struct {
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Any of "external", "managed".
	ExecutionMode ExecutionMode  `json:"execution_mode" api:"required"`
	MissionID     string         `json:"mission_id" api:"required" format:"uuid"`
	Name          string         `json:"name" api:"required"`
	UpdatedAt     time.Time      `json:"updated_at" api:"required" format:"date-time"`
	Description   string         `json:"description"`
	Instructions  string         `json:"instructions"`
	Metadata      map[string]any `json:"metadata"`
	Model         string         `json:"model"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt     respjson.Field
		ExecutionMode respjson.Field
		MissionID     respjson.Field
		Name          respjson.Field
		UpdatedAt     respjson.Field
		Description   respjson.Field
		Instructions  respjson.Field
		Metadata      respjson.Field
		Model         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MissionData) RawJSON() string { return r.JSON.raw }
func (r *MissionData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MissionResponse struct {
	Data MissionData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MissionResponse) RawJSON() string { return r.JSON.raw }
func (r *MissionResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIMissionCloneMissionResponse = any

type AIMissionNewParams struct {
	Name         string            `json:"name" api:"required"`
	Description  param.Opt[string] `json:"description,omitzero"`
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	Model        param.Opt[string] `json:"model,omitzero"`
	// Any of "external", "managed".
	ExecutionMode ExecutionMode  `json:"execution_mode,omitzero"`
	Metadata      map[string]any `json:"metadata,omitzero"`
	paramObj
}

func (r AIMissionNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AIMissionNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIMissionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIMissionListParams struct {
	// Page number (1-based)
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIMissionListParams]'s query parameters as `url.Values`.
func (r AIMissionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AIMissionListEventsParams struct {
	// Page number (1-based)
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Filter results by type.
	Type param.Opt[string] `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIMissionListEventsParams]'s query parameters as
// `url.Values`.
func (r AIMissionListEventsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AIMissionUpdateMissionParams struct {
	Description  param.Opt[string] `json:"description,omitzero"`
	Instructions param.Opt[string] `json:"instructions,omitzero"`
	Model        param.Opt[string] `json:"model,omitzero"`
	Name         param.Opt[string] `json:"name,omitzero"`
	// Any of "external", "managed".
	ExecutionMode ExecutionMode  `json:"execution_mode,omitzero"`
	Metadata      map[string]any `json:"metadata,omitzero"`
	paramObj
}

func (r AIMissionUpdateMissionParams) MarshalJSON() (data []byte, err error) {
	type shadow AIMissionUpdateMissionParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIMissionUpdateMissionParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
