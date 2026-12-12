// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"encoding/json"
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

// Which workloads outside Telnyx, such as a GitHub Actions workflow, act as a
// service account with the token their own platform signs.
//
// IamServiceAccountFederatedCredentialService contains methods and other services
// that help with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamServiceAccountFederatedCredentialService] method instead.
type IamServiceAccountFederatedCredentialService struct {
	Options []option.RequestOption
}

// NewIamServiceAccountFederatedCredentialService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewIamServiceAccountFederatedCredentialService(opts ...option.RequestOption) (r IamServiceAccountFederatedCredentialService) {
	r = IamServiceAccountFederatedCredentialService{}
	r.Options = opts
	return
}

// Adds a federated credential to an active service account. A federated credential
// names GitHub Actions workflow runs of a repository. A token GitHub signs for one
// of those runs then authenticates as the service account, when its audience is
// `https://api.telnyx.com/v2/iam/service_accounts/{id}`, so the workload stores no
// Telnyx credential.
//
// This endpoint takes an API key or a Mission Control Portal session, not an OAuth
// access token.
//
// Its action is `service_accounts.update`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountFederatedCredentialService) New(ctx context.Context, id string, body IamServiceAccountFederatedCredentialNewParams, opts ...option.RequestOption) (res *IamServiceAccountFederatedCredentialResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/federated_credentials", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Lists a service account's federated credentials.
//
// Its action is `service_accounts.read`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountFederatedCredentialService) List(ctx context.Context, id string, query IamServiceAccountFederatedCredentialListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamServiceAccountFederatedCredential], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/federated_credentials", id)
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

// Lists a service account's federated credentials.
//
// Its action is `service_accounts.read`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountFederatedCredentialService) ListAutoPaging(ctx context.Context, id string, query IamServiceAccountFederatedCredentialListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamServiceAccountFederatedCredential] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, id, query, opts...))
}

// Deletes a federated credential. Tokens of the workloads it named no longer
// authenticate as the service account, unless another of its federated credentials
// names them.
//
// Its action is `service_accounts.update`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountFederatedCredentialService) Delete(ctx context.Context, credentialID string, body IamServiceAccountFederatedCredentialDeleteParams, opts ...option.RequestOption) (res *IamServiceAccountFederatedCredentialResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if credentialID == "" {
		err = errors.New("missing required credential_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/federated_credentials/%s", body.ID, credentialID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamServiceAccountFederatedCredential struct {
	// The federated credential's ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// When the federated credential was added.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The GitHub Actions workflow runs a federated credential of type `github` names.
	Params IamServiceAccountFederatedCredentialGitHubParamsResp `json:"params" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "service_account_federated_credential".
	RecordType IamServiceAccountFederatedCredentialRecordType `json:"record_type" api:"required"`
	// The ID of the service account the workloads act as.
	ServiceAccountID string `json:"service_account_id" api:"required" format:"uuid"`
	// The platform that signs the workloads' tokens.
	//
	// Any of "github".
	Type IamServiceAccountFederatedCredentialType `json:"type" api:"required"`
	// When the federated credential last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		CreatedAt        respjson.Field
		Params           respjson.Field
		RecordType       respjson.Field
		ServiceAccountID respjson.Field
		Type             respjson.Field
		UpdatedAt        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountFederatedCredential) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountFederatedCredential) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamServiceAccountFederatedCredentialRecordType string

const (
	IamServiceAccountFederatedCredentialRecordTypeServiceAccountFederatedCredential IamServiceAccountFederatedCredentialRecordType = "service_account_federated_credential"
)

// The platform that signs the workloads' tokens.
type IamServiceAccountFederatedCredentialType string

const (
	IamServiceAccountFederatedCredentialTypeGitHub IamServiceAccountFederatedCredentialType = "github"
)

// The GitHub Actions workflow runs a federated credential of type `github` names.
type IamServiceAccountFederatedCredentialGitHubParamsResp struct {
	// The name of the GitHub user or organization that owns the repository, compared
	// without regard to case.
	Owner string `json:"owner" api:"required"`
	// The repository's name, without the owner, compared without regard to case.
	Repository string `json:"repository" api:"required"`
	// The Git ref the workflow must run on, such as `refs/heads/main`. Leave it out
	// for any ref.
	Ref string `json:"ref" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Owner       respjson.Field
		Repository  respjson.Field
		Ref         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountFederatedCredentialGitHubParamsResp) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountFederatedCredentialGitHubParamsResp) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this IamServiceAccountFederatedCredentialGitHubParamsResp to a
// IamServiceAccountFederatedCredentialGitHubParams.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// IamServiceAccountFederatedCredentialGitHubParams.Overrides()
func (r IamServiceAccountFederatedCredentialGitHubParamsResp) ToParam() IamServiceAccountFederatedCredentialGitHubParams {
	return param.Override[IamServiceAccountFederatedCredentialGitHubParams](json.RawMessage(r.RawJSON()))
}

// The GitHub Actions workflow runs a federated credential of type `github` names.
//
// The properties Owner, Repository are required.
type IamServiceAccountFederatedCredentialGitHubParams struct {
	// The name of the GitHub user or organization that owns the repository, compared
	// without regard to case.
	Owner string `json:"owner" api:"required"`
	// The repository's name, without the owner, compared without regard to case.
	Repository string `json:"repository" api:"required"`
	// The Git ref the workflow must run on, such as `refs/heads/main`. Leave it out
	// for any ref.
	Ref param.Opt[string] `json:"ref,omitzero"`
	paramObj
}

func (r IamServiceAccountFederatedCredentialGitHubParams) MarshalJSON() (data []byte, err error) {
	type shadow IamServiceAccountFederatedCredentialGitHubParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamServiceAccountFederatedCredentialGitHubParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountFederatedCredentialResponse struct {
	Data IamServiceAccountFederatedCredential `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountFederatedCredentialResponse) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountFederatedCredentialResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountFederatedCredentialNewParams struct {
	// The GitHub Actions workflow runs a federated credential of type `github` names.
	Params IamServiceAccountFederatedCredentialGitHubParams `json:"params,omitzero" api:"required"`
	// The platform that signs the workloads' tokens.
	//
	// Any of "github".
	Type IamServiceAccountFederatedCredentialNewParamsType `json:"type,omitzero" api:"required"`
	paramObj
}

func (r IamServiceAccountFederatedCredentialNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamServiceAccountFederatedCredentialNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamServiceAccountFederatedCredentialNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The platform that signs the workloads' tokens.
type IamServiceAccountFederatedCredentialNewParamsType string

const (
	IamServiceAccountFederatedCredentialNewParamsTypeGitHub IamServiceAccountFederatedCredentialNewParamsType = "github"
)

type IamServiceAccountFederatedCredentialListParams struct {
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamServiceAccountFederatedCredentialListParams]'s query
// parameters as `url.Values`.
func (r IamServiceAccountFederatedCredentialListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type IamServiceAccountFederatedCredentialDeleteParams struct {
	ID string `path:"id" api:"required" format:"uuid" json:"-"`
	paramObj
}
