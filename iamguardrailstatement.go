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

// Statements on the whole organization that every request must pass while IAM is
// enabled, the owner's included.
//
// IamGuardrailStatementService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamGuardrailStatementService] method instead.
type IamGuardrailStatementService struct {
	Options []option.RequestOption
}

// NewIamGuardrailStatementService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewIamGuardrailStatementService(opts ...option.RequestOption) (r IamGuardrailStatementService) {
	r = IamGuardrailStatementService{}
	r.Options = opts
	return
}

// Adds one statement to the organization's guardrail. A statement has an effect,
// `allow` unless it says `deny`, and a list of actions: exact action IDs,
// wildcards such as `number.*`, or `*`. Every entry must match the catalog. Start
// with an allow of `*` and add denies.
//
// While the organization has enabled IAM, every request in it must pass the
// guardrail, the organization owner's included: a guardrail statement must allow
// the request's action, and none may deny it. The seven actions a signed-in user
// always keeps are exempt, except for the owner. An organization without
// statements has no guardrail. The guardrail only takes away: it never allows more
// than roles and API key scopes allow. A request sent into a managed organization
// with `X-Managed-Account-Id` must pass the managed organization's guardrail
// instead of the sender's own, when the managed organization has enabled IAM,
// whether or not the sender's organization has. The sender's own guardrail still
// decides `managed_account.impersonate`.
//
// A change that would leave the guardrail not allowing `iam_guardrail.update`
// answers `422`, so the first statement must allow it, for example with an allow
// of `*`.
//
// Its action is `iam_guardrail.update`.
func (r *IamGuardrailStatementService) New(ctx context.Context, body IamGuardrailStatementNewParams, opts ...option.RequestOption) (res *IamGuardrailStatementResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/guardrail/statements"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Replaces a guardrail statement's effect and actions. Both are required.
//
// A change that would leave the guardrail not allowing `iam_guardrail.update`
// answers `422`, so the first statement must allow it, for example with an allow
// of `*`.
//
// Its action is `iam_guardrail.update`.
func (r *IamGuardrailStatementService) Update(ctx context.Context, statementID string, body IamGuardrailStatementUpdateParams, opts ...option.RequestOption) (res *IamGuardrailStatementResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if statementID == "" {
		err = errors.New("missing required statement_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/guardrail/statements/%s", statementID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Lists the statements of the organization's guardrail, oldest first. An
// organization without statements has no guardrail.
//
// Its action is `iam_guardrail.read`.
func (r *IamGuardrailStatementService) List(ctx context.Context, query IamGuardrailStatementListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamGuardrailStatement], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "iam/guardrail/statements"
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

// Lists the statements of the organization's guardrail, oldest first. An
// organization without statements has no guardrail.
//
// Its action is `iam_guardrail.read`.
func (r *IamGuardrailStatementService) ListAutoPaging(ctx context.Context, query IamGuardrailStatementListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamGuardrailStatement] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Deletes one statement from the organization's guardrail. A guardrail left
// without statements has no effect.
//
// A change that would leave the guardrail not allowing `iam_guardrail.update`
// answers `422`, so the first statement must allow it, for example with an allow
// of `*`.
//
// Its action is `iam_guardrail.update`.
func (r *IamGuardrailStatementService) Delete(ctx context.Context, statementID string, opts ...option.RequestOption) (res *IamGuardrailStatementResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if statementID == "" {
		err = errors.New("missing required statement_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/guardrail/statements/%s", statementID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamGuardrailStatement struct {
	// The guardrail statement's ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// Action IDs, wildcards such as `number.*`, or `*`.
	Actions    []string                        `json:"actions" api:"required"`
	Conditions IamGuardrailStatementConditions `json:"conditions" api:"required"`
	// When the statement was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the statement allows or denies its actions.
	//
	// Any of "allow", "deny".
	Effect IamGuardrailStatementEffect `json:"effect" api:"required"`
	// The organization the guardrail belongs to.
	OrganizationID string `json:"organization_id" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_guardrail_statement".
	RecordType IamGuardrailStatementRecordType `json:"record_type" api:"required"`
	// When the statement was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		Actions        respjson.Field
		Conditions     respjson.Field
		CreatedAt      respjson.Field
		Effect         respjson.Field
		OrganizationID respjson.Field
		RecordType     respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGuardrailStatement) RawJSON() string { return r.JSON.raw }
func (r *IamGuardrailStatement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions.
type IamGuardrailStatementEffect string

const (
	IamGuardrailStatementEffectAllow IamGuardrailStatementEffect = "allow"
	IamGuardrailStatementEffectDeny  IamGuardrailStatementEffect = "deny"
)

// Identifies the type of the resource.
type IamGuardrailStatementRecordType string

const (
	IamGuardrailStatementRecordTypeIamGuardrailStatement IamGuardrailStatementRecordType = "iam_guardrail_statement"
)

type IamGuardrailStatementConditions struct {
	// Methods matching the statement. Null or omission means unconditional; unknown
	// condition fields are ignored.
	//
	// Any of "v2_api_key".
	AuthMethods []string       `json:"auth_methods" api:"nullable"`
	ExtraFields map[string]any `json:"" api:"extrafields"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AuthMethods respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGuardrailStatementConditions) RawJSON() string { return r.JSON.raw }
func (r *IamGuardrailStatementConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this IamGuardrailStatementConditions to a
// IamGuardrailStatementConditionsParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// IamGuardrailStatementConditionsParam.Overrides()
func (r IamGuardrailStatementConditions) ToParam() IamGuardrailStatementConditionsParam {
	return param.Override[IamGuardrailStatementConditionsParam](json.RawMessage(r.RawJSON()))
}

type IamGuardrailStatementConditionsParam struct {
	// Methods matching the statement. Null or omission means unconditional; unknown
	// condition fields are ignored.
	//
	// Any of "v2_api_key".
	AuthMethods []string       `json:"auth_methods,omitzero"`
	ExtraFields map[string]any `json:"-"`
	paramObj
}

func (r IamGuardrailStatementConditionsParam) MarshalJSON() (data []byte, err error) {
	type shadow IamGuardrailStatementConditionsParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *IamGuardrailStatementConditionsParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamGuardrailStatementResponse struct {
	Data IamGuardrailStatement `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamGuardrailStatementResponse) RawJSON() string { return r.JSON.raw }
func (r *IamGuardrailStatementResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamGuardrailStatementNewParams struct {
	// Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number.*`, which
	// covers every action ID that starts with `number.`, or `*`, which covers every
	// action. Every entry must match the catalog. Duplicates are removed.
	Actions    []string                             `json:"actions,omitzero" api:"required"`
	Conditions IamGuardrailStatementConditionsParam `json:"conditions,omitzero"`
	// Whether the statement allows or denies its actions.
	//
	// Any of "allow", "deny".
	Effect IamGuardrailStatementNewParamsEffect `json:"effect,omitzero"`
	paramObj
}

func (r IamGuardrailStatementNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamGuardrailStatementNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamGuardrailStatementNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions.
type IamGuardrailStatementNewParamsEffect string

const (
	IamGuardrailStatementNewParamsEffectAllow IamGuardrailStatementNewParamsEffect = "allow"
	IamGuardrailStatementNewParamsEffectDeny  IamGuardrailStatementNewParamsEffect = "deny"
)

type IamGuardrailStatementUpdateParams struct {
	// Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number.*`, which
	// covers every action ID that starts with `number.`, or `*`, which covers every
	// action. Every entry must match the catalog. Duplicates are removed.
	Actions []string `json:"actions,omitzero" api:"required"`
	// Whether the statement allows or denies its actions.
	//
	// Any of "allow", "deny".
	Effect IamGuardrailStatementUpdateParamsEffect `json:"effect,omitzero" api:"required"`
	// Omitting conditions or auth_methods on replacement clears the existing
	// condition. Null conditions are invalid.
	Conditions IamGuardrailStatementConditionsParam `json:"conditions,omitzero"`
	paramObj
}

func (r IamGuardrailStatementUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamGuardrailStatementUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamGuardrailStatementUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions.
type IamGuardrailStatementUpdateParamsEffect string

const (
	IamGuardrailStatementUpdateParamsEffectAllow IamGuardrailStatementUpdateParamsEffect = "allow"
	IamGuardrailStatementUpdateParamsEffectDeny  IamGuardrailStatementUpdateParamsEffect = "deny"
)

type IamGuardrailStatementListParams struct {
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamGuardrailStatementListParams]'s query parameters as
// `url.Values`.
func (r IamGuardrailStatementListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
