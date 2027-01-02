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

// AIMissionRunService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAIMissionRunService] method instead.
type AIMissionRunService struct {
	Options      []option.RequestOption
	Events       AIMissionRunEventService
	Plan         AIMissionRunPlanService
	TelnyxAgents AIMissionRunTelnyxAgentService
}

// NewAIMissionRunService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAIMissionRunService(opts ...option.RequestOption) (r AIMissionRunService) {
	r = AIMissionRunService{}
	r.Options = opts
	r.Events = NewAIMissionRunEventService(opts...)
	r.Plan = NewAIMissionRunPlanService(opts...)
	r.TelnyxAgents = NewAIMissionRunTelnyxAgentService(opts...)
	return
}

// Starts a new run of the specified mission and returns the created run object.
// Track its progress through the run detail, plan, and events endpoints.
func (r *AIMissionRunService) New(ctx context.Context, missionID string, body AIMissionRunNewParams, opts ...option.RequestOption) (res *MissionRunResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if missionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/runs", missionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the full details of a single run, including its current status. Use this
// to poll an in-flight run or inspect the outcome of a completed one.
func (r *AIMissionRunService) Get(ctx context.Context, runID string, query AIMissionRunGetParams, opts ...option.RequestOption) (res *MissionRunResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.MissionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	if runID == "" {
		err = errors.New("missing required run_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/runs/%s", query.MissionID, runID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates a run's status and/or result and returns the updated run object.
// Typically used by executing agents to report progress or record the final
// outcome.
func (r *AIMissionRunService) Update(ctx context.Context, runID string, params AIMissionRunUpdateParams, opts ...option.RequestOption) (res *MissionRunResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.MissionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	if runID == "" {
		err = errors.New("missing required run_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/runs/%s", params.MissionID, runID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Returns a paginated list of runs for the specified mission, optionally filtered
// by run status, so you can track the mission's execution history over time.
func (r *AIMissionRunService) List(ctx context.Context, missionID string, query AIMissionRunListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[MissionRunData], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if missionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/runs", missionID)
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

// Returns a paginated list of runs for the specified mission, optionally filtered
// by run status, so you can track the mission's execution history over time.
func (r *AIMissionRunService) ListAutoPaging(ctx context.Context, missionID string, query AIMissionRunListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[MissionRunData] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, missionID, query, opts...))
}

// Cancels a running or paused run and returns the updated run object. A cancelled
// run stops executing; start a new run to execute the mission again.
func (r *AIMissionRunService) CancelRun(ctx context.Context, runID string, body AIMissionRunCancelRunParams, opts ...option.RequestOption) (res *MissionRunResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.MissionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	if runID == "" {
		err = errors.New("missing required run_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/runs/%s/cancel", body.MissionID, runID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Returns a paginated list of recent runs across every mission in your
// organization, optionally filtered by run status. Useful for monitoring overall
// mission activity without querying each mission individually.
func (r *AIMissionRunService) ListRuns(ctx context.Context, query AIMissionRunListRunsParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[MissionRunData], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ai/missions/runs"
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

// Returns a paginated list of recent runs across every mission in your
// organization, optionally filtered by run status. Useful for monitoring overall
// mission activity without querying each mission individually.
func (r *AIMissionRunService) ListRunsAutoPaging(ctx context.Context, query AIMissionRunListRunsParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[MissionRunData] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.ListRuns(ctx, query, opts...))
}

// Pauses a currently running run and returns the updated run object. Execution
// halts until the run is resumed.
func (r *AIMissionRunService) PauseRun(ctx context.Context, runID string, body AIMissionRunPauseRunParams, opts ...option.RequestOption) (res *MissionRunResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.MissionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	if runID == "" {
		err = errors.New("missing required run_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/runs/%s/pause", body.MissionID, runID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Resumes a previously paused run and returns the updated run object, letting
// execution continue from where it was paused.
func (r *AIMissionRunService) ResumeRun(ctx context.Context, runID string, body AIMissionRunResumeRunParams, opts ...option.RequestOption) (res *MissionRunResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.MissionID == "" {
		err = errors.New("missing required mission_id parameter")
		return nil, err
	}
	if runID == "" {
		err = errors.New("missing required run_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/missions/%s/runs/%s/resume", body.MissionID, runID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type MissionRunData struct {
	MissionID string    `json:"mission_id" api:"required" format:"uuid"`
	RunID     string    `json:"run_id" api:"required" format:"uuid"`
	StartedAt time.Time `json:"started_at" api:"required" format:"date-time"`
	// Any of "pending", "running", "paused", "succeeded", "failed", "cancelled".
	Status        RunStatus      `json:"status" api:"required"`
	UpdatedAt     time.Time      `json:"updated_at" api:"required" format:"date-time"`
	Error         string         `json:"error"`
	FinishedAt    time.Time      `json:"finished_at" format:"date-time"`
	Input         map[string]any `json:"input"`
	Metadata      map[string]any `json:"metadata"`
	ResultPayload map[string]any `json:"result_payload"`
	ResultSummary string         `json:"result_summary"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MissionID     respjson.Field
		RunID         respjson.Field
		StartedAt     respjson.Field
		Status        respjson.Field
		UpdatedAt     respjson.Field
		Error         respjson.Field
		FinishedAt    respjson.Field
		Input         respjson.Field
		Metadata      respjson.Field
		ResultPayload respjson.Field
		ResultSummary respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MissionRunData) RawJSON() string { return r.JSON.raw }
func (r *MissionRunData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MissionRunResponse struct {
	Data MissionRunData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MissionRunResponse) RawJSON() string { return r.JSON.raw }
func (r *MissionRunResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MissionRunsListResponse struct {
	Data []MissionRunData      `json:"data" api:"required"`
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
func (r MissionRunsListResponse) RawJSON() string { return r.JSON.raw }
func (r *MissionRunsListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RunStatus string

const (
	RunStatusPending   RunStatus = "pending"
	RunStatusRunning   RunStatus = "running"
	RunStatusPaused    RunStatus = "paused"
	RunStatusSucceeded RunStatus = "succeeded"
	RunStatusFailed    RunStatus = "failed"
	RunStatusCancelled RunStatus = "cancelled"
)

type AIMissionRunNewParams struct {
	Input    map[string]any `json:"input,omitzero"`
	Metadata map[string]any `json:"metadata,omitzero"`
	paramObj
}

func (r AIMissionRunNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AIMissionRunNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIMissionRunNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIMissionRunGetParams struct {
	MissionID string `path:"mission_id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type AIMissionRunUpdateParams struct {
	MissionID     string            `path:"mission_id" api:"required" format:"uuid" json:"-"`
	Error         param.Opt[string] `json:"error,omitzero"`
	ResultSummary param.Opt[string] `json:"result_summary,omitzero"`
	Metadata      map[string]any    `json:"metadata,omitzero"`
	ResultPayload map[string]any    `json:"result_payload,omitzero"`
	// Any of "pending", "running", "paused", "succeeded", "failed", "cancelled".
	Status RunStatus `json:"status,omitzero"`
	paramObj
}

func (r AIMissionRunUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AIMissionRunUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIMissionRunUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIMissionRunListParams struct {
	// Page number (1-based)
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Filter results by status.
	Status param.Opt[string] `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIMissionRunListParams]'s query parameters as `url.Values`.
func (r AIMissionRunListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AIMissionRunCancelRunParams struct {
	MissionID string `path:"mission_id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type AIMissionRunListRunsParams struct {
	// Page number (1-based)
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Filter results by status.
	Status param.Opt[string] `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIMissionRunListRunsParams]'s query parameters as
// `url.Values`.
func (r AIMissionRunListRunsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AIMissionRunPauseRunParams struct {
	MissionID string `path:"mission_id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type AIMissionRunResumeRunParams struct {
	MissionID string `path:"mission_id" api:"required" format:"uuid" json:"-"`
	paramObj
}
