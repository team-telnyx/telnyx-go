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

// Where the organization's data lives, usage counts and maintenance.
//
// AgentRepoStorageService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoStorageService] method instead.
type AgentRepoStorageService struct {
	Options []option.RequestOption
}

// NewAgentRepoStorageService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAgentRepoStorageService(opts ...option.RequestOption) (r AgentRepoStorageService) {
	r = AgentRepoStorageService{}
	r.Options = opts
	return
}

// Names a bucket in the organization's own Telnyx Cloud Storage account to hold
// repository data (manifests and pack files); the small records stay in the home
// bucket. The bucket must already exist in the account's bucket list: Agent Repos
// never creates a named bucket, and proves it again every 10 minutes. No access
// key is sent or stored; Agent Repos acts with the identity of the request's API
// key. Before the bucket is accepted it is probed: it must accept a write, a read,
// a conditional write and a list, and refuse a stale conditional write. Storage
// may be set only while the organization has no namespace, because data is never
// moved between buckets. A body with a region and no bucket keeps the home bucket.
func (r *AgentRepoStorageService) New(ctx context.Context, body AgentRepoStorageNewParams, opts ...option.RequestOption) (res *AgentRepoStorageNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/storage"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns where the organization's data lives. Every record of the organization
// (repository manifests and pack files, the catalog of namespaces and
// repositories, token digests, events and webhook settings) is kept in a bucket in
// the organization's own Telnyx Cloud Storage account, named `agent-repos-`
// followed by 20 hex characters and created on first use. When the organization
// has named a data bucket with `PUT /agent_repos/storage`, the answer names that
// bucket. An organization with no storage record answers its home bucket, with
// `created_by` set to `service` and no `created_at` or `verified_at`.
func (r *AgentRepoStorageService) List(ctx context.Context, opts ...option.RequestOption) (res *AgentRepoStorageListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/storage"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Removes the named data bucket from the organization's storage record, so
// repository data is read from and written to the home bucket again. Nothing is
// moved between buckets. Allowed only while the organization has no namespace.
// Reads no request body.
func (r *AgentRepoStorageService) DeleteAll(ctx context.Context, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "agent_repos/storage"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type AgentRepoStorageNewResponse struct {
	Data AgentRepoStorageNewResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoStorageNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoStorageNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoStorageNewResponseData struct {
	// Always `customer`: a bucket in the organization's own Telnyx Cloud Storage
	// account.
	Kind string `json:"kind" api:"required"`
	// The name of the customer bucket.
	Bucket string `json:"bucket"`
	// When the customer storage was first set; the same as verified_at on the first
	// set.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// `service` when Agent Repos created the bucket, or `customer` when the
	// organization named one.
	CreatedBy string `json:"created_by"`
	// The Telnyx Cloud Storage region of the customer bucket.
	Region string `json:"region"`
	// When the bucket passed the probe, as the request was handled.
	VerifiedAt time.Time `json:"verified_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		Bucket      respjson.Field
		CreatedAt   respjson.Field
		CreatedBy   respjson.Field
		Region      respjson.Field
		VerifiedAt  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoStorageNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoStorageNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoStorageListResponse struct {
	Data AgentRepoStorageListResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoStorageListResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoStorageListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoStorageListResponseData struct {
	// Always `customer`: a bucket in the organization's own Telnyx Cloud Storage
	// account.
	Kind string `json:"kind" api:"required"`
	// The name of the customer bucket; only on the customer form.
	Bucket string `json:"bucket"`
	// When the customer storage was first set; only on the customer form.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// `service` when Agent Repos created the bucket, or `customer` when the
	// organization named one.
	CreatedBy string `json:"created_by"`
	// The Telnyx Cloud Storage region of the customer bucket; only on the customer
	// form.
	Region string `json:"region"`
	// When the bucket last passed the probe; only on the customer form.
	VerifiedAt time.Time `json:"verified_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		Bucket      respjson.Field
		CreatedAt   respjson.Field
		CreatedBy   respjson.Field
		Region      respjson.Field
		VerifiedAt  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoStorageListResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoStorageListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoStorageNewParams struct {
	// The Telnyx Cloud Storage region of the bucket: `us-central-1`, `us-east-1` or
	// `us-west-1`.
	Region string `json:"region" api:"required"`
	// The name of an existing bucket in the organization's account: 3 to 63 characters
	// of lowercase letters, digits, dots and dashes, starting and ending with a letter
	// or digit, and not shaped like an IP address. Omit it to keep the home bucket.
	Bucket param.Opt[string] `json:"bucket,omitzero"`
	paramObj
}

func (r AgentRepoStorageNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoStorageNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoStorageNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
