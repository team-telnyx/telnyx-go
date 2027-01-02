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
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Manage the customer-owned Google Meet and Teams accounts that signed-in bots
// join as.
//
// MeetingBotLoginGroupService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMeetingBotLoginGroupService] method instead.
type MeetingBotLoginGroupService struct {
	Options []option.RequestOption
	// Manage the customer-owned Google Meet and Teams accounts that signed-in bots
	// join as.
	Logins MeetingBotLoginGroupLoginService
}

// NewMeetingBotLoginGroupService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewMeetingBotLoginGroupService(opts ...option.RequestOption) (r MeetingBotLoginGroupService) {
	r = MeetingBotLoginGroupService{}
	r.Options = opts
	r.Logins = NewMeetingBotLoginGroupLoginService(opts...)
	return
}

// Create an empty group of bot accounts for one meeting platform. Add accounts
// with [Add a login](/api-reference/meeting-bot-login-groups/add-a-login), then
// reference the group in `sign_in.login_group_id` when creating a meeting session.
// An account can hold up to 50 login groups.
func (r *MeetingBotLoginGroupService) New(ctx context.Context, body MeetingBotLoginGroupNewParams, opts ...option.RequestOption) (res *MeetingBotLoginGroupResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "meeting_bot_login_groups"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve a login group with the sign-in status of each login. A group owned by
// another account returns `404`.
func (r *MeetingBotLoginGroupService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *MeetingBotLoginGroupResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("meeting_bot_login_groups/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List the authenticated account's login groups and their logins.
func (r *MeetingBotLoginGroupService) List(ctx context.Context, opts ...option.RequestOption) (res *MeetingBotLoginGroupListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "meeting_bot_login_groups"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Delete a login group and all of its logins. New sessions can no longer reference
// the group.
func (r *MeetingBotLoginGroupService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("meeting_bot_login_groups/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type MeetingBotLoginGroup struct {
	// Login group ID: `blg_` followed by 16 letters or digits.
	ID        string            `json:"id" api:"required"`
	CreatedAt time.Time         `json:"created_at" api:"required" format:"date-time"`
	Logins    []MeetingBotLogin `json:"logins" api:"required"`
	// Group name, unique per platform within the account.
	Name string `json:"name" api:"required"`
	// The meeting platform the group's accounts sign in to.
	//
	// Any of "google_meet", "teams".
	Platform MeetingBotLoginGroupPlatform `json:"platform" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Logins      respjson.Field
		Name        respjson.Field
		Platform    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingBotLoginGroup) RawJSON() string { return r.JSON.raw }
func (r *MeetingBotLoginGroup) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The meeting platform the group's accounts sign in to.
type MeetingBotLoginGroupPlatform string

const (
	MeetingBotLoginGroupPlatformGoogleMeet MeetingBotLoginGroupPlatform = "google_meet"
	MeetingBotLoginGroupPlatformTeams      MeetingBotLoginGroupPlatform = "teams"
)

type MeetingBotLoginGroupResponse struct {
	Data MeetingBotLoginGroup `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingBotLoginGroupResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingBotLoginGroupResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingBotLoginGroupListResponse struct {
	Data []MeetingBotLoginGroup `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingBotLoginGroupListResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingBotLoginGroupListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingBotLoginGroupNewParams struct {
	// Letters, digits, spaces, and underscores, with at least one letter or digit.
	// Unique per platform within the account.
	Name string `json:"name" api:"required"`
	// Any of "google_meet", "teams".
	Platform MeetingBotLoginGroupNewParamsPlatform `json:"platform,omitzero" api:"required"`
	paramObj
}

func (r MeetingBotLoginGroupNewParams) MarshalJSON() (data []byte, err error) {
	type shadow MeetingBotLoginGroupNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingBotLoginGroupNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingBotLoginGroupNewParamsPlatform string

const (
	MeetingBotLoginGroupNewParamsPlatformGoogleMeet MeetingBotLoginGroupNewParamsPlatform = "google_meet"
	MeetingBotLoginGroupNewParamsPlatformTeams      MeetingBotLoginGroupNewParamsPlatform = "teams"
)
