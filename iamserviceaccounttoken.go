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

// The credentials a service account authenticates with.
//
// IamServiceAccountTokenService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamServiceAccountTokenService] method instead.
type IamServiceAccountTokenService struct {
	Options []option.RequestOption
	// The credentials a service account authenticates with.
	Actions IamServiceAccountTokenActionService
}

// NewIamServiceAccountTokenService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewIamServiceAccountTokenService(opts ...option.RequestOption) (r IamServiceAccountTokenService) {
	r = IamServiceAccountTokenService{}
	r.Options = opts
	r.Actions = NewIamServiceAccountTokenActionService(opts...)
	return
}

// Creates a token for an active service account and returns its value in `token`.
// The value is shown only in this response, so store it when it is created. The
// workload sends it as `Authorization: Bearer <token>`. Once the organization has
// enabled IAM, the service account's roles decide each request it sends. A token
// without `expires_at` never expires.
//
// This endpoint takes an API key or a Mission Control Portal session, not an OAuth
// access token.
//
// Its action is `service_account_tokens.create`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenService) New(ctx context.Context, id string, body IamServiceAccountTokenNewParams, opts ...option.RequestOption) (res *IamServiceAccountTokenNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/tokens", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns one token of a service account, without its value.
//
// Its action is `service_account_tokens.read`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenService) Get(ctx context.Context, tokenID string, query IamServiceAccountTokenGetParams, opts ...option.RequestOption) (res *IamServiceAccountTokenResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if tokenID == "" {
		err = errors.New("missing required token_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/tokens/%s", query.ID, url.PathEscape(tokenID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Changes a token's name, its tags, or both. A field left out keeps its value. The
// service account must be active.
//
// Its action is `service_account_tokens.update`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenService) Update(ctx context.Context, tokenID string, params IamServiceAccountTokenUpdateParams, opts ...option.RequestOption) (res *IamServiceAccountTokenResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if tokenID == "" {
		err = errors.New("missing required token_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/tokens/%s", params.ID, url.PathEscape(tokenID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Lists a service account's tokens, newest first, without their values. Deleted
// tokens are not listed.
//
// Its action is `service_account_tokens.read`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenService) List(ctx context.Context, id string, query IamServiceAccountTokenListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamServiceAccountToken], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/tokens", id)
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

// Lists a service account's tokens, newest first, without their values. Deleted
// tokens are not listed.
//
// Its action is `service_account_tokens.read`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenService) ListAutoPaging(ctx context.Context, id string, query IamServiceAccountTokenListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamServiceAccountToken] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, id, query, opts...))
}

// Deletes a token. A deleted token no longer authenticates and cannot be activated
// again.
//
// Its action is `service_account_tokens.delete`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenService) Delete(ctx context.Context, tokenID string, body IamServiceAccountTokenDeleteParams, opts ...option.RequestOption) (res *IamServiceAccountTokenResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if tokenID == "" {
		err = errors.New("missing required token_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/tokens/%s", body.ID, url.PathEscape(tokenID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamServiceAccountToken struct {
	// The token's ID, starting with `SAT`.
	ID string `json:"id" api:"required"`
	// When the token was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When the token expires. `null` for a token that never expires. When IAM lifetime
	// enforcement applies, creation requires an explicit expiry within
	// service_account_token_rules.max_lifetime_days from creation. Existing tokens are
	// not rewritten.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// When the token last authenticated a request. `null` until it is used.
	LastUsedAt time.Time `json:"last_used_at" api:"required" format:"date-time"`
	// The token's name, unique among the service account's tokens.
	Name string `json:"name" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "service_account_token".
	RecordType IamServiceAccountTokenRecordType `json:"record_type" api:"required"`
	// The service account the token belongs to.
	ServiceAccountID string `json:"service_account_id" api:"required" format:"uuid"`
	// `inactive` once the token is deactivated, and `expired` once its `expires_at`
	// has passed.
	//
	// Any of "active", "inactive", "expired".
	Status IamServiceAccountTokenStatus `json:"status" api:"required"`
	// Labels for grouping and filtering tokens.
	Tags []string `json:"tags" api:"required"`
	// When the token was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		CreatedAt        respjson.Field
		ExpiresAt        respjson.Field
		LastUsedAt       respjson.Field
		Name             respjson.Field
		RecordType       respjson.Field
		ServiceAccountID respjson.Field
		Status           respjson.Field
		Tags             respjson.Field
		UpdatedAt        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountToken) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountToken) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamServiceAccountTokenRecordType string

const (
	IamServiceAccountTokenRecordTypeServiceAccountToken IamServiceAccountTokenRecordType = "service_account_token"
)

// `inactive` once the token is deactivated, and `expired` once its `expires_at`
// has passed.
type IamServiceAccountTokenStatus string

const (
	IamServiceAccountTokenStatusActive   IamServiceAccountTokenStatus = "active"
	IamServiceAccountTokenStatusInactive IamServiceAccountTokenStatus = "inactive"
	IamServiceAccountTokenStatusExpired  IamServiceAccountTokenStatus = "expired"
)

type IamServiceAccountTokenResponse struct {
	Data IamServiceAccountToken `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountTokenResponse) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountTokenResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountTokenNewResponse struct {
	Data IamServiceAccountTokenNewResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountTokenNewResponse) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountTokenNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountTokenNewResponseData struct {
	// The token's ID, starting with `SAT`.
	ID string `json:"id" api:"required"`
	// The token's value, `<id>_<secret>`. It is returned only in this response.
	Token string `json:"token" api:"required"`
	// When the token was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When the token expires. `null` for a token that never expires.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// When the token last authenticated a request. `null` until it is used.
	LastUsedAt time.Time `json:"last_used_at" api:"required" format:"date-time"`
	// The token's name, unique among the service account's tokens.
	Name string `json:"name" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "service_account_token".
	RecordType string `json:"record_type" api:"required"`
	// The service account the token belongs to.
	ServiceAccountID string `json:"service_account_id" api:"required" format:"uuid"`
	// `inactive` once the token is deactivated, and `expired` once its `expires_at`
	// has passed.
	//
	// Any of "active", "inactive", "expired".
	Status string `json:"status" api:"required"`
	// Labels for grouping and filtering tokens.
	Tags []string `json:"tags" api:"required"`
	// When the token was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID               respjson.Field
		Token            respjson.Field
		CreatedAt        respjson.Field
		ExpiresAt        respjson.Field
		LastUsedAt       respjson.Field
		Name             respjson.Field
		RecordType       respjson.Field
		ServiceAccountID respjson.Field
		Status           respjson.Field
		Tags             respjson.Field
		UpdatedAt        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamServiceAccountTokenNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *IamServiceAccountTokenNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountTokenNewParams struct {
	// The token's name, unique among the service account's tokens.
	Name string `json:"name" api:"required"`
	// When the token expires, in the future. Leave it out for a token that never
	// expires. When IAM lifetime enforcement applies, creation requires an explicit
	// expiry within service_account_token_rules.max_lifetime_days from creation.
	// Existing tokens are not rewritten.
	ExpiresAt param.Opt[time.Time] `json:"expires_at,omitzero" format:"date-time"`
	// Up to 10 labels for grouping and filtering tokens, each up to 150 characters.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r IamServiceAccountTokenNewParams) MarshalJSON() (data []byte, err error) {
	type shadow IamServiceAccountTokenNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamServiceAccountTokenNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountTokenGetParams struct {
	ID string `path:"id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type IamServiceAccountTokenUpdateParams struct {
	ID string `path:"id" api:"required" format:"uuid" json:"-"`
	// The token's name, unique among the service account's tokens.
	Name param.Opt[string] `json:"name,omitzero"`
	// Up to 10 labels for grouping and filtering tokens, each up to 150 characters.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r IamServiceAccountTokenUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow IamServiceAccountTokenUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamServiceAccountTokenUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamServiceAccountTokenListParams struct {
	// Keeps the tokens whose name contains this text, without regard to case.
	FilterNameContains param.Opt[string] `query:"filter[name][contains],omitzero" json:"-"`
	// `true` keeps the tokens that have authenticated a request, and `false` the
	// tokens never used.
	FilterUsed param.Opt[bool] `query:"filter[used],omitzero" json:"-"`
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Keeps the tokens with these statuses. One value, or several separated by commas.
	//
	// Any of "active", "inactive", "expired".
	FilterStatus []string `query:"filter[status],omitzero" json:"-"`
	// Keeps the tokens with at least one of these tags. Repeat the parameter for each
	// tag.
	FilterTagsOverlaps []string `query:"filter[tags][overlaps],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamServiceAccountTokenListParams]'s query parameters as
// `url.Values`.
func (r IamServiceAccountTokenListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type IamServiceAccountTokenDeleteParams struct {
	ID string `path:"id" api:"required" format:"uuid" json:"-"`
	paramObj
}
