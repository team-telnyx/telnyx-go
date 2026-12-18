// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Where the organization's data lives, usage counts and maintenance.
//
// AgentRepoMaintenanceService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentRepoMaintenanceService] method instead.
type AgentRepoMaintenanceService struct {
	Options []option.RequestOption
}

// NewAgentRepoMaintenanceService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAgentRepoMaintenanceService(opts ...option.RequestOption) (r AgentRepoMaintenanceService) {
	r = AgentRepoMaintenanceService{}
	r.Options = opts
	return
}

// Removes pack files that no repository manifest of the organization names and
// that are older than a 24-hour grace period. Deleted repositories leave their
// pack files in the organization's bucket until a sweep removes them. Reads no
// request body.
func (r *AgentRepoMaintenanceService) Sweep(ctx context.Context, opts ...option.RequestOption) (res *AgentRepoMaintenanceSweepResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "agent_repos/maintenance/sweep"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type AgentRepoMaintenanceSweepResponse struct {
	Data AgentRepoMaintenanceSweepResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	Envelope
}

// Returns the unmodified JSON received from the API
func (r AgentRepoMaintenanceSweepResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoMaintenanceSweepResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentRepoMaintenanceSweepResponseData struct {
	// How many object files no manifest names.
	Candidates int64 `json:"candidates"`
	// How many candidate object files were old enough to be removed.
	Deleted int64 `json:"deleted"`
	// How many object files some manifest of the organization names.
	Referenced int64 `json:"referenced"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Candidates  respjson.Field
		Deleted     respjson.Field
		Referenced  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentRepoMaintenanceSweepResponseData) RawJSON() string { return r.JSON.raw }
func (r *AgentRepoMaintenanceSweepResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
