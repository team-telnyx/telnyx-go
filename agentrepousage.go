// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Where the organization's data lives, usage counts and maintenance.
//
// AgentRepoUsageService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoUsageService] method instead.
type AgentRepoUsageService struct {
	Options []option.RequestOption
}

// NewAgentRepoUsageService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAgentRepoUsageService(opts ...option.RequestOption) (r AgentRepoUsageService) {
	r = AgentRepoUsageService{}
	r.Options = opts
	return
}

// Returns the stored usage of the request's organization: the number of
// namespaces, repositories, object files and stored bytes.
func (r *AgentRepoUsageService) List(ctx context.Context, opts ...option.RequestOption) (res *AgentRepoUsageListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/usage"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns how often each billable operation was counted for the request's
// organization, added up over a time range. The range defaults to the current
// calendar month so far, from to the first of the month at 00:00 UTC; to defaults
// to now. from and to are RFC 3339 times, a to before from or a range over 92 days
// is refused.
func (r *AgentRepoUsageService) GetOperations(ctx context.Context, query AgentRepoUsageGetOperationsParams, opts ...option.RequestOption) (res *AgentRepoUsageGetOperationsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/usage/operations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type AgentRepoUsageListResponse struct {
	Data AgentRepoUsageListResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoUsageListResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoUsageListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoUsageListResponseData struct {
	// How many bytes of object files the organization stores.
	Bytes int64 `json:"bytes"`
	// How many namespaces the organization has.
	Namespaces int64 `json:"namespaces"`
	// How many object files the organization stores; files shared with a fork are one
	// file.
	ObjectFiles int64 `json:"object_files"`
	// How many repositories the organization has.
	Repos int64 `json:"repos"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bytes       respjson.Field
		Namespaces  respjson.Field
		ObjectFiles respjson.Field
		Repos       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoUsageListResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoUsageListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoUsageGetOperationsResponse struct {
	Data AgentRepoUsageGetOperationsResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoUsageGetOperationsResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoUsageGetOperationsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoUsageGetOperationsResponseData struct {
	// The start of the range that was answered, as the query asked or as the default
	// filled it in.
	From time.Time `json:"from" format:"date-time"`
	// One count per billable operation kind.
	Operations AgentRepoUsageGetOperationsResponseDataOperations `json:"operations"`
	// The end of the range that was answered.
	To time.Time `json:"to" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		Operations  respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoUsageGetOperationsResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoUsageGetOperationsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One count per billable operation kind.
type AgentRepoUsageGetOperationsResponseDataOperations struct {
	// How often a token operation was counted in the range.
	Token int64 `json:"token"`
	// How often a repository was cloned in the range.
	Clone int64 `json:"clone"`
	// How often a repository was created in the range.
	Create int64 `json:"create"`
	// How often a repository was deleted in the range.
	Delete int64 `json:"delete"`
	// How often objects were fetched in the range.
	Fetch int64 `json:"fetch"`
	// How often a repository was forked in the range.
	Fork int64 `json:"fork"`
	// How often an import ran in the range.
	Import int64 `json:"import"`
	// How often a pack was pushed in the range.
	Push int64 `json:"push"`
	// How often an object was read in the range.
	Read int64 `json:"read"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Token       respjson.Field
		Clone       respjson.Field
		Create      respjson.Field
		Delete      respjson.Field
		Fetch       respjson.Field
		Fork        respjson.Field
		Import      respjson.Field
		Push        respjson.Field
		Read        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoUsageGetOperationsResponseDataOperations) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoUsageGetOperationsResponseDataOperations) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoUsageGetOperationsParams struct {
	// The start of the range, an RFC 3339 time. Defaults to the first day of the
	// current month at 00:00 UTC.
	From param.Opt[time.Time] `query:"from,omitzero" format:"date-time" json:"-"`
	// The end of the range, an RFC 3339 time. Defaults to now.
	To param.Opt[time.Time] `query:"to,omitzero" format:"date-time" json:"-"`
	paramObj
}

// URLQuery serializes [AgentRepoUsageGetOperationsParams]'s query parameters as
// `url.Values`.
func (r AgentRepoUsageGetOperationsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
