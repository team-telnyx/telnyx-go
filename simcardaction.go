// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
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

// SimCardActionService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSimCardActionService] method instead.
type SimCardActionService struct {
	Options []option.RequestOption
}

// NewSimCardActionService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSimCardActionService(opts ...option.RequestOption) (r SimCardActionService) {
	r = SimCardActionService{}
	r.Options = opts
	return
}

// This API fetches detailed information about a SIM card action to follow-up on an
// existing asynchronous operation.
func (r *SimCardActionService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *SimCardActionGetResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_card_actions/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// This API lists a paginated collection of SIM card actions. It enables exploring
// a collection of existing asynchronous operations using specific filters.
func (r *SimCardActionService) List(ctx context.Context, query SimCardActionListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[WirelessSimCardAction], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "sim_card_actions"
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

// This API lists a paginated collection of SIM card actions. It enables exploring
// a collection of existing asynchronous operations using specific filters.
func (r *SimCardActionService) ListAutoPaging(ctx context.Context, query SimCardActionListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[WirelessSimCardAction] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// This API triggers an asynchronous operation to disable voice on SIM cards
// belonging to a specified SIM Card Group.<br/> For each SIM Card a SIM Card
// Action will be generated. The status of the SIM Card Actions can be followed
// through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
//
// The overall status of the Bulk SIM Card Action can be followed through the
// [List Bulk SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-bulk-sim-card-actions)
// API.
func (r *SimCardActionService) BulkDisableVoice(ctx context.Context, body SimCardActionBulkDisableVoiceParams, opts ...option.RequestOption) (res *SimCardActionBulkDisableVoiceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "sim_cards/actions/bulk_disable_voice"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This API triggers an asynchronous operation to enable voice on SIM cards
// belonging to a specified SIM Card Group.<br/> For each SIM Card a SIM Card
// Action will be generated. The status of the SIM Card Actions can be followed
// through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
//
// The overall status of the Bulk SIM Card Action can be followed through the
// [List Bulk SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-bulk-sim-card-actions)
// API.
func (r *SimCardActionService) BulkEnableVoice(ctx context.Context, body SimCardActionBulkEnableVoiceParams, opts ...option.RequestOption) (res *SimCardActionBulkEnableVoiceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "sim_cards/actions/bulk_enable_voice"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This API triggers an asynchronous operation to set a public IP for each of the
// specified SIM cards.<br/> For each SIM Card a SIM Card Action will be generated.
// The status of the SIM Card Action can be followed through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
func (r *SimCardActionService) BulkSetPublicIPs(ctx context.Context, body SimCardActionBulkSetPublicIPsParams, opts ...option.RequestOption) (res *SimCardActionBulkSetPublicIPsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "sim_cards/actions/bulk_set_public_ips"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This API disables a SIM card, disconnecting it from the network and making it
// impossible to consume data.<br/> The API will trigger an asynchronous operation
// called a SIM Card Action. Transitioning to the disabled state may take a period
// of time. The status of the SIM Card Action can be followed through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
func (r *SimCardActionService) Disable(ctx context.Context, id string, opts ...option.RequestOption) (res *SimCardActionDisableResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_cards/%s/actions/disable", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This API disables voice calling on a SIM card. The SIM card will no longer be
// able to make or receive calls.<br/> The API will trigger an asynchronous
// operation called a SIM Card Action. The status of the SIM Card Action can be
// followed through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
func (r *SimCardActionService) DisableVoice(ctx context.Context, id string, opts ...option.RequestOption) (res *SimCardActionDisableVoiceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_cards/%s/actions/disable_voice", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This API enables a SIM card, connecting it to the network and making it possible
// to consume data.<br/> To enable a SIM card, it must be associated with a SIM
// card group.<br/> The API will trigger an asynchronous operation called a SIM
// Card Action. Transitioning to the enabled state may take a period of time. The
// status of the SIM Card Action can be followed through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
func (r *SimCardActionService) Enable(ctx context.Context, id string, opts ...option.RequestOption) (res *SimCardActionEnableResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_cards/%s/actions/enable", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This API enables voice calling on a SIM card. When a <code>connection_id</code>
// is provided, the SIM is associated with the specified Mobile Voice Connection.
// The connection must be owned by the same user and of type
// <code>mobile_voice</code>.<br/> The API will trigger an asynchronous operation
// called a SIM Card Action. The status of the SIM Card Action can be followed
// through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
func (r *SimCardActionService) EnableVoice(ctx context.Context, id string, body SimCardActionEnableVoiceParams, opts ...option.RequestOption) (res *SimCardActionEnableVoiceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_cards/%s/actions/enable_voice", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This API removes an existing public IP from a SIM card. <br/><br/> The API will
// trigger an asynchronous operation called a SIM Card Action. The status of the
// SIM Card Action can be followed through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
func (r *SimCardActionService) RemovePublicIP(ctx context.Context, id string, opts ...option.RequestOption) (res *SimCardActionRemovePublicIPResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_cards/%s/actions/remove_public_ip", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// This API makes a SIM card reachable on the public internet by mapping a random
// public IP to the SIM card. <br/><br/> The API will trigger an asynchronous
// operation called a SIM Card Action. The status of the SIM Card Action can be
// followed through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API. <br/><br/> Setting a Public IP to a SIM Card incurs a charge and will only
// succeed if the account has sufficient funds.
func (r *SimCardActionService) SetPublicIP(ctx context.Context, id string, body SimCardActionSetPublicIPParams, opts ...option.RequestOption) (res *SimCardActionSetPublicIPResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_cards/%s/actions/set_public_ip", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// The SIM card will be able to connect to the network once the process to set it
// to standby has been completed, thus making it possible to consume data.<br/> To
// set a SIM card to standby, it must be associated with SIM card group.<br/> The
// API will trigger an asynchronous operation called a SIM Card Action.
// Transitioning to the standby state may take a period of time. The status of the
// SIM Card Action can be followed through the
// [List SIM Card Action](https://developers.telnyx.com/api-reference/sim-card-actions/list-sim-card-actions)
// API.
func (r *SimCardActionService) SetStandby(ctx context.Context, id string, opts ...option.RequestOption) (res *SimCardActionSetStandbyResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("sim_cards/%s/actions/set_standby", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// It validates whether SIM card registration codes are valid or not.
func (r *SimCardActionService) ValidateRegistrationCodes(ctx context.Context, body SimCardActionValidateRegistrationCodesParams, opts ...option.RequestOption) (res *SimCardActionValidateRegistrationCodesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "sim_cards/actions/validate_registration_codes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// This object represents a bulk SIM card action. It groups SIM card actions
// created through a bulk endpoint under a single resource for further lookup.
type BulkSimCardAction struct {
	// Identifies the resource.
	ID string `json:"id" format:"uuid"`
	// The action type. It can be one of the following: <br/>
	//
	// <ul>
	// <li><code>bulk_disable_voice</code> - disable voice for every SIM Card in a SIM Card Group.</li>
	// <li><code>bulk_enable_voice</code> - enable voice for every SIM Card in a SIM Card Group.</li>
	// <li><code>bulk_set_public_ips</code> - set a public IP for each specified SIM Card.</li>
	// </ul>
	//
	// Any of "bulk_disable_voice", "bulk_enable_voice", "bulk_set_public_ips".
	ActionType BulkSimCardActionActionType `json:"action_type"`
	// ISO 8601 formatted date-time indicating when the resource was created.
	CreatedAt  string `json:"created_at"`
	RecordType string `json:"record_type"`
	// A JSON object representation of the bulk action payload.
	Settings map[string]any `json:"settings"`
	// ISO 8601 formatted date-time indicating when the resource was updated.
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ActionType  respjson.Field
		CreatedAt   respjson.Field
		RecordType  respjson.Field
		Settings    respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BulkSimCardAction) RawJSON() string { return r.JSON.raw }
func (r *BulkSimCardAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The action type. It can be one of the following: <br/>
//
// <ul>
// <li><code>bulk_disable_voice</code> - disable voice for every SIM Card in a SIM Card Group.</li>
// <li><code>bulk_enable_voice</code> - enable voice for every SIM Card in a SIM Card Group.</li>
// <li><code>bulk_set_public_ips</code> - set a public IP for each specified SIM Card.</li>
// </ul>
type BulkSimCardActionActionType string

const (
	BulkSimCardActionActionTypeBulkDisableVoice BulkSimCardActionActionType = "bulk_disable_voice"
	BulkSimCardActionActionTypeBulkEnableVoice  BulkSimCardActionActionType = "bulk_enable_voice"
	BulkSimCardActionActionTypeBulkSetPublicIPs BulkSimCardActionActionType = "bulk_set_public_ips"
)

// This object represents a SIM card action. It allows tracking the current status
// of an operation that impacts the SIM card.
type WirelessSimCardAction struct {
	// Identifies the resource.
	ID string `json:"id" format:"uuid"`
	// The operation type. It can be one of the following: <br/>
	//
	// <ul>
	//
	//	<li><code>enable</code> - move the SIM card to the <code>enabled</code> status</li>
	//	<li><code>enable_standby_sim_card</code> - move a SIM card previously on the <code>standby</code> status to the <code>enabled</code> status after it consumes data.</li>
	//	<li><code>disable</code> - move the SIM card to the <code>disabled</code> status</li>
	//	<li><code>set_standby</code> - move the SIM card to the <code>standby</code> status</li>
	//	<li><code>enable_voice</code> - enable voice calling on the SIM card</li>
	//	<li><code>disable_voice</code> - disable voice calling on the SIM card</li>
	//	</ul>
	//
	// Any of "enable", "enable_standby_sim_card", "disable", "set_standby",
	// "enable_voice", "disable_voice".
	ActionType WirelessSimCardActionActionType `json:"action_type"`
	// ISO 8601 formatted date-time indicating when the resource was created.
	CreatedAt  string `json:"created_at"`
	RecordType string `json:"record_type"`
	// A JSON object representation of the action params.
	Settings map[string]any `json:"settings" api:"nullable"`
	// The related SIM card identifier.
	SimCardID string                      `json:"sim_card_id" format:"uuid"`
	Status    WirelessSimCardActionStatus `json:"status"`
	// ISO 8601 formatted date-time indicating when the resource was updated.
	UpdatedAt string `json:"updated_at"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ActionType  respjson.Field
		CreatedAt   respjson.Field
		RecordType  respjson.Field
		Settings    respjson.Field
		SimCardID   respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WirelessSimCardAction) RawJSON() string { return r.JSON.raw }
func (r *WirelessSimCardAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The operation type. It can be one of the following: <br/>
//
// <ul>
//
//	<li><code>enable</code> - move the SIM card to the <code>enabled</code> status</li>
//	<li><code>enable_standby_sim_card</code> - move a SIM card previously on the <code>standby</code> status to the <code>enabled</code> status after it consumes data.</li>
//	<li><code>disable</code> - move the SIM card to the <code>disabled</code> status</li>
//	<li><code>set_standby</code> - move the SIM card to the <code>standby</code> status</li>
//	<li><code>enable_voice</code> - enable voice calling on the SIM card</li>
//	<li><code>disable_voice</code> - disable voice calling on the SIM card</li>
//	</ul>
type WirelessSimCardActionActionType string

const (
	WirelessSimCardActionActionTypeEnable               WirelessSimCardActionActionType = "enable"
	WirelessSimCardActionActionTypeEnableStandbySimCard WirelessSimCardActionActionType = "enable_standby_sim_card"
	WirelessSimCardActionActionTypeDisable              WirelessSimCardActionActionType = "disable"
	WirelessSimCardActionActionTypeSetStandby           WirelessSimCardActionActionType = "set_standby"
	WirelessSimCardActionActionTypeEnableVoice          WirelessSimCardActionActionType = "enable_voice"
	WirelessSimCardActionActionTypeDisableVoice         WirelessSimCardActionActionType = "disable_voice"
)

type WirelessSimCardActionStatus struct {
	// It describes why the SIM card action is in the current status. This will be
	// <code>null</code> for self-explanatory statuses, such as
	// <code>in-progress</code> and <code>completed</code> but will include further
	// information on statuses like <code>interrupted</code> and <code>failed</code>.
	Reason string `json:"reason"`
	// The current status of the SIM card action.
	//
	// Any of "in-progress", "completed", "failed", "interrupted".
	Value string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reason      respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r WirelessSimCardActionStatus) RawJSON() string { return r.JSON.raw }
func (r *WirelessSimCardActionStatus) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionGetResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionGetResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionBulkDisableVoiceResponse struct {
	// This object represents a bulk SIM card action. It groups SIM card actions
	// created through a bulk endpoint under a single resource for further lookup.
	Data BulkSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionBulkDisableVoiceResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionBulkDisableVoiceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionBulkEnableVoiceResponse struct {
	// This object represents a bulk SIM card action. It groups SIM card actions
	// created through a bulk endpoint under a single resource for further lookup.
	Data BulkSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionBulkEnableVoiceResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionBulkEnableVoiceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionBulkSetPublicIPsResponse struct {
	// This object represents a bulk SIM card action. It groups SIM card actions
	// created through a bulk endpoint under a single resource for further lookup.
	Data BulkSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionBulkSetPublicIPsResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionBulkSetPublicIPsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionDisableResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionDisableResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionDisableResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionDisableVoiceResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionDisableVoiceResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionDisableVoiceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionEnableResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionEnableResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionEnableResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionEnableVoiceResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionEnableVoiceResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionEnableVoiceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionRemovePublicIPResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionRemovePublicIPResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionRemovePublicIPResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionSetPublicIPResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionSetPublicIPResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionSetPublicIPResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionSetStandbyResponse struct {
	// This object represents a SIM card action. It allows tracking the current status
	// of an operation that impacts the SIM card.
	Data WirelessSimCardAction `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionSetStandbyResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionSetStandbyResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionValidateRegistrationCodesResponse struct {
	Data []SimCardActionValidateRegistrationCodesResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionValidateRegistrationCodesResponse) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionValidateRegistrationCodesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionValidateRegistrationCodesResponseData struct {
	// The validation message
	InvalidDetail string `json:"invalid_detail" api:"nullable"`
	RecordType    string `json:"record_type"`
	// The 10-digit SIM card registration code
	RegistrationCode string `json:"registration_code"`
	// The attribute that denotes whether the code is valid or not
	Valid bool `json:"valid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		InvalidDetail    respjson.Field
		RecordType       respjson.Field
		RegistrationCode respjson.Field
		Valid            respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SimCardActionValidateRegistrationCodesResponseData) RawJSON() string { return r.JSON.raw }
func (r *SimCardActionValidateRegistrationCodesResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionListParams struct {
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	PageSize   param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Consolidated filter parameter for SIM card actions (deepObject style).
	// Originally: filter[sim_card_id], filter[status],
	// filter[bulk_sim_card_action_id], filter[action_type]
	Filter SimCardActionListParamsFilter `query:"filter,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SimCardActionListParams]'s query parameters as
// `url.Values`.
func (r SimCardActionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated filter parameter for SIM card actions (deepObject style).
// Originally: filter[sim_card_id], filter[status],
// filter[bulk_sim_card_action_id], filter[action_type]
type SimCardActionListParamsFilter struct {
	// Filter by a bulk SIM card action ID.
	BulkSimCardActionID param.Opt[string] `query:"bulk_sim_card_action_id,omitzero" format:"uuid" json:"-"`
	// A valid SIM card ID.
	SimCardID param.Opt[string] `query:"sim_card_id,omitzero" format:"uuid" json:"-"`
	// Filter by action type.
	//
	// Any of "enable", "enable_standby_sim_card", "disable", "set_standby",
	// "remove_public_ip", "set_public_ip", "enable_voice", "disable_voice".
	ActionType string `query:"action_type,omitzero" json:"-"`
	// Filter by a specific status of the resource's lifecycle.
	//
	// Any of "in-progress", "completed", "failed".
	Status string `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SimCardActionListParamsFilter]'s query parameters as
// `url.Values`.
func (r SimCardActionListParamsFilter) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SimCardActionBulkDisableVoiceParams struct {
	SimCardGroupID string `json:"sim_card_group_id" api:"required"`
	paramObj
}

func (r SimCardActionBulkDisableVoiceParams) MarshalJSON() (data []byte, err error) {
	type shadow SimCardActionBulkDisableVoiceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SimCardActionBulkDisableVoiceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionBulkEnableVoiceParams struct {
	SimCardGroupID string `json:"sim_card_group_id" api:"required"`
	// The identifier of the Mobile Voice Connection to associate with the SIM cards.
	// The connection must be owned by the same user and of type
	// <code>mobile_voice</code>. If omitted, a default Mobile Voice Connection is
	// created and assigned automatically.
	ConnectionID param.Opt[string] `json:"connection_id,omitzero"`
	paramObj
}

func (r SimCardActionBulkEnableVoiceParams) MarshalJSON() (data []byte, err error) {
	type shadow SimCardActionBulkEnableVoiceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SimCardActionBulkEnableVoiceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionBulkSetPublicIPsParams struct {
	SimCardIDs []string `json:"sim_card_ids,omitzero" api:"required" format:"uuid"`
	paramObj
}

func (r SimCardActionBulkSetPublicIPsParams) MarshalJSON() (data []byte, err error) {
	type shadow SimCardActionBulkSetPublicIPsParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SimCardActionBulkSetPublicIPsParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionEnableVoiceParams struct {
	// The identifier of the Mobile Voice Connection to associate with this SIM card.
	// The connection must be owned by the same user and of type
	// <code>mobile_voice</code>. If omitted, a default Mobile Voice Connection is
	// created and assigned automatically.
	ConnectionID param.Opt[string] `json:"connection_id,omitzero"`
	paramObj
}

func (r SimCardActionEnableVoiceParams) MarshalJSON() (data []byte, err error) {
	type shadow SimCardActionEnableVoiceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SimCardActionEnableVoiceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SimCardActionSetPublicIPParams struct {
	// The code of the region where the public IP should be assigned. A list of
	// available regions can be found at the regions endpoint
	RegionCode param.Opt[string] `query:"region_code,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SimCardActionSetPublicIPParams]'s query parameters as
// `url.Values`.
func (r SimCardActionSetPublicIPParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SimCardActionValidateRegistrationCodesParams struct {
	RegistrationCodes []string `json:"registration_codes,omitzero"`
	paramObj
}

func (r SimCardActionValidateRegistrationCodesParams) MarshalJSON() (data []byte, err error) {
	type shadow SimCardActionValidateRegistrationCodesParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SimCardActionValidateRegistrationCodesParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
