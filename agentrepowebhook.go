// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Push and import events, and their signed webhook delivery.
//
// AgentRepoWebhookService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoWebhookService] method instead.
type AgentRepoWebhookService struct {
	Options []option.RequestOption
}

// NewAgentRepoWebhookService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAgentRepoWebhookService(opts ...option.RequestOption) (r AgentRepoWebhookService) {
	r = AgentRepoWebhookService{}
	r.Options = opts
	return
}

// Stores where the organization wants its events sent. The url must be an absolute
// https URL and the secret 16 to 256 characters. The secret is required on every
// put.
func (r *AgentRepoWebhookService) New(ctx context.Context, body AgentRepoWebhookNewParams, opts ...option.RequestOption) (res *AgentRepoWebhookNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/webhook"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns where the organization wants its events sent. The signing secret itself
// is never in an answer; secret_set says that one is stored.
func (r *AgentRepoWebhookService) List(ctx context.Context, opts ...option.RequestOption) (res *AgentRepoWebhookListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/webhook"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Removes the organization's webhook record. Succeeds also when there is none.
// Reads no request body.
func (r *AgentRepoWebhookService) DeleteAll(ctx context.Context, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "agent_repos/webhook"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Runs one delivery pass of the organization's recorded events to its webhook, at
// most 100 events. Reads no request body.
func (r *AgentRepoWebhookService) Deliver(ctx context.Context, opts ...option.RequestOption) (res *AgentRepoWebhookDeliverResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/webhook/deliver"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type AgentRepoWebhookNewResponse struct {
	Data AgentRepoWebhookNewResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoWebhookNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoWebhookNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoWebhookNewResponseData struct {
	// Whether delivery is enabled.
	Enabled bool `json:"enabled"`
	// Whether a signing secret is stored; always true in this answer.
	SecretSet bool `json:"secret_set"`
	// When the record was written, as the request was handled.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// Where events are delivered.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		SecretSet   respjson.Field
		UpdatedAt   respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoWebhookNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoWebhookNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoWebhookListResponse struct {
	Data AgentRepoWebhookListResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoWebhookListResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoWebhookListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoWebhookListResponseData struct {
	// Whether delivery is enabled.
	Enabled bool `json:"enabled"`
	// Whether a signing secret is stored; always true in this answer.
	SecretSet bool `json:"secret_set"`
	// When the record was last written.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// Where events are delivered.
	URL string `json:"url"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled     respjson.Field
		SecretSet   respjson.Field
		UpdatedAt   respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoWebhookListResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoWebhookListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoWebhookDeliverResponse struct {
	Data AgentRepoWebhookDeliverResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoWebhookDeliverResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoWebhookDeliverResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoWebhookDeliverResponseData struct {
	// Where the run stopped; empty when there were no events.
	Cursor string `json:"cursor"`
	// How many events were delivered.
	Delivered int64 `json:"delivered"`
	// How many events failed to be delivered.
	Failed int64 `json:"failed"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cursor      respjson.Field
		Delivered   respjson.Field
		Failed      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoWebhookDeliverResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoWebhookDeliverResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoWebhookNewParams struct {
	// The signing secret, 16 to 256 characters.
	Secret string `json:"secret" api:"required"`
	// Where events are delivered; an absolute https URL.
	URL string `json:"url" api:"required"`
	// Whether delivery is enabled. Defaults to false.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r AgentRepoWebhookNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoWebhookNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoWebhookNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
