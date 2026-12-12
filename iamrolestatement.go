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

// The statements of a role, each allowing or denying a list of actions.
//
// IamRoleStatementService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamRoleStatementService] method instead.
type IamRoleStatementService struct {
	Options []option.RequestOption
}

// NewIamRoleStatementService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewIamRoleStatementService(opts ...option.RequestOption) (r IamRoleStatementService) {
	r = IamRoleStatementService{}
	r.Options = opts
	return
}

// Adds one statement to a role. A statement has an effect, `allow` unless it says
// `deny`, and a list of actions: exact action IDs, wildcards such as
// `number_order.*`, or `*`. Every entry must match the catalog, and there is no
// upper limit on the number of entries. A role can hold both an allow and a deny,
// such as an allow of `number.*` and a deny of `number.delete`. A statement can
// also carry `conditions.ip`, a list of IPv4 or IPv6 addresses or CIDR ranges, and
// then applies only to requests from those addresses. A change applies to new
// requests within five seconds.
//
// Its action is `iam_roles.update`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleStatementService) New(ctx context.Context, roleID string, body IamRoleStatementNewParams, opts ...option.RequestOption) (res *IamRoleStatementResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if roleID == "" {
		err = errors.New("missing required role_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/roles/%s/statements", roleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Replaces a statement's effect, actions, and conditions. `effect` and `actions`
// are required, and leaving out `conditions` clears them. A change applies to new
// requests within five seconds.
//
// Its action is `iam_roles.update`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleStatementService) Update(ctx context.Context, statementID string, params IamRoleStatementUpdateParams, opts ...option.RequestOption) (res *IamRoleStatementResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.RoleID == "" {
		err = errors.New("missing required role_id parameter")
		return nil, err
	}
	if statementID == "" {
		err = errors.New("missing required statement_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/roles/%s/statements/%s", params.RoleID, statementID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Lists a role's statements, oldest first.
//
// Its action is `iam_roles.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleStatementService) List(ctx context.Context, roleID string, query IamRoleStatementListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamRoleStatement], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if roleID == "" {
		err = errors.New("missing required role_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/roles/%s/statements", roleID)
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

// Lists a role's statements, oldest first.
//
// Its action is `iam_roles.read`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleStatementService) ListAutoPaging(ctx context.Context, roleID string, query IamRoleStatementListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamRoleStatement] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, roleID, query, opts...))
}

// Deletes one statement from a role. A role without statements allows nothing.
//
// Its action is `iam_roles.update`. The organization owner can always call this
// endpoint. Once the organization has enabled IAM, so can a user whose roles allow
// the action. Service account tokens get `403`.
func (r *IamRoleStatementService) Delete(ctx context.Context, statementID string, body IamRoleStatementDeleteParams, opts ...option.RequestOption) (res *IamRoleStatementResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.RoleID == "" {
		err = errors.New("missing required role_id parameter")
		return nil, err
	}
	if statementID == "" {
		err = errors.New("missing required statement_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/roles/%s/statements/%s", body.RoleID, statementID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamRoleStatement struct {
	// The statement's ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// Action IDs, wildcards such as `number_order.*`, or `*`.
	Actions []string `json:"actions" api:"required"`
	// The statement's conditions. `ip` is `null` when the statement has no IP
	// condition.
	Conditions IamRoleStatementConditions `json:"conditions" api:"required"`
	// When the statement was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the statement allows or denies its actions.
	//
	// Any of "allow", "deny".
	Effect IamRoleStatementEffect `json:"effect" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_role_statement".
	RecordType IamRoleStatementRecordType `json:"record_type" api:"required"`
	// The role the statement belongs to.
	RoleID string `json:"role_id" api:"required" format:"uuid"`
	// When the statement was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Actions     respjson.Field
		Conditions  respjson.Field
		CreatedAt   respjson.Field
		Effect      respjson.Field
		RecordType  respjson.Field
		RoleID      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamRoleStatement) RawJSON() string { return r.JSON.raw }
func (r *IamRoleStatement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions.
type IamRoleStatementEffect string

const (
	IamRoleStatementEffectAllow IamRoleStatementEffect = "allow"
	IamRoleStatementEffectDeny  IamRoleStatementEffect = "deny"
)

// Identifies the type of the resource.
type IamRoleStatementRecordType string

const (
	IamRoleStatementRecordTypeIamRoleStatement IamRoleStatementRecordType = "iam_role_statement"
)

// Conditions a request must meet for the statement to apply to it.
type IamRoleStatementConditions struct {
	// IPv4 or IPv6 addresses or CIDR ranges, such as `203.0.113.0/24`. The statement
	// applies only to requests from one of them. A bare address is a single host.
	// `null` means no IP condition.
	IP []string `json:"ip" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		IP          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamRoleStatementConditions) RawJSON() string { return r.JSON.raw }
func (r *IamRoleStatementConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this IamRoleStatementConditions to a
// IamRoleStatementConditionsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// IamRoleStatementConditionsParam.Overrides()
func (r IamRoleStatementConditions) ToParam() IamRoleStatementConditionsParam {
	return param.Override[IamRoleStatementConditionsParam](json.RawMessage(r.RawJSON()))
}

// Conditions a request must meet for the statement to apply to it.
type IamRoleStatementConditionsParam struct {
	// IPv4 or IPv6 addresses or CIDR ranges, such as `203.0.113.0/24`. The statement
	// applies only to requests from one of them. A bare address is a single host.
	// `null` means no IP condition.
	IP []string `json:"ip,omitzero"`
	paramObj
}

func (r IamRoleStatementConditionsParam) MarshalJSON() (data []byte, err error) {
	type shadow IamRoleStatementConditionsParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamRoleStatementConditionsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamRoleStatementResponse struct {
	Data IamRoleStatement `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamRoleStatementResponse) RawJSON() string { return r.JSON.raw }
func (r *IamRoleStatementResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamRoleStatementNewParams struct {
	// Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`,
	// which covers every action ID that starts with `number_order.`, or `*`, which
	// covers every action. Every entry must match the catalog. Duplicates are removed.
	Actions []string `json:"actions,omitzero" api:"required"`
	// Optional conditions. Without them, the statement applies to every request.
	Conditions IamRoleStatementConditionsParam `json:"conditions,omitzero"`
	// Whether the statement allows or denies its actions.
	//
	// Any of "allow", "deny".
	Effect IamRoleStatementNewParamsEffect `json:"effect,omitzero"`
	paramObj
}

func (r IamRoleStatementNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamRoleStatementNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamRoleStatementNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions.
type IamRoleStatementNewParamsEffect string

const (
	IamRoleStatementNewParamsEffectAllow IamRoleStatementNewParamsEffect = "allow"
	IamRoleStatementNewParamsEffectDeny  IamRoleStatementNewParamsEffect = "deny"
)

type IamRoleStatementUpdateParams struct {
	RoleID string `path:"role_id" api:"required" format:"uuid" json:"-"`
	// Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`,
	// which covers every action ID that starts with `number_order.`, or `*`, which
	// covers every action. Every entry must match the catalog. Duplicates are removed.
	Actions []string `json:"actions,omitzero" api:"required"`
	// Whether the statement allows or denies its actions.
	//
	// Any of "allow", "deny".
	Effect IamRoleStatementUpdateParamsEffect `json:"effect,omitzero" api:"required"`
	// Optional conditions. Leaving them out clears the statement's conditions.
	Conditions IamRoleStatementConditionsParam `json:"conditions,omitzero"`
	paramObj
}

func (r IamRoleStatementUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamRoleStatementUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamRoleStatementUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions.
type IamRoleStatementUpdateParamsEffect string

const (
	IamRoleStatementUpdateParamsEffectAllow IamRoleStatementUpdateParamsEffect = "allow"
	IamRoleStatementUpdateParamsEffectDeny  IamRoleStatementUpdateParamsEffect = "deny"
)

type IamRoleStatementListParams struct {
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamRoleStatementListParams]'s query parameters as
// `url.Values`.
func (r IamRoleStatementListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type IamRoleStatementDeleteParams struct {
	RoleID string `path:"role_id" api:"required" format:"uuid" json:"-"`
	paramObj
}
