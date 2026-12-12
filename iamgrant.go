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

// Which users and service accounts hold which roles.
//
// IamGrantService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamGrantService] method instead.
type IamGrantService struct {
	Options []option.RequestOption
}

// NewIamGrantService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamGrantService(opts ...option.RequestOption) (r IamGrantService) {
	r = IamGrantService{}
	r.Options = opts
	return
}

// Grants a role to a user, a service account, or a Mission Control organization
// group of the organization. A principal can hold at most 10 roles, and the
// organization owner cannot hold grants. Groups and their active members sync from
// Mission Control every five minutes, keeping their Mission Control UUIDs.
//
// Its action is `iam_grants.create`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamGrantService) New(ctx context.Context, body IamGrantNewParams, opts ...option.RequestOption) (res *IamGrantResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/grants"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Lists the organization's grants, newest first. Filter by role to see who holds
// it, or by principal to see the roles a user or a service account holds.
//
// Its action is `iam_grants.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamGrantService) List(ctx context.Context, query IamGrantListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamGrant], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "iam/grants"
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

// Lists the organization's grants, newest first. Filter by role to see who holds
// it, or by principal to see the roles a user or a service account holds.
//
// Its action is `iam_grants.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamGrantService) ListAutoPaging(ctx context.Context, query IamGrantListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamGrant] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Revokes a grant, so the principal no longer holds the role. While IAM is
// enabled, a user or a service account left without grants is refused every
// action, apart from the seven actions a user signed in with a session or an OAuth
// token always keeps: `account_levels.read`, `in_app_notification.read`,
// `organization.read`, `self.read`, `self.update`, `whoami.read`, and
// `workspace.read`. A change applies to new requests within five seconds.
//
// Its action is `iam_grants.delete`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamGrantService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *IamGrantResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/grants/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamGrant struct {
	// The grant's ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// When the grant was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The organization the grant belongs to.
	OrganizationID string `json:"organization_id" api:"required"`
	// The ID of the user, service account, or Mission Control organization group (UUID
	// from `GET /v2/organizations/groups`), in lower case as the API returns it.
	PrincipalID string `json:"principal_id" api:"required"`
	// Whether the principal is a user, a service account, or a group.
	//
	// Any of "user", "service_account", "group".
	PrincipalType IamGrantPrincipalType `json:"principal_type" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_grant".
	RecordType IamGrantRecordType `json:"record_type" api:"required"`
	// The granted role.
	RoleID string `json:"role_id" api:"required" format:"uuid"`
	// When the grant was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		OrganizationID respjson.Field
		PrincipalID    respjson.Field
		PrincipalType  respjson.Field
		RecordType     respjson.Field
		RoleID         respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGrant) RawJSON() string { return r.JSON.raw }
func (r *IamGrant) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the principal is a user, a service account, or a group.
type IamGrantPrincipalType string

const (
	IamGrantPrincipalTypeUser           IamGrantPrincipalType = "user"
	IamGrantPrincipalTypeServiceAccount IamGrantPrincipalType = "service_account"
	IamGrantPrincipalTypeGroup          IamGrantPrincipalType = "group"
)

// Identifies the type of the resource.
type IamGrantRecordType string

const (
	IamGrantRecordTypeIamGrant IamGrantRecordType = "iam_grant"
)

type IamGrantResponse struct {
	Data IamGrant `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGrantResponse) RawJSON() string { return r.JSON.raw }
func (r *IamGrantResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamGrantNewParams struct {
	// The ID of the user, service account, or Mission Control organization group (UUID
	// from `GET /v2/organizations/groups`), in lower case as the API returns it.
	PrincipalID string `json:"principal_id" api:"required"`
	// Whether the principal is a user, a service account, or a group.
	//
	// Any of "user", "service_account", "group".
	PrincipalType IamGrantNewParamsPrincipalType `json:"principal_type,omitzero" api:"required"`
	// The role to grant, one of the organization's roles.
	RoleID string `json:"role_id" api:"required" format:"uuid"`
	paramObj
}

func (r IamGrantNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamGrantNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamGrantNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the principal is a user, a service account, or a group.
type IamGrantNewParamsPrincipalType string

const (
	IamGrantNewParamsPrincipalTypeUser           IamGrantNewParamsPrincipalType = "user"
	IamGrantNewParamsPrincipalTypeServiceAccount IamGrantNewParamsPrincipalType = "service_account"
	IamGrantNewParamsPrincipalTypeGroup          IamGrantNewParamsPrincipalType = "group"
)

type IamGrantListParams struct {
	// Keeps the grants to this user or service account.
	FilterPrincipalID param.Opt[string] `query:"filter[principal_id],omitzero" json:"-"`
	// Keeps the grants of this role.
	FilterRoleID param.Opt[string] `query:"filter[role_id],omitzero" format:"uuid" json:"-"`
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Keep grants for this principal type: `user`, `service_account`, or `group`.
	//
	// Any of "user", "service_account", "group".
	FilterPrincipalType IamGrantListParamsFilterPrincipalType `query:"filter[principal_type],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamGrantListParams]'s query parameters as `url.Values`.
func (r IamGrantListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Keep grants for this principal type: `user`, `service_account`, or `group`.
type IamGrantListParamsFilterPrincipalType string

const (
	IamGrantListParamsFilterPrincipalTypeUser           IamGrantListParamsFilterPrincipalType = "user"
	IamGrantListParamsFilterPrincipalTypeServiceAccount IamGrantListParamsFilterPrincipalType = "service_account"
	IamGrantListParamsFilterPrincipalTypeGroup          IamGrantListParamsFilterPrincipalType = "group"
)
