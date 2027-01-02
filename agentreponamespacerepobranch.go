// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Write commits and manage branches over REST.
//
// AgentRepoNamespaceRepoBranchService contains methods and other services that
// help with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoNamespaceRepoBranchService] method instead.
type AgentRepoNamespaceRepoBranchService struct {
	Options []option.RequestOption
}

// NewAgentRepoNamespaceRepoBranchService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAgentRepoNamespaceRepoBranchService(opts ...option.RequestOption) (r AgentRepoNamespaceRepoBranchService) {
	r = AgentRepoNamespaceRepoBranchService{}
	r.Options = opts
	return
}

// Creates one branch, refs/heads/<name>, pointing at the commit the body's from
// names: a ref or a 40-hex hash; empty means HEAD, the default branch.
func (r *AgentRepoNamespaceRepoBranchService) New(ctx context.Context, name string, params AgentRepoNamespaceRepoBranchNewParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoBranchNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/branches", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Removes refs/heads/<branch> from the repository. The default branch cannot be
// deleted. A branch name may contain slashes.
func (r *AgentRepoNamespaceRepoBranchService) Delete(ctx context.Context, branch string, body AgentRepoNamespaceRepoBranchDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return err
	}
	if body.Name == "" {
		err = errors.New("missing required name parameter")
		return err
	}
	if branch == "" {
		err = errors.New("missing required branch parameter")
		return err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/branches/%s", url.PathEscape(body.Namespace), url.PathEscape(body.Name), url.PathEscape(branch))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type AgentRepoNamespaceRepoBranchNewResponse struct {
	Data AgentRepoNamespaceRepoBranchNewResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoBranchNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoBranchNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoBranchNewResponseData struct {
	// 40-character lowercase hex hash the branch points at
	Hash string `json:"hash" api:"required"`
	// full ref name of the new branch, refs/heads/<name>
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hash        respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoBranchNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoBranchNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoBranchNewParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// the new branch's name, without the refs/heads/ prefix; no empty name, no "..",
	// no space or ~^:?\*[, no backslash, no leading or trailing slash, no .lock suffix
	Name string `json:"name" api:"required"`
	// a ref or 40-character hex hash the branch starts at; empty or omitted means HEAD
	From param.Opt[string] `json:"from,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceRepoBranchNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoBranchNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoBranchNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoBranchDeleteParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	Name      string `path:"name" api:"required" json:"-"`
	paramObj
}
