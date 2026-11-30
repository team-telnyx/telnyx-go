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

// DNS servers resolve private names and forward queries through a Network.
//
// DNSServerService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDNSServerService] method instead.
type DNSServerService struct {
	Options []option.RequestOption
}

// NewDNSServerService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewDNSServerService(opts ...option.RequestOption) (r DNSServerService) {
	r = DNSServerService{}
	r.Options = opts
	return
}

// Creates a DNS server on a Network and queues deployment. Every server serves
// `private.telnyxcompute.com` plus its additional zones. Names outside served and
// forwarded zones go to the configured forwarders, or to public resolvers when
// forwarders are empty. Poll the server until its status is `provisioned` before
// use.
func (r *DNSServerService) New(ctx context.Context, body DNSServerNewParams, opts ...option.RequestOption) (res *DNSServerNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "dns_servers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the DNS server configuration, address, and deployment status. A server
// outside the account returns HTTP 404.
func (r *DNSServerService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *DNSServerGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("dns_servers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates the name, zones, forwarders, or forward zones and queues deployment.
// Each supplied list replaces the stored list. Send an empty object `{}` to retry
// a failed deployment with the stored configuration. Updates require status
// `provisioned` or `failed`. The Network and region cannot change.
func (r *DNSServerService) Update(ctx context.Context, id string, body DNSServerUpdateParams, opts ...option.RequestOption) (res *DNSServerUpdateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("dns_servers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of DNS servers on the account. Filter by Network to
// find its resolvers.
func (r *DNSServerService) List(ctx context.Context, query DNSServerListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[DNSServer], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "dns_servers"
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

// Returns a paginated list of DNS servers on the account. Filter by Network to
// find its resolvers.
func (r *DNSServerService) ListAutoPaging(ctx context.Context, query DNSServerListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[DNSServer] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Queues removal and returns the server with status `deleting`. The record
// disappears after removal completes. Deletion returns HTTP 409 if the server
// address is a Tailscale router's only advertised route. Add another route or
// delete that router first.
func (r *DNSServerService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *DNSServerDeleteResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("dns_servers/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

type DNSForwardZone struct {
	// One to three IPv4 resolvers reachable through the Network. Public addresses are
	// not allowed.
	Forwarders []string `json:"forwarders" api:"required" format:"ipv4"`
	// The domain to forward, normalized to lowercase without a trailing dot.
	Zone string `json:"zone" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Forwarders  respjson.Field
		Zone        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSForwardZone) RawJSON() string { return r.JSON.raw }
func (r *DNSForwardZone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this DNSForwardZone to a DNSForwardZoneParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// DNSForwardZoneParam.Overrides()
func (r DNSForwardZone) ToParam() DNSForwardZoneParam {
	return param.Override[DNSForwardZoneParam](json.RawMessage(r.RawJSON()))
}

// The properties Forwarders, Zone are required.
type DNSForwardZoneParam struct {
	// One to three IPv4 resolvers reachable through the Network. Public addresses are
	// not allowed.
	Forwarders []string `json:"forwarders,omitzero" api:"required" format:"ipv4"`
	// The domain to forward, normalized to lowercase without a trailing dot.
	Zone string `json:"zone" api:"required"`
	paramObj
}

func (r DNSForwardZoneParam) MarshalJSON() (data []byte, err error) {
	type shadow DNSForwardZoneParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSForwardZoneParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSServer struct {
	// The ID of the DNS server.
	ID string `json:"id" format:"uuid"`
	// The IPv4 address that hosts on the Network query. Assigned at creation and
	// unchanged for the lifetime of the server.
	Address string `json:"address" format:"ipv4"`
	// The ISO 8601 timestamp when the DNS server was created.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Zones whose queries go to resolvers on the Network. These zones cannot overlap
	// each other, served zones, or `private.telnyxcompute.com`. Zones and forward
	// zones together can contain at most 19 names. Forward-zone resolvers must accept
	// DNS over TCP port 53.
	ForwardZones []DNSForwardZone `json:"forward_zones"`
	// Up to three IPv4 resolvers reachable through the Network for names outside the
	// served and forwarded zones. An omitted or empty list uses public upstream
	// resolvers instead. Loopback, unspecified, multicast, link-local, and DNS server
	// addresses in `172.27.240.0/21` are not allowed.
	Forwarders []string `json:"forwarders" format:"ipv4"`
	// A name for the DNS server. The name cannot contain only whitespace.
	Name string `json:"name"`
	// The ID of the Network that owns the DNS server.
	NetworkID string `json:"network_id" format:"uuid"`
	// The resource type.
	//
	// Any of "dns_server".
	RecordType DNSServerRecordType `json:"record_type"`
	// The region in which to create the DNS server. The region must support DNS
	// servers and be available to the account.
	RegionCode string `json:"region_code"`
	// `provisioning`: deployment is queued or running. `provisioned`: the server
	// serves the current configuration. `failed`: deployment failed. `deleting`:
	// removal is queued or running. If deployment fails, send
	// `PATCH /dns_servers/{id}` with `{}` to retry.
	//
	// Any of "provisioning", "provisioned", "failed", "deleting".
	Status DNSServerStatus `json:"status"`
	// The ISO 8601 timestamp when the DNS server was last updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// Additional zones besides `private.telnyxcompute.com`, which every server serves.
	// Names are lowercased without a trailing dot. Zones cannot repeat, nest, or
	// overlap the built-in zone or a forward zone. Zones and forward zones together
	// can contain at most 19 names.
	Zones []string `json:"zones"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		Address      respjson.Field
		CreatedAt    respjson.Field
		ForwardZones respjson.Field
		Forwarders   respjson.Field
		Name         respjson.Field
		NetworkID    respjson.Field
		RecordType   respjson.Field
		RegionCode   respjson.Field
		Status       respjson.Field
		UpdatedAt    respjson.Field
		Zones        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSServer) RawJSON() string { return r.JSON.raw }
func (r *DNSServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The resource type.
type DNSServerRecordType string

const (
	DNSServerRecordTypeDNSServer DNSServerRecordType = "dns_server"
)

// `provisioning`: deployment is queued or running. `provisioned`: the server
// serves the current configuration. `failed`: deployment failed. `deleting`:
// removal is queued or running. If deployment fails, send
// `PATCH /dns_servers/{id}` with `{}` to retry.
type DNSServerStatus string

const (
	DNSServerStatusProvisioning DNSServerStatus = "provisioning"
	DNSServerStatusProvisioned  DNSServerStatus = "provisioned"
	DNSServerStatusFailed       DNSServerStatus = "failed"
	DNSServerStatusDeleting     DNSServerStatus = "deleting"
)

type DNSServerNewResponse struct {
	Data DNSServer `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSServerNewResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSServerNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSServerGetResponse struct {
	Data DNSServer `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSServerGetResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSServerGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSServerUpdateResponse struct {
	Data DNSServer `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSServerUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSServerUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSServerDeleteResponse struct {
	Data DNSServer `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DNSServerDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *DNSServerDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSServerNewParams struct {
	// A name for the DNS server. The name cannot contain only whitespace.
	Name string `json:"name" api:"required"`
	// The ID of the Network that owns the DNS server.
	NetworkID string `json:"network_id" api:"required" format:"uuid"`
	// The region in which to create the DNS server. The region must support DNS
	// servers and be available to the account.
	RegionCode string `json:"region_code" api:"required"`
	// Zones whose queries go to resolvers on the Network. These zones cannot overlap
	// each other, served zones, or `private.telnyxcompute.com`. Zones and forward
	// zones together can contain at most 19 names. Forward-zone resolvers must accept
	// DNS over TCP port 53.
	ForwardZones []DNSForwardZoneParam `json:"forward_zones,omitzero"`
	// Up to three IPv4 resolvers reachable through the Network for names outside the
	// served and forwarded zones. An omitted or empty list uses public upstream
	// resolvers instead. Loopback, unspecified, multicast, link-local, and DNS server
	// addresses in `172.27.240.0/21` are not allowed.
	Forwarders []string `json:"forwarders,omitzero" format:"ipv4"`
	// Additional zones besides `private.telnyxcompute.com`, which every server serves.
	// Names are lowercased without a trailing dot. Zones cannot repeat, nest, or
	// overlap the built-in zone or a forward zone. Zones and forward zones together
	// can contain at most 19 names.
	Zones []string `json:"zones,omitzero"`
	paramObj
}

func (r DNSServerNewParams) MarshalJSON() (data []byte, err error) {
	type shadow DNSServerNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSServerNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSServerUpdateParams struct {
	// A name for the DNS server. The name cannot contain only whitespace.
	Name param.Opt[string] `json:"name,omitzero"`
	// Zones whose queries go to resolvers on the Network. These zones cannot overlap
	// each other, served zones, or `private.telnyxcompute.com`. Zones and forward
	// zones together can contain at most 19 names. Forward-zone resolvers must accept
	// DNS over TCP port 53.
	ForwardZones []DNSForwardZoneParam `json:"forward_zones,omitzero"`
	// Up to three IPv4 resolvers reachable through the Network for names outside the
	// served and forwarded zones. An omitted or empty list uses public upstream
	// resolvers instead. Loopback, unspecified, multicast, link-local, and DNS server
	// addresses in `172.27.240.0/21` are not allowed.
	Forwarders []string `json:"forwarders,omitzero" format:"ipv4"`
	// Additional zones besides `private.telnyxcompute.com`, which every server serves.
	// Names are lowercased without a trailing dot. Zones cannot repeat, nest, or
	// overlap the built-in zone or a forward zone. Zones and forward zones together
	// can contain at most 19 names.
	Zones []string `json:"zones,omitzero"`
	paramObj
}

func (r DNSServerUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow DNSServerUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DNSServerUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DNSServerListParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter (deepObject style). Originally: filter[network_id]
	Filter DNSServerListParamsFilter `query:"filter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DNSServerListParams]'s query parameters as `url.Values`.
func (r DNSServerListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter (deepObject style). Originally: filter[network_id]
type DNSServerListParamsFilter struct {
	// The id of the Network to filter on.
	NetworkID param.Opt[string] `query:"network_id,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DNSServerListParamsFilter]'s query parameters as
// `url.Values`.
func (r DNSServerListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
