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

// Statements on one API key that narrow what it may do.
//
// IamAPIKeyScopeService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamAPIKeyScopeService] method instead.
type IamAPIKeyScopeService struct {
	Options []option.RequestOption
}

// NewIamAPIKeyScopeService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamAPIKeyScopeService(opts ...option.RequestOption) (r IamAPIKeyScopeService) {
	r = IamAPIKeyScopeService{}
	r.Options = opts
	return
}

// Adds one scope statement to an API key of any user of the organization, the
// owner's own keys included. A scope narrows what the key may do and never adds to
// it. A request with the key needs an allow from the user's roles and an allow
// from the scope, and a deny in the scope refuses its actions. For the
// organization owner, who holds no roles, the scope alone narrows the key.
//
// A scope statement has an effect, `allow` unless it says `deny`, and a list of
// actions: exact action IDs, wildcards such as `number_order.*`, or `*`. Scopes
// apply only while the organization has enabled IAM. While IAM is disabled, a
// scoped key does whatever its user may do. A change applies to new requests
// within five seconds.
//
// Its action is `organization_api_keys.update`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyScopeService) New(ctx context.Context, id string, body IamAPIKeyScopeNewParams, opts ...option.RequestOption) (res *IamAPIKeyScopeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/api_keys/%s/scopes", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Replaces a scope statement's effect and actions. Both are required. A change
// applies to new requests within five seconds.
//
// Its action is `organization_api_keys.update`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyScopeService) Update(ctx context.Context, scopeID string, params IamAPIKeyScopeUpdateParams, opts ...option.RequestOption) (res *IamAPIKeyScopeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if scopeID == "" {
		err = errors.New("missing required scope_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/api_keys/%s/scopes/%s", url.PathEscape(params.ID), scopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, params, &res, opts...)
	return res, err
}

// Lists the scope statements of an API key, oldest first. A key without scope
// statements may do everything its user may do.
//
// Its action is `organization_api_keys.read`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyScopeService) List(ctx context.Context, id string, query IamAPIKeyScopeListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamAPIKeyScope], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/api_keys/%s/scopes", url.PathEscape(id))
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

// Lists the scope statements of an API key, oldest first. A key without scope
// statements may do everything its user may do.
//
// Its action is `organization_api_keys.read`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyScopeService) ListAutoPaging(ctx context.Context, id string, query IamAPIKeyScopeListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamAPIKeyScope] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, id, query, opts...))
}

// Deletes one scope statement. A key left without scope statements is no longer
// narrowed.
//
// Its action is `organization_api_keys.update`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyScopeService) Delete(ctx context.Context, scopeID string, body IamAPIKeyScopeDeleteParams, opts ...option.RequestOption) (res *IamAPIKeyScopeResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if scopeID == "" {
		err = errors.New("missing required scope_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/api_keys/%s/scopes/%s", url.PathEscape(body.ID), scopeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamAPIKeyScope struct {
	// The scope statement's ID.
	ID string `json:"id" api:"required" format:"uuid"`
	// Action IDs, wildcards such as `number_order.*`, or `*`.
	Actions []string `json:"actions" api:"required"`
	// The API key the statement narrows.
	APIKeyID string `json:"api_key_id" api:"required"`
	// When the statement was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Whether the statement allows or denies its actions to the key.
	//
	// Any of "allow", "deny".
	Effect IamAPIKeyScopeEffect `json:"effect" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "api_key_scope".
	RecordType IamAPIKeyScopeRecordType `json:"record_type" api:"required"`
	// When the statement was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Actions     respjson.Field
		APIKeyID    respjson.Field
		CreatedAt   respjson.Field
		Effect      respjson.Field
		RecordType  respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamAPIKeyScope) RawJSON() string { return r.JSON.raw }
func (r *IamAPIKeyScope) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions to the key.
type IamAPIKeyScopeEffect string

const (
	IamAPIKeyScopeEffectAllow IamAPIKeyScopeEffect = "allow"
	IamAPIKeyScopeEffectDeny  IamAPIKeyScopeEffect = "deny"
)

// Identifies the type of the resource.
type IamAPIKeyScopeRecordType string

const (
	IamAPIKeyScopeRecordTypeAPIKeyScope IamAPIKeyScopeRecordType = "api_key_scope"
)

type IamAPIKeyScopeResponse struct {
	Data IamAPIKeyScope `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamAPIKeyScopeResponse) RawJSON() string { return r.JSON.raw }
func (r *IamAPIKeyScopeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamAPIKeyScopeNewParams struct {
	// Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`,
	// which covers every action ID that starts with `number_order.`, or `*`, which
	// covers every action. Every entry must match the catalog. Duplicates are removed.
	Actions []string `json:"actions,omitzero" api:"required"`
	// Whether the statement allows or denies its actions to the key.
	//
	// Any of "allow", "deny".
	Effect IamAPIKeyScopeNewParamsEffect `json:"effect,omitzero"`
	paramObj
}

func (r IamAPIKeyScopeNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamAPIKeyScopeNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamAPIKeyScopeNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions to the key.
type IamAPIKeyScopeNewParamsEffect string

const (
	IamAPIKeyScopeNewParamsEffectAllow IamAPIKeyScopeNewParamsEffect = "allow"
	IamAPIKeyScopeNewParamsEffectDeny  IamAPIKeyScopeNewParamsEffect = "deny"
)

type IamAPIKeyScopeUpdateParams struct {
	ID string `path:"id" api:"required" json:"-"`
	// Exact action IDs from `GET /v2/iam/actions`, wildcards such as `number_order.*`,
	// which covers every action ID that starts with `number_order.`, or `*`, which
	// covers every action. Every entry must match the catalog. Duplicates are removed.
	Actions []string `json:"actions,omitzero" api:"required"`
	// Whether the statement allows or denies its actions to the key.
	//
	// Any of "allow", "deny".
	Effect IamAPIKeyScopeUpdateParamsEffect `json:"effect,omitzero" api:"required"`
	paramObj
}

func (r IamAPIKeyScopeUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamAPIKeyScopeUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamAPIKeyScopeUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the statement allows or denies its actions to the key.
type IamAPIKeyScopeUpdateParamsEffect string

const (
	IamAPIKeyScopeUpdateParamsEffectAllow IamAPIKeyScopeUpdateParamsEffect = "allow"
	IamAPIKeyScopeUpdateParamsEffectDeny  IamAPIKeyScopeUpdateParamsEffect = "deny"
)

type IamAPIKeyScopeListParams struct {
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamAPIKeyScopeListParams]'s query parameters as
// `url.Values`.
func (r IamAPIKeyScopeListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type IamAPIKeyScopeDeleteParams struct {
	ID string `path:"id" api:"required" json:"-"`
	paramObj
}
