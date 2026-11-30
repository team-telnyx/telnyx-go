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

// Brand operations
//
// Messaging10dlcBrandExternalVettingService contains methods and other services
// that help with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessaging10dlcBrandExternalVettingService] method instead.
type Messaging10dlcBrandExternalVettingService struct {
	Options []option.RequestOption
}

// NewMessaging10dlcBrandExternalVettingService generates a new service that
// applies the given options to each request. These options are applied after the
// parent client's options (if there is one), and before any request-specific
// options.
func NewMessaging10dlcBrandExternalVettingService(opts ...option.RequestOption) (r Messaging10dlcBrandExternalVettingService) {
	r = Messaging10dlcBrandExternalVettingService{}
	r.Options = opts
	return
}

// Get list of external vetting records for a given brand. Only ACTIVE records are
// returned unless `vettingStatus` is set.
func (r *Messaging10dlcBrandExternalVettingService) List(ctx context.Context, brandID string, query Messaging10dlcBrandExternalVettingListParams, opts ...option.RequestOption) (res *[]ExternalVetting, err error) {
	opts = slices.Concat(r.Options, opts)
	if brandID == "" {
		err = errors.New("missing required brandId parameter")
		return nil, err
	}
	path := fmt.Sprintf("10dlc/brand/%s/externalVetting", url.PathEscape(brandID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// This operation can be used to import an external vetting record from a
// TCR-approved vetting provider. If the vetting provider confirms validity of the
// record, it will be saved with the brand and will be considered for future
// campaign qualification.
func (r *Messaging10dlcBrandExternalVettingService) Imports(ctx context.Context, brandID string, body Messaging10dlcBrandExternalVettingImportsParams, opts ...option.RequestOption) (res *ExternalVetting10dlc, err error) {
	opts = slices.Concat(r.Options, opts)
	if brandID == "" {
		err = errors.New("missing required brandId parameter")
		return nil, err
	}
	path := fmt.Sprintf("10dlc/brand/%s/externalVetting", url.PathEscape(brandID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Order new external vetting for a brand.
//
// Duplicate orders for the same `evpId` and `vettingClass` return `400` with code
// `10012` if a successful vetting exists within the last 180 days, or one is
// currently being processed. Failed vettings can be retried immediately.
func (r *Messaging10dlcBrandExternalVettingService) Order(ctx context.Context, brandID string, body Messaging10dlcBrandExternalVettingOrderParams, opts ...option.RequestOption) (res *ExternalVetting10dlc, err error) {
	opts = slices.Concat(r.Options, opts)
	if brandID == "" {
		err = errors.New("missing required brandId parameter")
		return nil, err
	}
	path := fmt.Sprintf("10dlc/brand/%s/externalVetting", url.PathEscape(brandID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type ExternalVetting struct {
	// Vetting submission date. This is the date when the vetting request is generated
	// in ISO 8601 format.
	CreateDate string `json:"createDate"`
	// External vetting provider ID for the brand.
	EvpID string `json:"evpId"`
	// Vetting effective date. This is the date when vetting was completed, or the
	// starting effective date in ISO 8601 format. If this date is missing, then the
	// vetting was not complete or not valid.
	VettedDate string `json:"vettedDate"`
	// Identifies the vetting classification.
	VettingClass string `json:"vettingClass"`
	// Unique ID that identifies a vetting transaction performed by a vetting provider.
	// This ID is provided by the vetting provider at time of vetting.
	VettingID string `json:"vettingId"`
	// Vetting score ranging from 0-100.
	VettingScore int64 `json:"vettingScore"`
	// Required by some providers for vetting record confirmation.
	VettingToken string `json:"vettingToken"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreateDate   respjson.Field
		EvpID        respjson.Field
		VettedDate   respjson.Field
		VettingClass respjson.Field
		VettingID    respjson.Field
		VettingScore respjson.Field
		VettingToken respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExternalVetting) RawJSON() string { return r.JSON.raw }
func (r *ExternalVetting) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ExternalVetting10dlc struct {
	// Vetting submission date. This is the date when the vetting request is generated
	// in ISO 8601 format.
	CreateDate string `json:"createDate"`
	// External vetting provider ID for the brand.
	EvpID string `json:"evpId"`
	// Date the vet actually expired, in ISO 8601 format. Null while the record is
	// active, and can also be null on some expired records.
	ExpirationDate time.Time `json:"expirationDate" api:"nullable" format:"date-time"`
	// Expiry date assigned to the vet by the vetting provider, in ISO 8601 format.
	// This may differ from the date the vet actually expired (see expirationDate).
	ValidUntil time.Time `json:"validUntil" api:"nullable" format:"date-time"`
	// Vetting effective date. This is the date when vetting was completed, or the
	// starting effective date in ISO 8601 format. If this date is missing, then the
	// vetting was not complete or not valid.
	VettedDate string `json:"vettedDate"`
	// Identifies the vetting classification.
	VettingClass string `json:"vettingClass"`
	// Unique ID that identifies a vetting transaction performed by a vetting provider.
	// This ID is provided by the vetting provider at time of vetting.
	VettingID string `json:"vettingId"`
	// Vetting score ranging from 0-100.
	VettingScore int64 `json:"vettingScore"`
	// Status of the vetting record.
	//
	// Any of "PENDING", "UNSCORE", "ACTIVE", "FAILED", "EXPIRED".
	VettingStatus ExternalVetting10dlcVettingStatus `json:"vettingStatus"`
	// Required by some providers for vetting record confirmation.
	VettingToken string `json:"vettingToken"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreateDate     respjson.Field
		EvpID          respjson.Field
		ExpirationDate respjson.Field
		ValidUntil     respjson.Field
		VettedDate     respjson.Field
		VettingClass   respjson.Field
		VettingID      respjson.Field
		VettingScore   respjson.Field
		VettingStatus  respjson.Field
		VettingToken   respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExternalVetting10dlc) RawJSON() string { return r.JSON.raw }
func (r *ExternalVetting10dlc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the vetting record.
type ExternalVetting10dlcVettingStatus string

const (
	ExternalVetting10dlcVettingStatusPending ExternalVetting10dlcVettingStatus = "PENDING"
	ExternalVetting10dlcVettingStatusUnscore ExternalVetting10dlcVettingStatus = "UNSCORE"
	ExternalVetting10dlcVettingStatusActive  ExternalVetting10dlcVettingStatus = "ACTIVE"
	ExternalVetting10dlcVettingStatusFailed  ExternalVetting10dlcVettingStatus = "FAILED"
	ExternalVetting10dlcVettingStatusExpired ExternalVetting10dlcVettingStatus = "EXPIRED"
)

type Messaging10dlcBrandExternalVettingListParams struct {
	// Filter vetting records by status. Repeat the parameter to include multiple
	// statuses, for example `?vettingStatus=ACTIVE&vettingStatus=EXPIRED`.
	//
	// Any of "PENDING", "UNSCORE", "ACTIVE", "FAILED", "EXPIRED".
	VettingStatus []string `query:"vettingStatus,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [Messaging10dlcBrandExternalVettingListParams]'s query
// parameters as `url.Values`.
func (r Messaging10dlcBrandExternalVettingListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type Messaging10dlcBrandExternalVettingImportsParams struct {
	// External vetting provider ID for the brand.
	EvpID string `json:"evpId" api:"required"`
	// Unique ID that identifies a vetting transaction performed by a vetting provider.
	// This ID is provided by the vetting provider at time of vetting.
	VettingID string `json:"vettingId" api:"required"`
	// Required by some providers for vetting record confirmation.
	VettingToken param.Opt[string] `json:"vettingToken,omitzero"`
	paramObj
}

func (r Messaging10dlcBrandExternalVettingImportsParams) MarshalJSON() (data []byte, err error) {
	type shadow Messaging10dlcBrandExternalVettingImportsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *Messaging10dlcBrandExternalVettingImportsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type Messaging10dlcBrandExternalVettingOrderParams struct {
	// External vetting provider ID for the brand.
	EvpID string `json:"evpId" api:"required"`
	// Identifies the vetting classification.
	VettingClass string `json:"vettingClass" api:"required"`
	paramObj
}

func (r Messaging10dlcBrandExternalVettingOrderParams) MarshalJSON() (data []byte, err error) {
	type shadow Messaging10dlcBrandExternalVettingOrderParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *Messaging10dlcBrandExternalVettingOrderParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
