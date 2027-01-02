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

// Custom CA certificates an instance trusts for outbound HTTPS calls.
//
// AgentGatewayCaCertificateService contains methods and other services that help
// with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentGatewayCaCertificateService] method instead.
type AgentGatewayCaCertificateService struct {
	Options []option.RequestOption
}

// NewAgentGatewayCaCertificateService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewAgentGatewayCaCertificateService(opts ...option.RequestOption) (r AgentGatewayCaCertificateService) {
	r = AgentGatewayCaCertificateService{}
	r.Options = opts
	return
}

// Adds a PEM-encoded CA certificate to the instance's trust store. One CA list
// applies to the whole instance (up to 10 certificates) and is trusted for every
// outbound HTTPS call the gateway makes. Adding a certificate restarts the gateway
// once and takes effect within about two minutes. Instances on a chart before
// `0.3.21` need an upgrade first.
func (r *AgentGatewayCaCertificateService) New(ctx context.Context, instanceID string, body AgentGatewayCaCertificateNewParams, opts ...option.RequestOption) (res *AgentGatewayCaCertificateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if instanceID == "" {
		err = errors.New("missing required instance_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_gateways/%s/ca_certificates", instanceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns one CA certificate trusted by the instance.
func (r *AgentGatewayCaCertificateService) Get(ctx context.Context, certificateID string, query AgentGatewayCaCertificateGetParams, opts ...option.RequestOption) (res *AgentGatewayCaCertificateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if query.InstanceID == "" {
		err = errors.New("missing required instance_id parameter")
		return nil, err
	}
	if certificateID == "" {
		err = errors.New("missing required certificate_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_gateways/%s/ca_certificates/%s", query.InstanceID, certificateID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists the custom CA certificates the instance trusts for outbound HTTPS calls,
// oldest first, one page at a time.
func (r *AgentGatewayCaCertificateService) List(ctx context.Context, instanceID string, query AgentGatewayCaCertificateListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[AgentGatewayCaCertificate], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if instanceID == "" {
		err = errors.New("missing required instance_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_gateways/%s/ca_certificates", instanceID)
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

// Lists the custom CA certificates the instance trusts for outbound HTTPS calls,
// oldest first, one page at a time.
func (r *AgentGatewayCaCertificateService) ListAutoPaging(ctx context.Context, instanceID string, query AgentGatewayCaCertificateListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[AgentGatewayCaCertificate] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, instanceID, query, opts...))
}

// Removes a CA certificate from the instance and returns it as it was. The gateway
// restarts once and stops trusting it within about two minutes.
func (r *AgentGatewayCaCertificateService) Delete(ctx context.Context, certificateID string, body AgentGatewayCaCertificateDeleteParams, opts ...option.RequestOption) (res *AgentGatewayCaCertificateResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.InstanceID == "" {
		err = errors.New("missing required instance_id parameter")
		return nil, err
	}
	if certificateID == "" {
		err = errors.New("missing required certificate_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("agent_gateways/%s/ca_certificates/%s", body.InstanceID, certificateID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// A custom CA certificate trusted by an Agent Gateway instance for outbound HTTPS
// calls.
type AgentGatewayCaCertificate struct {
	// The CA certificate's unique identifier.
	ID string `json:"id" api:"required" format:"uuid"`
	// The normalized PEM-encoded X.509 CA certificate.
	Certificate string `json:"certificate" api:"required"`
	// When the certificate was added to the instance.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The certificate's `notAfter` expiration timestamp.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// Lowercase hexadecimal SHA-256 fingerprint of the certificate.
	FingerprintSha256 string `json:"fingerprint_sha256" api:"required"`
	// The label given when the certificate was added.
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		Certificate       respjson.Field
		CreatedAt         respjson.Field
		ExpiresAt         respjson.Field
		FingerprintSha256 respjson.Field
		Name              respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentGatewayCaCertificate) RawJSON() string { return r.JSON.raw }
func (r *AgentGatewayCaCertificate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentGatewayCaCertificateResponse struct {
	// A custom CA certificate trusted by an Agent Gateway instance for outbound HTTPS
	// calls.
	Data AgentGatewayCaCertificate `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentGatewayCaCertificateResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentGatewayCaCertificateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentGatewayCaCertificateNewParams struct {
	// A single PEM-encoded X.509 CA certificate (`-----BEGIN CERTIFICATE-----` ...
	// `-----END CERTIFICATE-----`).
	Certificate string `json:"certificate" api:"required"`
	// A human-readable label for the CA certificate.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r AgentGatewayCaCertificateNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentGatewayCaCertificateNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentGatewayCaCertificateNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentGatewayCaCertificateGetParams struct {
	InstanceID string `path:"instance_id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type AgentGatewayCaCertificateListParams struct {
	// The page to return, counting from 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentGatewayCaCertificateListParams]'s query parameters as
// `url.Values`.
func (r AgentGatewayCaCertificateListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AgentGatewayCaCertificateDeleteParams struct {
	InstanceID string `path:"instance_id" api:"required" format:"uuid" json:"-"`
	paramObj
}
