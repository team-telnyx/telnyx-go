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

// Push and import events, and their signed webhook delivery.
//
// AgentRepoService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoService] method instead.
type AgentRepoService struct {
	Options []option.RequestOption
	// Where the organization's data lives, usage counts and maintenance.
	Maintenance AgentRepoMaintenanceService
	// Groups of repositories in an organization.
	Namespaces AgentRepoNamespaceService
	// Where the organization's data lives, usage counts and maintenance.
	Storage AgentRepoStorageService
	// Where the organization's data lives, usage counts and maintenance.
	Usage AgentRepoUsageService
	// Push and import events, and their signed webhook delivery.
	Webhook AgentRepoWebhookService
}

// NewAgentRepoService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAgentRepoService(opts ...option.RequestOption) (r AgentRepoService) {
	r = AgentRepoService{}
	r.Options = opts
	r.Maintenance = NewAgentRepoMaintenanceService(opts...)
	r.Namespaces = NewAgentRepoNamespaceService(opts...)
	r.Storage = NewAgentRepoStorageService(opts...)
	r.Usage = NewAgentRepoUsageService(opts...)
	r.Webhook = NewAgentRepoWebhookService(opts...)
	return
}

// Returns the organization's events oldest first, paged with a cursor. limit is 1
// to 200 and defaults to 50.
func (r *AgentRepoService) GetEvents(ctx context.Context, query AgentRepoGetEventsParams, opts ...option.RequestOption) (res *AgentRepoGetEventsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/events"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type Envelope struct {
	Data any  `json:"data" api:"required"`
	Meta Meta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Envelope) RawJSON() string { return r.JSON.raw }
func (r *Envelope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoGetEventsResponse struct {
	Data []AgentRepoGetEventsResponseData `json:"data"`
	Meta Meta                             `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoGetEventsResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoGetEventsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoGetEventsResponseData struct {
	// The event id, for example evt_test0000000000000000000000.
	ID string `json:"id"`
	// The namespace the event is about.
	Namespace string `json:"namespace"`
	// When the event happened.
	OccurredAt time.Time `json:"occurred_at" format:"date-time"`
	// Type-specific details of the event.
	Payload map[string]any `json:"payload"`
	// The repository the event is about.
	Repo string `json:"repo"`
	// What happened, for example repo.pushed.
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Namespace   respjson.Field
		OccurredAt  respjson.Field
		Payload     respjson.Field
		Repo        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoGetEventsResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoGetEventsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoGetEventsParams struct {
	// The next_cursor of the previous answer, to read the next page.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// How many events to return, from 1 to 200. Defaults to 50.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentRepoGetEventsParams]'s query parameters as
// `url.Values`.
func (r AgentRepoGetEventsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
