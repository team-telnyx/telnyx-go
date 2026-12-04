// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
	"github.com/team-telnyx/telnyx-go/v4/shared"
)

// Number search
//
// AvailablePhoneNumberService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAvailablePhoneNumberService] method instead.
type AvailablePhoneNumberService struct {
	Options []option.RequestOption
}

// NewAvailablePhoneNumberService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAvailablePhoneNumberService(opts ...option.RequestOption) (r AvailablePhoneNumberService) {
	r = AvailablePhoneNumberService{}
	r.Options = opts
	return
}

// Searches the Telnyx inventory for available phone numbers. Filters support
// number patterns, location, number type, features, reservability, and other
// inventory constraints; the response includes matching numbers and search
// metadata.
func (r *AvailablePhoneNumberService) List(ctx context.Context, query AvailablePhoneNumberListParams, opts ...option.RequestOption) (res *AvailablePhoneNumberListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "available_phone_numbers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type AvailablePhoneNumberListResponse struct {
	Data     []AvailablePhoneNumberListResponseData `json:"data"`
	Meta     shared.AvailablePhoneNumbersMetadata   `json:"meta"`
	Metadata shared.AvailablePhoneNumbersMetadata   `json:"metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		Metadata    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AvailablePhoneNumberListResponse) RawJSON() string { return r.JSON.raw }
func (r *AvailablePhoneNumberListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AvailablePhoneNumberListResponseData struct {
	// Specifies whether the phone number is an exact match based on the search
	// criteria or not.
	BestEffort      bool                   `json:"best_effort"`
	CostInformation shared.CostInformation `json:"cost_information"`
	Features        []shared.Feature       `json:"features"`
	PhoneNumber     string                 `json:"phone_number"`
	// Specifies whether the phone number can receive calls immediately after purchase
	// or not.
	Quickship bool `json:"quickship"`
	// Any of "available_phone_number".
	RecordType        string                     `json:"record_type"`
	RegionInformation []shared.RegionInformation `json:"region_information"`
	// Specifies whether the phone number can be reserved before purchase or not.
	Reservable   bool   `json:"reservable"`
	VanityFormat string `json:"vanity_format"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BestEffort        respjson.Field
		CostInformation   respjson.Field
		Features          respjson.Field
		PhoneNumber       respjson.Field
		Quickship         respjson.Field
		RecordType        respjson.Field
		RegionInformation respjson.Field
		Reservable        respjson.Field
		VanityFormat      respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AvailablePhoneNumberListResponseData) RawJSON() string { return r.JSON.raw }
func (r *AvailablePhoneNumberListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AvailablePhoneNumberListParams struct {
	// Consolidated filter parameter (deepObject style). Originally:
	// filter[phone_number], filter[locality], filter[administrative_area],
	// filter[country_code], filter[national_destination_code], filter[rate_center],
	// filter[phone_number_type], filter[features], filter[limit], filter[best_effort],
	// filter[quickship], filter[reservable], filter[exclude_held_numbers]
	Filter AvailablePhoneNumberListParamsFilter `query:"filter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AvailablePhoneNumberListParams]'s query parameters as
// `url.Values`.
func (r AvailablePhoneNumberListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally:
// filter[phone_number], filter[locality], filter[administrative_area],
// filter[country_code], filter[national_destination_code], filter[rate_center],
// filter[phone_number_type], filter[features], filter[limit], filter[best_effort],
// filter[quickship], filter[reservable], filter[exclude_held_numbers]
type AvailablePhoneNumberListParamsFilter struct {
	// Find numbers in a particular US state or CA province.
	AdministrativeArea param.Opt[string] `query:"administrative_area,omitzero" json:"-"`
	// When true, filters available warehouse inventory to numbers whose modified_on
	// timestamp is at least 120 days old. Reserved or held numbers are not subject to
	// this age condition; behavior for other inventory providers may differ.
	AgedNumbers param.Opt[bool] `query:"aged_numbers,omitzero" json:"-"`
	// Filter to determine if best effort results should be included. Only available in
	// USA/CANADA.
	BestEffort param.Opt[bool] `query:"best_effort,omitzero" json:"-"`
	// Return consecutive blocks of available numbers. Determines the block size for
	// consecutive number search.
	Consecutive param.Opt[int64] `query:"consecutive,omitzero" json:"-"`
	// Filter phone numbers by country.
	CountryCode param.Opt[string] `query:"country_code,omitzero" json:"-"`
	// Filter to exclude phone numbers that are currently on hold/reserved for your
	// account.
	ExcludeHeldNumbers param.Opt[bool] `query:"exclude_held_numbers,omitzero" json:"-"`
	// When true, excludes numbers previously owned by the account.
	ExcludePrevOwnedNumbers param.Opt[bool] `query:"exclude_prev_owned_numbers,omitzero" json:"-"`
	// Filter to numbers that support international SMS.
	InternationalSMSCapable param.Opt[bool] `query:"international_sms_capable,omitzero" json:"-"`
	// Limits the number of results. Defaults to 50. Values above the normal limit of
	// 500 are clamped; account-specific limits may differ.
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter phone numbers by city.
	Locality param.Opt[string] `query:"locality,omitzero" json:"-"`
	// When true, returns only numbers currently reserved for the account.
	OnlyReservedNumbers param.Opt[bool] `query:"only_reserved_numbers,omitzero" json:"-"`
	// Filter to exclude phone numbers that need additional time after to purchase to
	// activate. Only applicable for +1 toll_free numbers.
	Quickship param.Opt[bool] `query:"quickship,omitzero" json:"-"`
	// Filter phone numbers by rate center. This filter is only applicable to USA and
	// Canada numbers.
	RateCenter param.Opt[string] `query:"rate_center,omitzero" json:"-"`
	// Filter to ensure only numbers that can be reserved are included in the results.
	Reservable param.Opt[bool] `query:"reservable,omitzero" json:"-"`
	// When true, filters for numbers eligible for a Telnyx bundle, not numbers already
	// assigned to a bundle.
	TelnyxBundle param.Opt[bool] `query:"telnyx_bundle,omitzero" json:"-"`
	// Filter phone numbers with specific features.
	//
	// Any of "sms", "mms", "voice", "fax", "emergency", "hd_voice",
	// "international_sms", "local_calling", "sms_in", "sms_out".
	Features []string `query:"features,omitzero" json:"-"`
	// Filter by the national destination code (area code) of the number. Accepts a
	// single value, a comma-separated list, or repeated parameters.
	NationalDestinationCode []string `query:"national_destination_code,omitzero" json:"-"`
	// Filter phone numbers by pattern matching.
	PhoneNumber AvailablePhoneNumberListParamsFilterPhoneNumber `query:"phone_number,omitzero" json:"-"`
	// Filter phone numbers by number type.
	//
	// Any of "local", "toll_free", "mobile", "national", "shared_cost".
	PhoneNumberType string `query:"phone_number_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AvailablePhoneNumberListParamsFilter]'s query parameters as
// `url.Values`.
func (r AvailablePhoneNumberListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter phone numbers by pattern matching.
type AvailablePhoneNumberListParamsFilterPhoneNumber struct {
	// Filter numbers containing a pattern (excludes NDC if used with
	// `national_destination_code` filter).
	Contains param.Opt[string] `query:"contains,omitzero" json:"-"`
	// Filter numbers ending with a pattern (excludes NDC if used with
	// `national_destination_code` filter).
	EndsWith param.Opt[string] `query:"ends_with,omitzero" json:"-"`
	// Filter numbers starting with a pattern (excludes NDC if used with
	// `national_destination_code` filter).
	StartsWith param.Opt[string] `query:"starts_with,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AvailablePhoneNumberListParamsFilterPhoneNumber]'s query
// parameters as `url.Values`.
func (r AvailablePhoneNumberListParamsFilterPhoneNumber) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
