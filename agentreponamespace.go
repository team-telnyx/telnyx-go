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
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Groups of repositories in an organization.
//
// AgentRepoNamespaceService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoNamespaceService] method instead.
type AgentRepoNamespaceService struct {
	Options []option.RequestOption
	Repos   AgentRepoNamespaceRepoService
	// Per-repository Git credentials.
	Tokens AgentRepoNamespaceTokenService
}

// NewAgentRepoNamespaceService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAgentRepoNamespaceService(opts ...option.RequestOption) (r AgentRepoNamespaceService) {
	r = AgentRepoNamespaceService{}
	r.Options = opts
	r.Repos = NewAgentRepoNamespaceRepoService(opts...)
	r.Tokens = NewAgentRepoNamespaceTokenService(opts...)
	return
}

// Creates a namespace, a named group of repositories, in the organization. Names
// are 2 to 63 characters of letters, digits, `.`, `_` and `-`, start with a letter
// or digit, and are unique within the organization. Creating a repository in a
// namespace that does not exist also creates it.
func (r *AgentRepoNamespaceService) New(ctx context.Context, body AgentRepoNamespaceNewParams, opts ...option.RequestOption) (res *AgentRepoNamespaceNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/namespaces"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns one namespace of the organization.
func (r *AgentRepoNamespaceService) Get(ctx context.Context, namespace string, opts ...option.RequestOption) (res *AgentRepoNamespaceGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s", url.PathEscape(namespace))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists the namespaces of the organization in ascending name order, one page at a
// time. Pass `meta.next_cursor` as `cursor` for the next page; an empty
// `next_cursor` marks the last page.
func (r *AgentRepoNamespaceService) List(ctx context.Context, query AgentRepoNamespaceListParams, opts ...option.RequestOption) (res *AgentRepoNamespaceListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/namespaces"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Deletes a namespace that holds no repositories. A namespace that still contains
// repositories answers `409`.
func (r *AgentRepoNamespaceService) Delete(ctx context.Context, namespace string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if namespace == "" {
		err = errors.New("missing required namespace parameter")
		return err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s", url.PathEscape(namespace))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type AgentRepoNamespaceNewResponse struct {
	Data AgentRepoNamespaceNewResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceNewResponseData struct {
	// RFC 3339, UTC
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// the namespace name
	Name string `json:"name"`
	// empty, "us" or "eu"
	Region string `json:"region"`
	// Where the namespace's repositories are stored. Always `customer`: repositories
	// live in a bucket in the organization's own Telnyx Cloud Storage account.
	//
	// Any of "customer".
	Storage string `json:"storage"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		Name        respjson.Field
		Region      respjson.Field
		Storage     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceGetResponse struct {
	Data AgentRepoNamespaceGetResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceGetResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceGetResponseData struct {
	// RFC 3339, UTC
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// the namespace name
	Name string `json:"name"`
	// empty, "us" or "eu"
	Region string `json:"region"`
	// Where the namespace's repositories are stored. Always `customer`: repositories
	// live in a bucket in the organization's own Telnyx Cloud Storage account.
	//
	// Any of "customer".
	Storage string `json:"storage"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		Name        respjson.Field
		Region      respjson.Field
		Storage     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceListResponse struct {
	Data []AgentRepoNamespaceListResponseData `json:"data"`
	Meta Meta                                 `json:"meta"`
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
func (r AgentRepoNamespaceListResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceListResponseData struct {
	// RFC 3339, UTC
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// the namespace name
	Name string `json:"name"`
	// empty, "us" or "eu"
	Region string `json:"region"`
	// Where the namespace's repositories are stored. Always `customer`: repositories
	// live in a bucket in the organization's own Telnyx Cloud Storage account.
	//
	// Any of "customer".
	Storage string `json:"storage"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt   respjson.Field
		Name        respjson.Field
		Region      respjson.Field
		Storage     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceListResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceNewParams struct {
	// the name of the namespace to create
	Namespace string `json:"namespace" api:"required"`
	// empty, "us" or "eu"
	Region param.Opt[string] `json:"region,omitzero"`
	// Where the namespace's repositories are stored. Always `customer`: repositories
	// live in a bucket in the organization's own Telnyx Cloud Storage account.
	//
	// Any of "customer".
	Storage AgentRepoNamespaceNewParamsStorage `json:"storage,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Where the namespace's repositories are stored. Always `customer`: repositories
// live in a bucket in the organization's own Telnyx Cloud Storage account.
type AgentRepoNamespaceNewParamsStorage string

const (
	AgentRepoNamespaceNewParamsStorageCustomer AgentRepoNamespaceNewParamsStorage = "customer"
)

type AgentRepoNamespaceListParams struct {
	// the next_cursor of a previous page; absent for the first page
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// page size, an integer from 1 to 200; the default is 50
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentRepoNamespaceListParams]'s query parameters as
// `url.Values`.
func (r AgentRepoNamespaceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
