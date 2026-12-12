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
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
	"github.com/tidwall/gjson"
)

// NetworkCoverageService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewNetworkCoverageService] method instead.
type NetworkCoverageService struct {
	Options []option.RequestOption
}

// NewNetworkCoverageService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewNetworkCoverageService(opts ...option.RequestOption) (r NetworkCoverageService) {
	r = NetworkCoverageService{}
	r.Options = opts
	return
}

// List all locations and the interfaces that region supports
func (r *NetworkCoverageService) List(ctx context.Context, query NetworkCoverageListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[NetworkCoverageListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "network_coverage"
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

// List all locations and the interfaces that region supports
func (r *NetworkCoverageService) ListAutoPaging(ctx context.Context, query NetworkCoverageListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[NetworkCoverageListResponse] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

type AvailableService string

const (
	AvailableServiceCloudVpn                 AvailableService = "cloud_vpn"
	AvailableServiceDNSServer                AvailableService = "dns_server"
	AvailableServiceNgPrivateWirelessGateway AvailableService = "ng_private_wireless_gateway"
	AvailableServicePrivateWirelessGateway   AvailableService = "private_wireless_gateway"
	AvailableServicePublicInternetGateway    AvailableService = "public_internet_gateway"
	AvailableServiceTailscaleSubnetRouter    AvailableService = "tailscale_subnet_router"
	AvailableServiceVirtualCrossConnect      AvailableService = "virtual_cross_connect"
	AvailableServiceWirelessPcef             AvailableService = "wireless_pcef"
)

type NetappsLocation17904fcfbc struct {
	// Location code.
	Code string `json:"code"`
	// Human readable name of location.
	Name string `json:"name"`
	// Point of presence of location.
	Pop string `json:"pop"`
	// Identifies the geographical region of location.
	Region string `json:"region"`
	// Site of location.
	Site string `json:"site"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Name        respjson.Field
		Pop         respjson.Field
		Region      respjson.Field
		Site        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NetappsLocation17904fcfbc) RawJSON() string { return r.JSON.raw }
func (r *NetappsLocation17904fcfbc) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NetworkCoverageListResponse struct {
	// List of interface types supported in this region.
	AvailableServices []AvailableService        `json:"available_services"`
	Location          NetappsLocation17904fcfbc `json:"location"`
	// Identifies the type of the resource.
	RecordType string `json:"record_type"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AvailableServices respjson.Field
		Location          respjson.Field
		RecordType        respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NetworkCoverageListResponse) RawJSON() string { return r.JSON.raw }
func (r *NetworkCoverageListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NetworkCoverageListParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally:
	// filter[location.region], filter[location.site], filter[location.pop],
	// filter[location.code]
	Filter NetworkCoverageListParamsFilter `query:"filter,omitzero" json:"-"`
	// Consolidated filters parameter (deepObject style). Originally:
	// filters[available_services][contains]
	Filters NetworkCoverageListParamsFilters `query:"filters,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NetworkCoverageListParams]'s query parameters as
// `url.Values`.
func (r NetworkCoverageListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally:
// filter[location.region], filter[location.site], filter[location.pop],
// filter[location.code]
type NetworkCoverageListParamsFilter struct {
	// The code of associated location to filter on.
	LocationCode param.Opt[string] `query:"location.code,omitzero" json:"-"`
	// The POP of associated location to filter on.
	LocationPop param.Opt[string] `query:"location.pop,omitzero" json:"-"`
	// The region of associated location to filter on.
	LocationRegion param.Opt[string] `query:"location.region,omitzero" json:"-"`
	// The site of associated location to filter on.
	LocationSite param.Opt[string] `query:"location.site,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NetworkCoverageListParamsFilter]'s query parameters as
// `url.Values`.
func (r NetworkCoverageListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filters parameter (deepObject style). Originally:
// filters[available_services][contains]
type NetworkCoverageListParamsFilters struct {
	// Filter by exact available service match
	AvailableServices NetworkCoverageListParamsFiltersAvailableServicesUnion `query:"available_services,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NetworkCoverageListParamsFilters]'s query parameters as
// `url.Values`.
func (r NetworkCoverageListParamsFilters) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type NetworkCoverageListParamsFiltersAvailableServicesUnion struct {
	// Check if union is this variant with !param.IsOmitted(union.OfAvailableService)
	OfAvailableService                                     param.Opt[AvailableService]                                `query:",omitzero,inline"`
	OfNetworkCoverageListsFiltersAvailableServicesContains *NetworkCoverageListParamsFiltersAvailableServicesContains `query:",omitzero,inline"`
	paramUnion
}

func (u *NetworkCoverageListParamsFiltersAvailableServicesUnion) asAny() any {
	if !param.IsOmitted(u.OfAvailableService) {
		return &u.OfAvailableService
	} else if !param.IsOmitted(u.OfNetworkCoverageListsFiltersAvailableServicesContains) {
		return u.OfNetworkCoverageListsFiltersAvailableServicesContains
	}
	return nil
}

func init() {
	apijson.RegisterUnion[NetworkCoverageListParamsFiltersAvailableServicesUnion]("", apijson.Variant[NetworkCoverageListParamsFiltersAvailableServicesContains](gjson.JSON))
}

// Available service filtering operations
type NetworkCoverageListParamsFiltersAvailableServicesContains struct {
	// Filter by available services containing the specified service
	//
	// Any of "cloud_vpn", "dns_server", "ng_private_wireless_gateway",
	// "private_wireless_gateway", "public_internet_gateway",
	// "tailscale_subnet_router", "virtual_cross_connect", "wireless_pcef".
	Contains AvailableService `query:"contains,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes
// [NetworkCoverageListParamsFiltersAvailableServicesContains]'s query parameters
// as `url.Values`.
func (r NetworkCoverageListParamsFiltersAvailableServicesContains) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
