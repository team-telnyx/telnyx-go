// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Whether the organization has enabled IAM.
//
// IamSettingService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamSettingService] method instead.
type IamSettingService struct {
	Options []option.RequestOption
}

// NewIamSettingService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamSettingService(opts ...option.RequestOption) (r IamSettingService) {
	r = IamSettingService{}
	r.Options = opts
	return
}

// Returns whether the organization has enabled IAM. An organization starts with
// IAM disabled, and `updated_at` is `null` until its settings are first changed.
//
// Only the organization owner can call this endpoint. Its action is
// `iam_settings.read`. Other users and service account tokens get `403`.
func (r *IamSettingService) List(ctx context.Context, opts ...option.RequestOption) (res *IamSettingsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Enables or disables IAM for the organization.
//
// Once IAM is enabled, the roles granted to each user and service account decide
// what it may do, and a user or a service account without a grant is refused every
// action. A user signed in with a session or an OAuth token always keeps seven
// actions that no role can remove: `account_levels.read`,
// `in_app_notification.read`, `organization.read`, `self.read`, `self.update`,
// `whoami.read`, and `workspace.read`. The organization owner holds no roles and
// is never refused for a missing grant. Once IAM is on, a scope on one of the
// owner's own API keys still narrows that key.
//
// While IAM is disabled, grants and API key scopes change nothing, and users and
// service accounts keep their existing permissions. Roles, grants, and scopes stay
// as they are, so IAM can be enabled again without rewriting them. A change
// applies to new requests within five seconds.
//
// Only the organization owner can call this endpoint. Its action is
// `iam_settings.update`. Other users and service account tokens get `403`.
func (r *IamSettingService) PatchAll(ctx context.Context, body IamSettingPatchAllParams, opts ...option.RequestOption) (res *IamSettingsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "iam/settings"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

type IamSettings struct {
	// Whether IAM is enabled, so that granted roles decide what the organization's
	// users and service accounts may do.
	Enabled bool `json:"enabled" api:"required"`
	// The organization the settings belong to.
	OrganizationID string `json:"organization_id" api:"required"`
	// Identifies the type of the resource.
	//
	// Any of "iam_settings".
	RecordType IamSettingsRecordType `json:"record_type" api:"required"`
	// When the settings were last changed. `null` until they are first changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Enabled        respjson.Field
		OrganizationID respjson.Field
		RecordType     respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSettings) RawJSON() string { return r.JSON.raw }
func (r *IamSettings) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the type of the resource.
type IamSettingsRecordType string

const (
	IamSettingsRecordTypeIamSettings IamSettingsRecordType = "iam_settings"
)

type IamSettingsResponse struct {
	Data IamSettings `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IamSettingsResponse) RawJSON() string { return r.JSON.raw }
func (r *IamSettingsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type IamSettingPatchAllParams struct {
	// `true` enables IAM for the organization, and `false` disables it.
	Enabled param.Opt[bool] `json:"enabled,omitzero"`
	paramObj
}

func (r IamSettingPatchAllParams) MarshalJSON() (data []byte, err error) {
	type shadow IamSettingPatchAllParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *IamSettingPatchAllParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
