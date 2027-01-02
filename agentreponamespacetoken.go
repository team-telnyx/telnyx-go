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
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Per-repository Git credentials.
//
// AgentRepoNamespaceTokenService contains methods and other services that help
// with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoNamespaceTokenService] method instead.
type AgentRepoNamespaceTokenService struct {
	Options []option.RequestOption
}

// NewAgentRepoNamespaceTokenService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAgentRepoNamespaceTokenService(opts ...option.RequestOption) (r AgentRepoNamespaceTokenService) {
	r = AgentRepoNamespaceTokenService{}
	r.Options = opts
	return
}

// Mints a token for one repository. The plaintext token is shown once, in this
// answer, and only its digest is stored. A token without an explicit scope
// defaults to write and one without an explicit ttl defaults to 86400 seconds; ttl
// must be between 60 seconds and one year.
func (r *AgentRepoNamespaceTokenService) New(ctx context.Context, namespace string, body AgentRepoNamespaceTokenNewParams, opts ...option.RequestOption) (res *AgentRepoNamespaceTokenNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/tokens", url.PathEscape(namespace))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Revokes the token with this id. The token is identified by id alone; the
// namespace in the path is not checked against the token record.
func (r *AgentRepoNamespaceTokenService) Delete(ctx context.Context, id string, body AgentRepoNamespaceTokenDeleteParams, opts ...option.RequestOption) (res *AgentRepoNamespaceTokenDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/tokens/%s", url.PathEscape(body.Namespace), url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type AgentRepoNamespaceTokenNewResponse struct {
	Data AgentRepoNamespaceTokenNewResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceTokenNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceTokenNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceTokenNewResponseData struct {
	// The identifier of the token, used to revoke it.
	ID string `json:"id" api:"required"`
	// The moment the token expires.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// The plaintext token, shown exactly once.
	Plaintext string `json:"plaintext" api:"required"`
	// The scope of the token, read or write.
	Scope string `json:"scope" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExpiresAt   respjson.Field
		Plaintext   respjson.Field
		Scope       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceTokenNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceTokenNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceTokenDeleteResponse struct {
	Data AgentRepoNamespaceTokenDeleteResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceTokenDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceTokenDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceTokenDeleteResponseData struct {
	// The identifier of the revoked token.
	ID string `json:"id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceTokenDeleteResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceTokenDeleteResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceTokenNewParams struct {
	// The name of the repository the token may act on.
	Repo string `json:"repo" api:"required"`
	// The lifetime of the token, in seconds; between 60 and one year. The default is
	// 86400, one day.
	Ttl param.Opt[int64] `json:"ttl,omitzero"`
	// What the token lets a git client do; read or write. The default is write.
	//
	// Any of "read", "write".
	Scope AgentRepoNamespaceTokenNewParamsScope `json:"scope,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceTokenNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceTokenNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceTokenNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What the token lets a git client do; read or write. The default is write.
type AgentRepoNamespaceTokenNewParamsScope string

const (
	AgentRepoNamespaceTokenNewParamsScopeRead  AgentRepoNamespaceTokenNewParamsScope = "read"
	AgentRepoNamespaceTokenNewParamsScopeWrite AgentRepoNamespaceTokenNewParamsScope = "write"
)

type AgentRepoNamespaceTokenDeleteParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	paramObj
}
