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

// AIMcpServerService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAIMcpServerService] method instead.
type AIMcpServerService struct {
	Options []option.RequestOption
}

// NewAIMcpServerService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAIMcpServerService(opts ...option.RequestOption) (r AIMcpServerService) {
	r = AIMcpServerService{}
	r.Options = opts
	return
}

// Creates a new MCP server configuration on your account and returns the created
// server.
func (r *AIMcpServerService) New(ctx context.Context, params AIMcpServerNewParams, opts ...option.RequestOption) (res *McpServer, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "ai/mcp_servers"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Retrieve details for a specific MCP server.
func (r *AIMcpServerService) Get(ctx context.Context, mcpServerID string, opts ...option.RequestOption) (res *McpServer, err error) {
	opts = slices.Concat(r.Options, opts)
	if mcpServerID == "" {
		err = errors.New("missing required mcp_server_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/mcp_servers/%s", url.PathEscape(mcpServerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Updates the specified MCP server's configuration and returns the updated server.
func (r *AIMcpServerService) Update(ctx context.Context, mcpServerID string, body AIMcpServerUpdateParams, opts ...option.RequestOption) (res *McpServer, err error) {
	opts = slices.Concat(r.Options, opts)
	if mcpServerID == "" {
		err = errors.New("missing required mcp_server_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/mcp_servers/%s", url.PathEscape(mcpServerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of the MCP servers configured on your account, with
// optional filtering by type or URL.
func (r *AIMcpServerService) List(ctx context.Context, query AIMcpServerListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPaginationTopLevelArray[McpServer], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ai/mcp_servers"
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

// Returns a paginated list of the MCP servers configured on your account, with
// optional filtering by type or URL.
func (r *AIMcpServerService) ListAutoPaging(ctx context.Context, query AIMcpServerListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationTopLevelArrayAutoPager[McpServer] {
	return pagination.NewDefaultFlatPaginationTopLevelArrayAutoPager(r.List(ctx, query, opts...))
}

// Permanently deletes the specified MCP server configuration from your account.
func (r *AIMcpServerService) Delete(ctx context.Context, mcpServerID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if mcpServerID == "" {
		err = errors.New("missing required mcp_server_id parameter")
		return err
	}
	path := fmt.Sprintf("ai/mcp_servers/%s", url.PathEscape(mcpServerID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type McpServer struct {
	ID           string    `json:"id" api:"required"`
	CreatedAt    time.Time `json:"created_at" api:"required" format:"date-time"`
	Name         string    `json:"name" api:"required"`
	Type         string    `json:"type" api:"required"`
	URL          string    `json:"url" api:"required"`
	AllowedTools []string  `json:"allowed_tools" api:"nullable"`
	APIKeyRef    string    `json:"api_key_ref" api:"nullable"`
	// Store fields of this server's tool results as dynamic variables, like a webhook
	// tool's `store_fields_as_variables`. Each entry names the MCP tool, the dynamic
	// variable, and a dot-separated path into the tool's JSON result (read from its
	// text content). A missing path or a non-JSON result leaves the variable unset;
	// the tool result the assistant receives is unchanged. Variable names starting
	// with `telnyx_` are reserved. Applies to voice conversations.
	StoreFieldsAsVariables []McpStoreFieldMapping `json:"store_fields_as_variables" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		CreatedAt              respjson.Field
		Name                   respjson.Field
		Type                   respjson.Field
		URL                    respjson.Field
		AllowedTools           respjson.Field
		APIKeyRef              respjson.Field
		StoreFieldsAsVariables respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r McpServer) RawJSON() string { return r.JSON.raw }
func (r *McpServer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type McpStoreFieldMapping struct {
	// Dynamic variable to store the value in. Letters, digits, `.`, `_` and `-` only;
	// must not start with `telnyx_`.
	Name string `json:"name" api:"required"`
	// Name of the MCP tool whose result the field is read from.
	ToolName string `json:"tool_name" api:"required"`
	// Dot-separated path into the tool's JSON result. A numeric segment indexes an
	// array, e.g. `orders.0.id`.
	ValuePath string `json:"value_path" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ToolName    respjson.Field
		ValuePath   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r McpStoreFieldMapping) RawJSON() string { return r.JSON.raw }
func (r *McpStoreFieldMapping) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this McpStoreFieldMapping to a McpStoreFieldMappingParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// McpStoreFieldMappingParam.Overrides()
func (r McpStoreFieldMapping) ToParam() McpStoreFieldMappingParam {
	return param.Override[McpStoreFieldMappingParam](json.RawMessage(r.RawJSON()))
}

// The properties Name, ToolName, ValuePath are required.
type McpStoreFieldMappingParam struct {
	// Dynamic variable to store the value in. Letters, digits, `.`, `_` and `-` only;
	// must not start with `telnyx_`.
	Name string `json:"name" api:"required"`
	// Name of the MCP tool whose result the field is read from.
	ToolName string `json:"tool_name" api:"required"`
	// Dot-separated path into the tool's JSON result. A numeric segment indexes an
	// array, e.g. `orders.0.id`.
	ValuePath string `json:"value_path" api:"required"`
	paramObj
}

func (r McpStoreFieldMappingParam) MarshalJSON() (data []byte, err error) {
	type shadow McpStoreFieldMappingParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *McpStoreFieldMappingParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIMcpServerNewParams struct {
	Name           string            `json:"name" api:"required"`
	Type           string            `json:"type" api:"required"`
	URL            string            `json:"url" api:"required"`
	APIKeyRef      param.Opt[string] `json:"api_key_ref,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	AllowedTools   []string          `json:"allowed_tools,omitzero"`
	// Store fields of this server's tool results as dynamic variables, like a webhook
	// tool's `store_fields_as_variables`. Each entry names the MCP tool, the dynamic
	// variable, and a dot-separated path into the tool's JSON result (read from its
	// text content). A missing path or a non-JSON result leaves the variable unset;
	// the tool result the assistant receives is unchanged. Variable names starting
	// with `telnyx_` are reserved. Applies to voice conversations.
	StoreFieldsAsVariables []McpStoreFieldMappingParam `json:"store_fields_as_variables,omitzero"`
	paramObj
}

func (r AIMcpServerNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AIMcpServerNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIMcpServerNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIMcpServerUpdateParams struct {
	APIKeyRef    param.Opt[string]    `json:"api_key_ref,omitzero"`
	ID           param.Opt[string]    `json:"id,omitzero"`
	CreatedAt    param.Opt[time.Time] `json:"created_at,omitzero" format:"date-time"`
	Name         param.Opt[string]    `json:"name,omitzero"`
	Type         param.Opt[string]    `json:"type,omitzero"`
	URL          param.Opt[string]    `json:"url,omitzero"`
	AllowedTools []string             `json:"allowed_tools,omitzero"`
	// Store fields of this server's tool results as dynamic variables, like a webhook
	// tool's `store_fields_as_variables`. Each entry names the MCP tool, the dynamic
	// variable, and a dot-separated path into the tool's JSON result (read from its
	// text content). A missing path or a non-JSON result leaves the variable unset;
	// the tool result the assistant receives is unchanged. Variable names starting
	// with `telnyx_` are reserved. Applies to voice conversations.
	StoreFieldsAsVariables []McpStoreFieldMappingParam `json:"store_fields_as_variables,omitzero"`
	paramObj
}

func (r AIMcpServerUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AIMcpServerUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AIMcpServerUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIMcpServerListParams struct {
	// Page number to retrieve (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items to return per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Filter results by type.
	Type param.Opt[string] `query:"type,omitzero" json:"-"`
	// Filter results by url.
	URL param.Opt[string] `query:"url,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIMcpServerListParams]'s query parameters as `url.Values`.
func (r AIMcpServerListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
