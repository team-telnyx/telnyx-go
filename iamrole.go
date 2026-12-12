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

// Named sets of statements that the organization gives to users and service
// accounts with grants.
//
// IamRoleService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamRoleService] method instead.
type IamRoleService struct {
	Options []option.RequestOption
	// The statements of a role, each allowing or denying a list of actions.
	Statements IamRoleStatementService
}

// NewIamRoleService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewIamRoleService(opts ...option.RequestOption) (r IamRoleService) {
	r = IamRoleService{}
	r.Options = opts
	r.Statements = NewIamRoleStatementService(opts...)
	return
}

// Creates a role with a name and an optional description. The name must be unique
// in the organization, without regard to case. A new role allows nothing until it
// has a statement. Add statements with `POST /v2/iam/roles/{role_id}/statements`,
// and give the role to users and service accounts with `POST /v2/iam/grants`.
//
// Its action is `iam_roles.create`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleService) New(ctx context.Context, body IamRoleNewParams, opts ...option.RequestOption) (res *IamRoleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/roles"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns one of the organization's roles. A role of another organization answers
// `404`.
//
// Its action is `iam_roles.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *IamRoleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/roles/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Changes a role's name, its description, or both. A field left out keeps its
// value. What a role allows is changed through its statements.
//
// Its action is `iam_roles.update`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleService) Update(ctx context.Context, id string, body IamRoleUpdateParams, opts ...option.RequestOption) (res *IamRoleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/roles/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Lists the organization's roles, newest first.
//
// Its action is `iam_roles.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleService) List(ctx context.Context, query IamRoleListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamRole], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "iam/roles"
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

// Lists the organization's roles, newest first.
//
// Its action is `iam_roles.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleService) ListAutoPaging(ctx context.Context, query IamRoleListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamRole] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Deletes a role and its statements. A role that is still granted to a user or a
// service account cannot be deleted and answers `409`, so revoke its grants first.
//
// Its action is `iam_roles.delete`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *IamRoleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/roles/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamRole struct {
	// The role's ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// When the role was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// What the role is for.
	Description string `json:"description" api:"required"`
	// The role's name, unique in the organization without regard to case.
	Name string `json:"name" api:"required"`
	// The organization the role belongs to.
	OrganizationID string `json:"organization_id" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_role".
	RecordType IamRoleRecordType `json:"record_type" api:"required"`
	// When the role was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		Description    respjson.Field
		Name           respjson.Field
		OrganizationID respjson.Field
		RecordType     respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamRole) RawJSON() string { return r.JSON.raw }
func (r *IamRole) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamRoleRecordType string

const (
	IamRoleRecordTypeIamRole IamRoleRecordType = "iam_role"
)

type IamRoleResponse struct {
	Data IamRole `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamRoleResponse) RawJSON() string { return r.JSON.raw }
func (r *IamRoleResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamRoleNewParams struct {
	// The role's name, unique in the organization without regard to case.
	Name string `json:"name" api:"required"`
	// What the role is for.
	Description param.Opt[string] `json:"description,omitzero"`
	paramObj
}

func (r IamRoleNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamRoleNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamRoleNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamRoleUpdateParams struct {
	// The role's new description.
	Description param.Opt[string] `json:"description,omitzero"`
	// The role's new name, unique in the organization without regard to case.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r IamRoleUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamRoleUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamRoleUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamRoleListParams struct {
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamRoleListParams]'s query parameters as `url.Values`.
func (r IamRoleListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
