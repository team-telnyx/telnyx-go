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

// Principals for workloads, such as servers, pipelines, and integrations.
//
// IamServiceAccountService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamServiceAccountService] method instead.
type IamServiceAccountService struct {
	Options []option.RequestOption
	// Principals for workloads, such as servers, pipelines, and integrations.
	Actions IamServiceAccountActionService
	// The credentials a service account authenticates with.
	Tokens IamServiceAccountTokenService
	// Which workloads outside Telnyx, such as a GitHub Actions workflow, act as a
	// service account with the token their own platform signs.
	FederatedCredentials IamServiceAccountFederatedCredentialService
}

// NewIamServiceAccountService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewIamServiceAccountService(opts ...option.RequestOption) (r IamServiceAccountService) {
	r = IamServiceAccountService{}
	r.Options = opts
	r.Actions = NewIamServiceAccountActionService(opts...)
	r.Tokens = NewIamServiceAccountTokenService(opts...)
	r.FederatedCredentials = NewIamServiceAccountFederatedCredentialService(opts...)
	return
}

// Creates a service account, a principal for a workload such as a server, a
// pipeline, or an integration. It starts `active` and authenticates with tokens of
// its own, created at `POST /v2/iam/service_accounts/{id}/tokens`. Give it roles
// with `POST /v2/iam/grants`.
//
// Its action is `service_accounts.create`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountService) New(ctx context.Context, body IamServiceAccountNewParams, opts ...option.RequestOption) (res *IamServiceAccountResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/service_accounts"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns one of the organization's service accounts.
//
// Its action is `service_accounts.read`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *IamServiceAccountResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Changes a service account's name, its description, or both. A field left out
// keeps its value.
//
// Its action is `service_accounts.update`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountService) Update(ctx context.Context, id string, body IamServiceAccountUpdateParams, opts ...option.RequestOption) (res *IamServiceAccountResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Lists the organization's service accounts, newest first. Deleted service
// accounts are not listed.
//
// Its action is `service_accounts.read`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountService) List(ctx context.Context, query IamServiceAccountListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamServiceAccount], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "iam/service_accounts"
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

// Lists the organization's service accounts, newest first. Deleted service
// accounts are not listed.
//
// Its action is `service_accounts.read`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountService) ListAutoPaging(ctx context.Context, query IamServiceAccountListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamServiceAccount] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Deletes a service account and every token it holds. A deleted service account is
// no longer listed, and its tokens no longer authenticate.
//
// Its action is `service_accounts.delete`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *IamServiceAccountResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamServiceAccount struct {
	// The service account's ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// Actions the service account holds directly, from before IAM. They no longer
	// apply once the organization has enabled IAM.
	ActionIDs []string `json:"action_ids" api:"required"`
	// When the service account was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// What the service account is for.
	Description string `json:"description" api:"required"`
	// The service account's name, unique among the organization's service accounts.
	Name string `json:"name" api:"required"`
	// The organization the service account belongs to.
	OrganizationID string `json:"organization_id" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "service_account".
	RecordType IamServiceAccountRecordType `json:"record_type" api:"required"`
	// Telnyx roles the service account holds directly, from before IAM. These are not
	// IAM roles, and they no longer apply once the organization has enabled IAM.
	RoleIDs []string `json:"role_ids" api:"required" format:"uuid"`
	// `inactive` once the service account is disabled. Its tokens authenticate only
	// while it is `active`.
	//
	// Any of "active", "inactive".
	Status IamServiceAccountStatus `json:"status" api:"required"`
	// When the service account was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		ActionIDs      respjson.Field
		CreatedAt      respjson.Field
		Description    respjson.Field
		Name           respjson.Field
		OrganizationID respjson.Field
		RecordType     respjson.Field
		RoleIDs        respjson.Field
		Status         respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccount) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccount) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamServiceAccountRecordType string

const (
	IamServiceAccountRecordTypeServiceAccount IamServiceAccountRecordType = "service_account"
)

// `inactive` once the service account is disabled. Its tokens authenticate only
// while it is `active`.
type IamServiceAccountStatus string

const (
	IamServiceAccountStatusActive   IamServiceAccountStatus = "active"
	IamServiceAccountStatusInactive IamServiceAccountStatus = "inactive"
)

type IamServiceAccountResponse struct {
	Data IamServiceAccount `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountResponse) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountNewParams struct {
	// The service account's name, unique among the organization's service accounts.
	Name string `json:"name" api:"required"`
	// What the service account is for.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r IamServiceAccountNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamServiceAccountNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamServiceAccountNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountUpdateParams struct {
	// What the service account is for.
	Description param.Opt[string] `json:"description,omitzero"`
	// The service account's name, unique among the organization's service accounts.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r IamServiceAccountUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamServiceAccountUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamServiceAccountUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountListParams struct {
	// Keeps the service accounts whose name contains this text, without regard to
	// case.
	FilterNameContains param.Opt[string] `query:"filter[name][contains],omitzero" json:"-"`
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Keeps the service accounts with these statuses. One value, or several separated
	// by commas.
	//
	// Any of "active", "inactive".
	FilterStatus []string `query:"filter[status],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamServiceAccountListParams]'s query parameters as
// `url.Values`.
func (r IamServiceAccountListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
