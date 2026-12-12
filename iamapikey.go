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

// The API keys of every user of the organization, the owner's included.
//
// IamAPIKeyService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamAPIKeyService] method instead.
type IamAPIKeyService struct {
	Options []option.RequestOption
	// The API keys of every user of the organization, the owner's included.
	Actions IamAPIKeyActionService
	// Statements on one API key that narrow what it may do.
	Scopes IamAPIKeyScopeService
}

// NewIamAPIKeyService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamAPIKeyService(opts ...option.RequestOption) (r IamAPIKeyService) {
	r = IamAPIKeyService{}
	r.Options = opts
	r.Actions = NewIamAPIKeyActionService(opts...)
	r.Scopes = NewIamAPIKeyScopeService(opts...)
	return
}

// Lists the API keys of every user of the organization, the owner's included,
// newest first, with each key's user, status, and when it was last used. Deleted
// keys and the keys of blocked users are not listed. API keys are created in
// Mission Control Portal or at `POST /v2/api_keys`, and a key's value is never
// returned here.
//
// Its action is `organization_api_keys.read`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyService) List(ctx context.Context, query IamAPIKeyListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[IamAPIKey], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "iam/api_keys"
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

// Lists the API keys of every user of the organization, the owner's included,
// newest first, with each key's user, status, and when it was last used. Deleted
// keys and the keys of blocked users are not listed. API keys are created in
// Mission Control Portal or at `POST /v2/api_keys`, and a key's value is never
// returned here.
//
// Its action is `organization_api_keys.read`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyService) ListAutoPaging(ctx context.Context, query IamAPIKeyListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[IamAPIKey] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Deletes an API key of any user of the organization, which revokes it for good.
// The response shows the key as it was just before the deletion.
//
// Its action is `organization_api_keys.delete`. The organization owner can always
// call this endpoint. Once the organization has enabled IAM, so can a user whose
// roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *IamAPIKeyResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/api_keys/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type IamAPIKey struct {
	// The API key's ID, starting with `KEY`. It is the part of the key before the `_`.
	ID string `json:"id" api:"required"`
	// When the key was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When the key expires. `null` for a key that never expires.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// When the key last authenticated a request. `null` until it is used.
	LastUsedAt time.Time `json:"last_used_at" api:"required" format:"date-time"`
	// The organization the key belongs to.
	OrganizationID string `json:"organization_id" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "api_key".
	RecordType IamAPIKeyRecordType `json:"record_type" api:"required"`
	// The key's status.
	//
	// Any of "active", "inactive", "expired", "deleted".
	Status IamAPIKeyStatus `json:"status" api:"required"`
	// Labels the key's user set on it.
	Tags []string `json:"tags" api:"required"`
	// When the key was last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// The user the key belongs to.
	UserID string `json:"user_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedAt      respjson.Field
		ExpiresAt      respjson.Field
		LastUsedAt     respjson.Field
		OrganizationID respjson.Field
		RecordType     respjson.Field
		Status         respjson.Field
		Tags           respjson.Field
		UpdatedAt      respjson.Field
		UserID         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamAPIKey) RawJSON() string { return r.JSON.raw }
func (r *IamAPIKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamAPIKeyRecordType string

const (
	IamAPIKeyRecordTypeAPIKey IamAPIKeyRecordType = "api_key"
)

// The key's status.
type IamAPIKeyStatus string

const (
	IamAPIKeyStatusActive   IamAPIKeyStatus = "active"
	IamAPIKeyStatusInactive IamAPIKeyStatus = "inactive"
	IamAPIKeyStatusExpired  IamAPIKeyStatus = "expired"
	IamAPIKeyStatusDeleted  IamAPIKeyStatus = "deleted"
)

type IamAPIKeyResponse struct {
	Data IamAPIKey `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamAPIKeyResponse) RawJSON() string { return r.JSON.raw }
func (r *IamAPIKeyResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamAPIKeyListParams struct {
	// Keeps the keys of this user.
	FilterUserID param.Opt[string] `query:"filter[user_id],omitzero" json:"-"`
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// The number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Keeps the keys with these statuses. One value, or several separated by commas.
	//
	// Any of "active", "inactive".
	FilterStatus []string `query:"filter[status],omitzero" json:"-"`
	// Leaves out the keys with this status.
	//
	// Any of "active", "inactive".
	FilterStatusNe IamAPIKeyListParamsFilterStatusNe `query:"filter[status][ne],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [IamAPIKeyListParams]'s query parameters as `url.Values`.
func (r IamAPIKeyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Leaves out the keys with this status.
type IamAPIKeyListParamsFilterStatusNe string

const (
	IamAPIKeyListParamsFilterStatusNeActive   IamAPIKeyListParamsFilterStatusNe = "active"
	IamAPIKeyListParamsFilterStatusNeInactive IamAPIKeyListParamsFilterStatusNe = "inactive"
)
