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

// AgentRepoNamespaceRepoService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoNamespaceRepoService] method instead.
type AgentRepoNamespaceRepoService struct {
	Options []option.RequestOption
	// Write commits and manage branches over REST.
	Branches AgentRepoNamespaceRepoBranchService
}

// NewAgentRepoNamespaceRepoService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAgentRepoNamespaceRepoService(opts ...option.RequestOption) (r AgentRepoNamespaceRepoService) {
	r = AgentRepoNamespaceRepoService{}
	r.Options = opts
	r.Branches = NewAgentRepoNamespaceRepoBranchService(opts...)
	return
}

// Creates one repository and mints its first write token. The token plaintext is
// shown once in this answer and never stored.
func (r *AgentRepoNamespaceRepoService) New(ctx context.Context, namespace string, body AgentRepoNamespaceRepoNewParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos", url.PathEscape(namespace))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// One repository's view. The view carries no token.
func (r *AgentRepoNamespaceRepoService) Get(ctx context.Context, name string, query AgentRepoNamespaceRepoGetParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s", url.PathEscape(query.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Changes the fields the body names on a snapshot of the repository and writes the
// change with one conditional swap of the manifest. A field the body leaves out
// stays as it is. A repository that changed underneath the snapshot answers 409.
func (r *AgentRepoNamespaceRepoService) Update(ctx context.Context, name string, params AgentRepoNamespaceRepoUpdateParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// One page of one namespace's repositories. The order and the matching
// repositories come from the sort, direction and search query parameters; the page
// continues from the cursor query parameter.
func (r *AgentRepoNamespaceRepoService) List(ctx context.Context, namespace string, query AgentRepoNamespaceRepoListParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos", url.PathEscape(namespace))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Deletes the repository's manifest. Object files no manifest names are removed
// later by the sweep.
func (r *AgentRepoNamespaceRepoService) Delete(ctx context.Context, name string, body AgentRepoNamespaceRepoDeleteParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s", url.PathEscape(body.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Writes one commit on a branch for callers that have no git client. The branch's
// current head is the commit's parent; a branch that does not exist yet is
// created. Like a push, the object files go first and the manifest is swapped
// second.
func (r *AgentRepoNamespaceRepoService) Commits(ctx context.Context, name string, params AgentRepoNamespaceRepoCommitsParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoCommitsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/commits", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Merges the repository's pack files into one new pack and swaps the manifest. The
// change is one conditional write of the manifest: when the repository changed
// during the compaction, nothing was written and the request may be repeated. A
// repository with zero or one pack is returned unchanged. The request carries no
// body; any body is ignored.
func (r *AgentRepoNamespaceRepoService) Compact(ctx context.Context, name string, body AgentRepoNamespaceRepoCompactParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoCompactResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/compact", url.PathEscape(body.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// The fork's manifest names the same object files as its parent; nothing is copied
// in the bucket. A write token for the fork is minted; the plaintext is shown once
// here and never stored.
func (r *AgentRepoNamespaceRepoService) Fork(ctx context.Context, name string, params AgentRepoNamespaceRepoForkParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoForkResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/fork", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Starts a background job that creates the repository and imports the git source
// the body names into it, and answers at once with the repository view marked
// "importing" plus a fresh write token. A namespace that does not exist is
// created. The token plaintext is shown once here and never stored.
func (r *AgentRepoNamespaceRepoService) Import(ctx context.Context, name string, params AgentRepoNamespaceRepoImportParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoImportResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/import", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Answers the raw bytes of the blob that hash names, as application/octet-stream.
// A hash that names a commit, tree or tag is 404.
func (r *AgentRepoNamespaceRepoService) GetBlob(ctx context.Context, hash string, query AgentRepoNamespaceRepoGetBlobParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/octet-stream")}, opts...)
	if query.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if query.Name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	if hash == "" {
		err = errors.New("missing required hash parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/blob/%s", url.PathEscape(query.Namespace), url.PathEscape(query.Name), url.PathEscape(hash))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Answers the bytes of the file at the path query parameter in the commit the ref
// resolves to, as application/octet-stream.
func (r *AgentRepoNamespaceRepoService) GetFile(ctx context.Context, name string, params AgentRepoNamespaceRepoGetFileParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/octet-stream")}, opts...)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/file", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Answers one commit in the same git-native shape as a log item, plus tree.
func (r *AgentRepoNamespaceRepoService) GetGet(ctx context.Context, hash string, query AgentRepoNamespaceRepoGetGetParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoGetGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if query.Name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	if hash == "" {
		err = errors.New("missing required hash parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/commit/%s", url.PathEscape(query.Namespace), url.PathEscape(query.Name), url.PathEscape(hash))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Answers the immediate entries of the tree that hash names, sorted by name;
// entries of subtrees are not included.
func (r *AgentRepoNamespaceRepoService) GetGet3(ctx context.Context, hash string, query AgentRepoNamespaceRepoGetGet3Params, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoGetGet3Response, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if query.Name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	if hash == "" {
		err = errors.New("missing required hash parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/tree/%s", url.PathEscape(query.Namespace), url.PathEscape(query.Name), url.PathEscape(hash))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Walks the first-parent chain from the commit the ref resolves to. An empty ref
// is HEAD; a ref that does not resolve yields an empty log rather than an error.
func (r *AgentRepoNamespaceRepoService) GetLog(ctx context.Context, name string, params AgentRepoNamespaceRepoGetLogParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoGetLogResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/log", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Serves the bytes of the file at path in the tree of ref. The Content-Type comes
// from the path's extension, falling back to sniffing; HTML, SVG and JavaScript
// are never served as such but as text/plain; charset=utf-8.
func (r *AgentRepoNamespaceRepoService) GetRaw(ctx context.Context, name string, query AgentRepoNamespaceRepoGetRawParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if query.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	if query.Ref == "" {
		err = errors.New("missing required ref parameter")
		return nil, err
	}
	if query.Path == "" {
		err = errors.New("missing required path parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/raw/%s/%s", url.PathEscape(query.Namespace), url.PathEscape(name), url.PathEscape(query.Ref), url.PathEscape(query.Path))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// One item per ref of the repository, sorted by name, with a leading HEAD item
// describing where HEAD points. HEAD itself is not among the listed refs; it
// appears only in the leading item.
func (r *AgentRepoNamespaceRepoService) GetRefs(ctx context.Context, name string, query AgentRepoNamespaceRepoGetRefsParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoGetRefsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/refs", url.PathEscape(query.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists the tokens of one repository, filtered by state. The plaintext of a token
// is never part of any answer. The matching list is ordered by created_at, newest
// first, and returned as one page of the page-numbered pagination.
func (r *AgentRepoNamespaceRepoService) GetTokens(ctx context.Context, name string, params AgentRepoNamespaceRepoGetTokensParams, opts ...option.RequestOption) (res *AgentRepoNamespaceRepoGetTokensResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.Namespace == "" {
		err = errors.New("missing required namespace parameter")
		return nil, err
	}
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_repos/namespaces/%s/repos/%s/tokens", url.PathEscape(params.Namespace), url.PathEscape(name))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

type AgentRepoNamespaceRepoNewResponse struct {
	Data AgentRepoNamespaceRepoNewResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoNewResponseData struct {
	// the repository's stable identifier, fixed when the repository is created
	ID string `json:"id" api:"required"`
	// write token plaintext, shown once
	Token     string    `json:"token" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// named without its refs/heads/ prefix
	DefaultBranch string `json:"default_branch" api:"required"`
	// the repository's description, null when it has none
	Description string `json:"description" api:"required"`
	// time of the last change to the repository's refs, by a push or by an import,
	// null before the first one
	LastPushAt time.Time `json:"last_push_at" api:"required" format:"date-time"`
	Name       string    `json:"name" api:"required"`
	Namespace  string    `json:"namespace" api:"required"`
	ReadOnly   bool      `json:"read_only" api:"required"`
	// the URL a git client clones and pushes to
	Remote string `json:"remote" api:"required"`
	// namespace/name of the repository this was forked from, the URL of the git source
	// this was imported from, null otherwise
	Source string `json:"source" api:"required"`
	// "importing" while the background import runs, "ready" otherwise
	Status string `json:"status" api:"required"`
	// time the token stops working
	TokenExpiresAt time.Time `json:"token_expires_at" api:"required" format:"date-time"`
	UpdatedAt      time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		Token          respjson.Field
		CreatedAt      respjson.Field
		DefaultBranch  respjson.Field
		Description    respjson.Field
		LastPushAt     respjson.Field
		Name           respjson.Field
		Namespace      respjson.Field
		ReadOnly       respjson.Field
		Remote         respjson.Field
		Source         respjson.Field
		Status         respjson.Field
		TokenExpiresAt respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetResponse struct {
	Data AgentRepoNamespaceRepoGetResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetResponseData struct {
	// the repository's stable identifier, fixed when the repository is created
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// named without its refs/heads/ prefix
	DefaultBranch string `json:"default_branch" api:"required"`
	// the repository's description, null when it has none
	Description string `json:"description" api:"required"`
	// time of the last change to the repository's refs, by a push or by an import,
	// null before the first one
	LastPushAt time.Time `json:"last_push_at" api:"required" format:"date-time"`
	Name       string    `json:"name" api:"required"`
	Namespace  string    `json:"namespace" api:"required"`
	ReadOnly   bool      `json:"read_only" api:"required"`
	// the URL a git client clones and pushes to
	Remote string `json:"remote" api:"required"`
	// namespace/name of the repository this was forked from, the URL of the git source
	// this was imported from, null otherwise
	Source string `json:"source" api:"required"`
	// "importing" while the background import runs, "ready" otherwise
	Status    string    `json:"status" api:"required"`
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		DefaultBranch respjson.Field
		Description   respjson.Field
		LastPushAt    respjson.Field
		Name          respjson.Field
		Namespace     respjson.Field
		ReadOnly      respjson.Field
		Remote        respjson.Field
		Source        respjson.Field
		Status        respjson.Field
		UpdatedAt     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoUpdateResponse struct {
	Data AgentRepoNamespaceRepoUpdateResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoUpdateResponseData struct {
	// the repository's stable identifier, fixed when the repository is created
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// named without its refs/heads/ prefix
	DefaultBranch string `json:"default_branch" api:"required"`
	// the repository's description, null when it has none
	Description string `json:"description" api:"required"`
	// time of the last change to the repository's refs, by a push or by an import,
	// null before the first one
	LastPushAt time.Time `json:"last_push_at" api:"required" format:"date-time"`
	Name       string    `json:"name" api:"required"`
	Namespace  string    `json:"namespace" api:"required"`
	ReadOnly   bool      `json:"read_only" api:"required"`
	// the URL a git client clones and pushes to
	Remote string `json:"remote" api:"required"`
	// namespace/name of the repository this was forked from, the URL of the git source
	// this was imported from, null otherwise
	Source string `json:"source" api:"required"`
	// "importing" while the background import runs, "ready" otherwise
	Status    string    `json:"status" api:"required"`
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		DefaultBranch respjson.Field
		Description   respjson.Field
		LastPushAt    respjson.Field
		Name          respjson.Field
		Namespace     respjson.Field
		ReadOnly      respjson.Field
		Remote        respjson.Field
		Source        respjson.Field
		Status        respjson.Field
		UpdatedAt     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoUpdateResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoUpdateResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoListResponse struct {
	Data []AgentRepoNamespaceRepoListResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoListResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoListResponseData struct {
	// the repository's stable identifier, fixed when the repository is created
	ID        string    `json:"id" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// named without its refs/heads/ prefix
	DefaultBranch string `json:"default_branch" api:"required"`
	// the repository's description, null when it has none
	Description string `json:"description" api:"required"`
	// time of the last change to the repository's refs, by a push or by an import,
	// null before the first one
	LastPushAt time.Time `json:"last_push_at" api:"required" format:"date-time"`
	Name       string    `json:"name" api:"required"`
	Namespace  string    `json:"namespace" api:"required"`
	ReadOnly   bool      `json:"read_only" api:"required"`
	// the URL a git client clones and pushes to
	Remote string `json:"remote" api:"required"`
	// namespace/name of the repository this was forked from, the URL of the git source
	// this was imported from, null otherwise
	Source string `json:"source" api:"required"`
	// "importing" while the background import runs, "ready" otherwise
	Status    string    `json:"status" api:"required"`
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID            respjson.Field
		CreatedAt     respjson.Field
		DefaultBranch respjson.Field
		Description   respjson.Field
		LastPushAt    respjson.Field
		Name          respjson.Field
		Namespace     respjson.Field
		ReadOnly      respjson.Field
		Remote        respjson.Field
		Source        respjson.Field
		Status        respjson.Field
		UpdatedAt     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoListResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoDeleteResponse struct {
	Data AgentRepoNamespaceRepoDeleteResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoDeleteResponseData struct {
	// the id of the deleted repository
	ID string `json:"id" api:"required"`
	// the name of the deleted repository
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoDeleteResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoDeleteResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoCommitsResponse struct {
	Data AgentRepoNamespaceRepoCommitsResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoCommitsResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoCommitsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoCommitsResponseData struct {
	// the branch the commit went on, as the body named it
	Branch string `json:"branch" api:"required"`
	// 40-character lowercase hex hash of the new commit
	Hash string `json:"hash" api:"required"`
	// 40-character lowercase hex hash of the parent commit; empty when the branch did
	// not exist and was created
	Parent string `json:"parent" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Branch      respjson.Field
		Hash        respjson.Field
		Parent      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoCommitsResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoCommitsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoCompactResponse struct {
	Data AgentRepoNamespaceRepoCompactResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoCompactResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoCompactResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoCompactResponseData struct {
	// sum of the pack file sizes after the compaction, in bytes
	BytesAfter int64 `json:"bytes_after" api:"required"`
	// sum of the pack file sizes before the compaction, in bytes
	BytesBefore int64 `json:"bytes_before" api:"required"`
	// number of pack files after the compaction
	PacksAfter int64 `json:"packs_after" api:"required"`
	// number of pack files before the compaction
	PacksBefore int64 `json:"packs_before" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BytesAfter  respjson.Field
		BytesBefore respjson.Field
		PacksAfter  respjson.Field
		PacksBefore respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoCompactResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoCompactResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoForkResponse struct {
	Data AgentRepoNamespaceRepoForkResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoForkResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoForkResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoForkResponseData struct {
	// the repository's stable identifier, fixed when the repository is created
	ID string `json:"id" api:"required"`
	// write token plaintext for the fork, shown once
	Token     string    `json:"token" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// named without its refs/heads/ prefix
	DefaultBranch string `json:"default_branch" api:"required"`
	// the repository's description, null when it has none
	Description string `json:"description" api:"required"`
	// time of the last change to the repository's refs, by a push or by an import,
	// null before the first one
	LastPushAt time.Time `json:"last_push_at" api:"required" format:"date-time"`
	Name       string    `json:"name" api:"required"`
	Namespace  string    `json:"namespace" api:"required"`
	// the number of Git objects the fork carries, counted from the object files its
	// manifest names
	Objects  int64 `json:"objects" api:"required"`
	ReadOnly bool  `json:"read_only" api:"required"`
	// the URL a git client clones and pushes to
	Remote string `json:"remote" api:"required"`
	// namespace/name of the repository this was forked from, the URL of the git source
	// this was imported from, null otherwise
	Source string `json:"source" api:"required"`
	// "importing" while the background import runs, "ready" otherwise
	Status string `json:"status" api:"required"`
	// time the fork's token stops working
	TokenExpiresAt time.Time `json:"token_expires_at" api:"required" format:"date-time"`
	UpdatedAt      time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		Token          respjson.Field
		CreatedAt      respjson.Field
		DefaultBranch  respjson.Field
		Description    respjson.Field
		LastPushAt     respjson.Field
		Name           respjson.Field
		Namespace      respjson.Field
		Objects        respjson.Field
		ReadOnly       respjson.Field
		Remote         respjson.Field
		Source         respjson.Field
		Status         respjson.Field
		TokenExpiresAt respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoForkResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoForkResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoImportResponse struct {
	Data AgentRepoNamespaceRepoImportResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoImportResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoImportResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoImportResponseData struct {
	// the repository's stable identifier, fixed when the repository is created
	ID string `json:"id" api:"required"`
	// write token plaintext, shown once
	Token     string    `json:"token" api:"required"`
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// named without its refs/heads/ prefix
	DefaultBranch string `json:"default_branch" api:"required"`
	// the repository's description, null when it has none
	Description string `json:"description" api:"required"`
	// time of the last change to the repository's refs, by a push or by an import,
	// null before the first one
	LastPushAt time.Time `json:"last_push_at" api:"required" format:"date-time"`
	Name       string    `json:"name" api:"required"`
	Namespace  string    `json:"namespace" api:"required"`
	ReadOnly   bool      `json:"read_only" api:"required"`
	// the URL a git client clones and pushes to
	Remote string `json:"remote" api:"required"`
	// namespace/name of the repository this was forked from, the URL of the git source
	// this was imported from, null otherwise
	Source string `json:"source" api:"required"`
	// "importing" while the background import runs, "ready" otherwise
	Status string `json:"status" api:"required"`
	// time the token stops working, in UTC, to the second
	TokenExpiresAt time.Time `json:"token_expires_at" api:"required" format:"date-time"`
	UpdatedAt      time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		Token          respjson.Field
		CreatedAt      respjson.Field
		DefaultBranch  respjson.Field
		Description    respjson.Field
		LastPushAt     respjson.Field
		Name           respjson.Field
		Namespace      respjson.Field
		ReadOnly       respjson.Field
		Remote         respjson.Field
		Source         respjson.Field
		Status         respjson.Field
		TokenExpiresAt respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoImportResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoImportResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetGetResponse struct {
	Data AgentRepoNamespaceRepoGetGetResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetGetResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetGetResponseData struct {
	Author    AgentRepoNamespaceRepoGetGetResponseDataAuthor    `json:"author"`
	Committer AgentRepoNamespaceRepoGetGetResponseDataCommitter `json:"committer"`
	// the 40 hex hash of the commit
	Hash    string `json:"hash"`
	Message string `json:"message"`
	// the hashes of the commit's parents, first parent first
	Parents []string `json:"parents"`
	// the 40 hex hash of the commit's root tree
	Tree string `json:"tree"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Author      respjson.Field
		Committer   respjson.Field
		Hash        respjson.Field
		Message     respjson.Field
		Parents     respjson.Field
		Tree        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetGetResponseDataAuthor struct {
	// when the change was authored, with the offset the commit carries
	Date  time.Time `json:"date" format:"date-time"`
	Email string    `json:"email"`
	Name  string    `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		Email       respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetGetResponseDataAuthor) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetGetResponseDataAuthor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetGetResponseDataCommitter struct {
	// when the commit was committed, with the offset the commit carries
	Date  time.Time `json:"date" format:"date-time"`
	Email string    `json:"email"`
	Name  string    `json:"name"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Date        respjson.Field
		Email       respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetGetResponseDataCommitter) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetGetResponseDataCommitter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetGet3Response struct {
	Data []AgentRepoNamespaceRepoGetGet3ResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetGet3Response) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetGet3Response) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetGet3ResponseData struct {
	// the 40 hex hash of the entry's object
	Hash string `json:"hash"`
	// the octal mode git shows, such as 100644 or 040000
	Mode string `json:"mode"`
	Name string `json:"name"`
	// blob, tree, or commit for a submodule entry
	//
	// Any of "blob", "tree", "commit".
	Type string `json:"type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hash        respjson.Field
		Mode        respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetGet3ResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetGet3ResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetLogResponse struct {
	Data []AgentRepoNamespaceRepoGetLogResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetLogResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetLogResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetLogResponseData struct {
	AuthorEmail    string    `json:"author_email"`
	AuthorName     string    `json:"author_name"`
	AuthoredAt     time.Time `json:"authored_at" format:"date-time"`
	CommittedAt    time.Time `json:"committed_at" format:"date-time"`
	CommitterEmail string    `json:"committer_email"`
	CommitterName  string    `json:"committer_name"`
	// the 40 hex hash of the commit
	Hash    string `json:"hash"`
	Message string `json:"message"`
	// the hashes of the commit's parents, first parent first
	Parents []string `json:"parents"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AuthorEmail    respjson.Field
		AuthorName     respjson.Field
		AuthoredAt     respjson.Field
		CommittedAt    respjson.Field
		CommitterEmail respjson.Field
		CommitterName  respjson.Field
		Hash           respjson.Field
		Message        respjson.Field
		Parents        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetLogResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetLogResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetRefsResponse struct {
	Data []AgentRepoNamespaceRepoGetRefsResponseData `json:"data"`
	Meta Meta                                        `json:"meta"`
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
func (r AgentRepoNamespaceRepoGetRefsResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetRefsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetRefsResponseData struct {
	// 40-character lowercase hex commit hash; empty for a symbolic ref other than HEAD
	Hash string `json:"hash" api:"required"`
	// full ref name, for example refs/heads/main or HEAD
	Name string `json:"name" api:"required"`
	// ref name HEAD points at when HEAD is symbolic, for example refs/heads/main;
	// empty otherwise
	Target string `json:"target" api:"required"`
	// branch for refs/heads/_, tag for refs/tags/_, head for the leading HEAD item,
	// other otherwise
	//
	// Any of "branch", "tag", "other", "head".
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Hash        respjson.Field
		Name        respjson.Field
		Target      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetRefsResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetRefsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetTokensResponse struct {
	Data []AgentRepoNamespaceRepoGetTokensResponseData `json:"data" api:"required"`
	Meta AgentRepoNamespaceRepoGetTokensResponseMeta   `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetTokensResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetTokensResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetTokensResponseData struct {
	// The identifier of the token, used to revoke it.
	ID string `json:"id" api:"required"`
	// The moment the token was minted.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The moment the token expires.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// The scope of the token, read or write.
	Scope string `json:"scope" api:"required"`
	// The state of the token at the time of the request: active, expired or revoked.
	State string `json:"state" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		ExpiresAt   respjson.Field
		Scope       respjson.Field
		State       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoNamespaceRepoGetTokensResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetTokensResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetTokensResponseMeta struct {
	// The 1-based number of this page.
	PageNumber int64 `json:"page_number" api:"required"`
	// The page size this page was asked for.
	PageSize int64 `json:"page_size" api:"required"`
	// The number of pages the whole matching list fills.
	TotalPages int64 `json:"total_pages" api:"required"`
	// The number of tokens in the whole matching list.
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
func (r AgentRepoNamespaceRepoGetTokensResponseMeta) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoNamespaceRepoGetTokensResponseMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoNewParams struct {
	// 2 to 63 characters of letters, digits, '.', '\_' and '-', starting with a letter
	// or digit
	Name string `json:"name" api:"required"`
	// named without its refs/heads/ prefix
	DefaultBranch param.Opt[string] `json:"default_branch,omitzero"`
	Description   param.Opt[string] `json:"description,omitzero"`
	ReadOnly      param.Opt[bool]   `json:"read_only,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceRepoNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoUpdateParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// a valid branch name, without its refs/heads/ prefix; does not move HEAD
	DefaultBranch param.Opt[string] `json:"default_branch,omitzero"`
	// at most 500 characters; an empty string clears it
	Description param.Opt[string] `json:"description,omitzero"`
	// a present false lifts the flag
	ReadOnly param.Opt[bool] `json:"read_only,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceRepoUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoListParams struct {
	// Opaque continuation token from a previous page's meta.next_cursor; the page
	// starts with the first repository named after the cursor's repository.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Page size; must be an integer between 1 and 200.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Keep only the repositories whose name or description contains this text.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// The order of the sort field: asc or desc.
	//
	// Any of "asc", "desc".
	Direction AgentRepoNamespaceRepoListParamsDirection `query:"direction,omitzero" json:"-"`
	// The field the page is ordered by. The order within one sort value is by name.
	//
	// Any of "created_at", "updated_at", "last_push_at", "name".
	Sort AgentRepoNamespaceRepoListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentRepoNamespaceRepoListParams]'s query parameters as
// `url.Values`.
func (r AgentRepoNamespaceRepoListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// The order of the sort field: asc or desc.
type AgentRepoNamespaceRepoListParamsDirection string

const (
	AgentRepoNamespaceRepoListParamsDirectionAsc  AgentRepoNamespaceRepoListParamsDirection = "asc"
	AgentRepoNamespaceRepoListParamsDirectionDesc AgentRepoNamespaceRepoListParamsDirection = "desc"
)

// The field the page is ordered by. The order within one sort value is by name.
type AgentRepoNamespaceRepoListParamsSort string

const (
	AgentRepoNamespaceRepoListParamsSortCreatedAt  AgentRepoNamespaceRepoListParamsSort = "created_at"
	AgentRepoNamespaceRepoListParamsSortUpdatedAt  AgentRepoNamespaceRepoListParamsSort = "updated_at"
	AgentRepoNamespaceRepoListParamsSortLastPushAt AgentRepoNamespaceRepoListParamsSort = "last_push_at"
	AgentRepoNamespaceRepoListParamsSortName       AgentRepoNamespaceRepoListParamsSort = "name"
)

type AgentRepoNamespaceRepoDeleteParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoCommitsParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// the identity the commit names as its author and committer
	Author AgentRepoNamespaceRepoCommitsParamsAuthor `json:"author,omitzero" api:"required"`
	// the branch to commit on; created when it does not exist
	Branch  string                                      `json:"branch" api:"required"`
	Changes []AgentRepoNamespaceRepoCommitsParamsChange `json:"changes,omitzero" api:"required"`
	// the commit message; required
	Message string `json:"message" api:"required"`
	// when set, the commit is written only when the branch is at this hash; a stale
	// value is 409
	ExpectedHead param.Opt[string] `json:"expected_head,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceRepoCommitsParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoCommitsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoCommitsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// the identity the commit names as its author and committer
//
// The properties Email, Name are required.
type AgentRepoNamespaceRepoCommitsParamsAuthor struct {
	Email string `json:"email" api:"required"`
	Name  string `json:"name" api:"required"`
	paramObj
}

func (r AgentRepoNamespaceRepoCommitsParamsAuthor) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoCommitsParamsAuthor
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoCommitsParamsAuthor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Path is required.
type AgentRepoNamespaceRepoCommitsParamsChange struct {
	// file path inside the repository
	Path string `json:"path" api:"required"`
	// new file content, standard base64 with padding; ignored when delete is true
	ContentBase64 param.Opt[string] `json:"content_base64,omitzero"`
	// true to delete the file
	Delete param.Opt[bool] `json:"delete,omitzero"`
	// true to set the executable bit on the file
	Executable param.Opt[bool] `json:"executable,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceRepoCommitsParamsChange) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoCommitsParamsChange
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoCommitsParamsChange) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoCompactParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoForkParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// name of the fork: 2 to 63 characters of letters, digits, '.', '\_' and '-',
	// starting with a letter or digit
	Name string `json:"name" api:"required"`
	// with true the fork carries only HEAD and the default branch's ref, not every ref
	// of the parent
	DefaultBranchOnly param.Opt[bool]   `json:"default_branch_only,omitzero"`
	Description       param.Opt[string] `json:"description,omitzero"`
	ReadOnly          param.Opt[bool]   `json:"read_only,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceRepoForkParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoForkParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoForkParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoImportParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// the branch to import; the default when absent
	Branch param.Opt[string] `json:"branch,omitzero"`
	// accepted for compatibility; the full history is imported whatever the value.
	// Truncated (shallow) imports are not supported yet.
	Depth param.Opt[int64] `json:"depth,omitzero"`
	// a GitHub repository as owner/name, imported from
	// https://github.com/owner/name.git. A body names exactly one of url and github.
	GitHub   param.Opt[string] `json:"github,omitzero"`
	ReadOnly param.Opt[bool]   `json:"read_only,omitzero"`
	// the git source to import; the service refuses URLs it does not allow. A body
	// names exactly one of url and github.
	URL param.Opt[string] `json:"url,omitzero"`
	paramObj
}

func (r AgentRepoNamespaceRepoImportParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentRepoNamespaceRepoImportParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentRepoNamespaceRepoImportParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoNamespaceRepoGetBlobParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	Name      string `path:"name" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoGetFileParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// the path of the file in the commit's tree
	Path string `query:"path" api:"required" json:"-"`
	// the ref to read at: empty or HEAD is the default branch head, a branch name, a
	// tag name, or a 40 hex hash
	Ref param.Opt[string] `query:"ref,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentRepoNamespaceRepoGetFileParams]'s query parameters as
// `url.Values`.
func (r AgentRepoNamespaceRepoGetFileParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AgentRepoNamespaceRepoGetGetParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	Name      string `path:"name" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoGetGet3Params struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	Name      string `path:"name" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoGetLogParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// how many commits to return, from 1 to 1000
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// how many commits of the chain to skip before the first entry
	Offset param.Opt[int64] `query:"offset,omitzero" json:"-"`
	// the ref to walk: empty or HEAD is the default branch head, a branch name, a tag
	// name, or a 40 hex hash
	Ref param.Opt[string] `query:"ref,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentRepoNamespaceRepoGetLogParams]'s query parameters as
// `url.Values`.
func (r AgentRepoNamespaceRepoGetLogParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AgentRepoNamespaceRepoGetRawParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	Ref       string `path:"ref" api:"required" json:"-"`
	Path      string `path:"path" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoGetRefsParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	paramObj
}

type AgentRepoNamespaceRepoGetTokensParams struct {
	Namespace string `path:"namespace" api:"required" json:"-"`
	// The 1-based page number to answer; the default is 1. page is also accepted as
	// the plain spelling page.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The page size, an integer from 1 to 100; the default is 30. per_page is also
	// accepted as the plain spelling.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Which tokens to list: active (the default), expired, revoked or all, judged at
	// the time of the request.
	//
	// Any of "active", "expired", "revoked", "all".
	State AgentRepoNamespaceRepoGetTokensParamsState `query:"state,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentRepoNamespaceRepoGetTokensParams]'s query parameters
// as `url.Values`.
func (r AgentRepoNamespaceRepoGetTokensParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Which tokens to list: active (the default), expired, revoked or all, judged at
// the time of the request.
type AgentRepoNamespaceRepoGetTokensParamsState string

const (
	AgentRepoNamespaceRepoGetTokensParamsStateActive  AgentRepoNamespaceRepoGetTokensParamsState = "active"
	AgentRepoNamespaceRepoGetTokensParamsStateExpired AgentRepoNamespaceRepoGetTokensParamsState = "expired"
	AgentRepoNamespaceRepoGetTokensParamsStateRevoked AgentRepoNamespaceRepoGetTokensParamsState = "revoked"
	AgentRepoNamespaceRepoGetTokensParamsStateAll     AgentRepoNamespaceRepoGetTokensParamsState = "all"
)
