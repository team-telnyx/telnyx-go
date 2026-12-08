// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Usage data reporting across Telnyx products
//
// UsageReportService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewUsageReportService] method instead.
type UsageReportService struct {
	Options []option.RequestOption
}

// NewUsageReportService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewUsageReportService(opts ...option.RequestOption) (r UsageReportService) {
	r = UsageReportService{}
	r.Options = opts
	return
}

// Get Telnyx usage data by product, broken out by the specified dimensions
func (r *UsageReportService) List(ctx context.Context, params UsageReportListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[UsageReportListResponse], err error) {
	var raw *http.Response
	if !param.IsOmitted(params.AuthorizationBearer) {
		opts = append(opts, option.WithHeader("authorization_bearer", fmt.Sprintf("%v", params.AuthorizationBearer.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "usage_reports"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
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

// Get Telnyx usage data by product, broken out by the specified dimensions
func (r *UsageReportService) ListAutoPaging(ctx context.Context, params UsageReportListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[UsageReportListResponse] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, params, opts...))
}

// Get the Usage Reports options for querying usage, including the products
// available and their respective metrics and dimensions
func (r *UsageReportService) GetOptions(ctx context.Context, params UsageReportGetOptionsParams, opts ...option.RequestOption) (res *UsageReportGetOptionsResponse, err error) {
	if !param.IsOmitted(params.AuthorizationBearer) {
		opts = append(opts, option.WithHeader("authorization_bearer", fmt.Sprintf("%v", params.AuthorizationBearer.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "usage_reports/options"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// List the products the account has usage on in the time range, with the record
// count and the total cost in each currency. Products with no usage are omitted.
// Use it to find which products to request from the usage reports endpoint.
//
// Provide either `date_range` or both `start_date` and `end_date`. The time range
// can span at most 31 days. Usage is counted by the hour, so the range is widened
// to whole UTC hours, and `meta` returns the range that was counted.
func (r *UsageReportService) GetSummary(ctx context.Context, params UsageReportGetSummaryParams, opts ...option.RequestOption) (res *UsageReportGetSummaryResponse, err error) {
	if !param.IsOmitted(params.AuthorizationBearer) {
		opts = append(opts, option.WithHeader("authorization_bearer", fmt.Sprintf("%v", params.AuthorizationBearer.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "usage_reports/summary"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

type UsageReportListResponse map[string]any

// An object following one of the schemas published in
// https://developers.telnyx.com/docs/api/v2/detail-records
type UsageReportGetOptionsResponse struct {
	// Collection of product description
	Data []UsageReportGetOptionsResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageReportGetOptionsResponse) RawJSON() string { return r.JSON.raw }
func (r *UsageReportGetOptionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An object following one of the schemas published in
// https://developers.telnyx.com/docs/api/v2/detail-records
type UsageReportGetOptionsResponseData struct {
	// Telnyx Product
	Product string `json:"product"`
	// Telnyx Product Dimensions
	ProductDimensions []string `json:"product_dimensions"`
	// Telnyx Product Metrics
	ProductMetrics []string `json:"product_metrics"`
	// Subproducts if applicable
	RecordTypes []UsageReportGetOptionsResponseDataRecordType `json:"record_types"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Product           respjson.Field
		ProductDimensions respjson.Field
		ProductMetrics    respjson.Field
		RecordTypes       respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageReportGetOptionsResponseData) RawJSON() string { return r.JSON.raw }
func (r *UsageReportGetOptionsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// An object following one of the schemas published in
// https://developers.telnyx.com/docs/api/v2/detail-records
type UsageReportGetOptionsResponseDataRecordType struct {
	// Telnyx Product Dimensions
	ProductDimensions []string `json:"product_dimensions"`
	// Telnyx Product Metrics
	ProductMetrics []string `json:"product_metrics"`
	// Telnyx Product type
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ProductDimensions respjson.Field
		ProductMetrics    respjson.Field
		RecordType        respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageReportGetOptionsResponseDataRecordType) RawJSON() string { return r.JSON.raw }
func (r *UsageReportGetOptionsResponseDataRecordType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type UsageReportGetSummaryResponse struct {
	Data []UsageReportGetSummaryResponseData `json:"data"`
	// The time range the summary covers, widened to whole UTC hours
	Meta UsageReportGetSummaryResponseMeta `json:"meta"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageReportGetSummaryResponse) RawJSON() string { return r.JSON.raw }
func (r *UsageReportGetSummaryResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Usage of one product in the time range
type UsageReportGetSummaryResponseData struct {
	// Total cost per currency. Empty when the product records no cost
	Costs []UsageReportGetSummaryResponseDataCost `json:"costs"`
	// Product name, as accepted by the usage reports endpoint
	Product string `json:"product"`
	// Number of usage records
	RecordCount int64 `json:"record_count"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Costs       respjson.Field
		Product     respjson.Field
		RecordCount respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageReportGetSummaryResponseData) RawJSON() string { return r.JSON.raw }
func (r *UsageReportGetSummaryResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Total cost of one product in one currency
type UsageReportGetSummaryResponseDataCost struct {
	// Total cost in that currency
	Amount float64 `json:"amount"`
	// ISO 4217 currency code
	Currency string `json:"currency"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageReportGetSummaryResponseDataCost) RawJSON() string { return r.JSON.raw }
func (r *UsageReportGetSummaryResponseDataCost) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The time range the summary covers, widened to whole UTC hours
type UsageReportGetSummaryResponseMeta struct {
	// End of the range counted (exclusive). UTC, YYYY-MM-DDThh:mm:ss.fffZ
	EndTime string `json:"end_time"`
	// Start of the range counted (inclusive). UTC, YYYY-MM-DDThh:mm:ss.fffZ
	StartTime string `json:"start_time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EndTime     respjson.Field
		StartTime   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageReportGetSummaryResponseMeta) RawJSON() string { return r.JSON.raw }
func (r *UsageReportGetSummaryResponseMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type UsageReportListParams struct {
	// Breakout by specified product dimensions
	Dimensions []string `query:"dimensions,omitzero" api:"required" json:"-"`
	// Specified product usage values
	Metrics []string `query:"metrics,omitzero" api:"required" json:"-"`
	// Product to report on, for example `sip-trunking` or `messaging`. The valid
	// values are the `product` values returned by `GET /usage_reports/options`;
	// `GET /usage_reports/summary` returns the products with usage in a time range.
	Product string `query:"product" api:"required" json:"-"`
	// A more user-friendly way to specify the timespan you want to filter by. More
	// options can be found in the Telnyx API Reference docs.
	DateRange param.Opt[string] `query:"date_range,omitzero" json:"-"`
	// The end date for the time range you are interested in. The maximum time range is
	// 31 days. Format: YYYY-MM-DDTHH:mm:ssZ
	EndDate param.Opt[string] `query:"end_date,omitzero" json:"-"`
	// Filter records on dimensions
	Filter param.Opt[string] `query:"filter,omitzero" json:"-"`
	// Return the aggregations for all Managed Accounts under the user making the
	// request.
	ManagedAccounts param.Opt[bool]  `query:"managed_accounts,omitzero" json:"-"`
	PageNumber      param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize        param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// The start date for the time range you are interested in. The maximum time range
	// is 31 days. Format: YYYY-MM-DDTHH:mm:ssZ
	StartDate param.Opt[string] `query:"start_date,omitzero" json:"-"`
	// Authenticates the request with your Telnyx API V2 KEY
	AuthorizationBearer param.Opt[string] `header:"authorization_bearer,omitzero" json:"-"`
	// Specify the response format (csv or json). JSON is returned by default, even if
	// not specified.
	//
	// Any of "csv", "json".
	Format UsageReportListParamsFormat `query:"format,omitzero" json:"-"`
	// Specifies the sort order for results
	Sort []string `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [UsageReportListParams]'s query parameters as `url.Values`.
func (r UsageReportListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Specify the response format (csv or json). JSON is returned by default, even if
// not specified.
type UsageReportListParamsFormat string

const (
	UsageReportListParamsFormatCsv  UsageReportListParamsFormat = "csv"
	UsageReportListParamsFormatJson UsageReportListParamsFormat = "json"
)

type UsageReportGetOptionsParams struct {
	// Product to return options (dimensions and metrics) for, for example
	// `sip-trunking` or `messaging`. Omit it to return every product, which is the
	// full list of valid `product` values.
	Product param.Opt[string] `query:"product,omitzero" json:"-"`
	// Authenticates the request with your Telnyx API V2 KEY
	AuthorizationBearer param.Opt[string] `header:"authorization_bearer,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [UsageReportGetOptionsParams]'s query parameters as
// `url.Values`.
func (r UsageReportGetOptionsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type UsageReportGetSummaryParams struct {
	// A date literal that sets the time range, used instead of `start_date` and
	// `end_date`. The range it resolves to can span at most 31 days.
	DateRange param.Opt[string] `query:"date_range,omitzero" json:"-"`
	// The end of the time range (exclusive). Usage is counted by the hour, so an hour
	// that starts before the end is included in full. The maximum time range is 31
	// days. Format: YYYY-MM-DDTHH:mm:ssZ
	EndDate param.Opt[string] `query:"end_date,omitzero" json:"-"`
	// The start of the time range. Usage is counted by the hour, so the start is
	// rounded down to the hour. The maximum time range is 31 days. Format:
	// YYYY-MM-DDTHH:mm:ssZ
	StartDate param.Opt[string] `query:"start_date,omitzero" json:"-"`
	// Authenticates the request with your Telnyx API V2 KEY
	AuthorizationBearer param.Opt[string] `header:"authorization_bearer,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [UsageReportGetSummaryParams]'s query parameters as
// `url.Values`.
func (r UsageReportGetSummaryParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
