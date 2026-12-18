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
// MeetingBotLoginGroupLoginService contains methods and other services that help
// with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMeetingBotLoginGroupLoginService] method instead.
type MeetingBotLoginGroupLoginService struct {
	Options []option.RequestOption
}

// NewMeetingBotLoginGroupLoginService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewMeetingBotLoginGroupLoginService(opts ...option.RequestOption) (r MeetingBotLoginGroupLoginService) {
	r = MeetingBotLoginGroupLoginService{}
	r.Options = opts
	return
}

// Add a bot account to a login group, or replace the secret of an address already
// in the group. Teams logins take `email` and `password`; Google Meet logins take
// `email`, `certificate`, and `private_key`. Secrets are stored encrypted and
// never returned. A group holds up to 100 logins.
func (r *MeetingBotLoginGroupLoginService) New(ctx context.Context, id string, body MeetingBotLoginGroupLoginNewParams, opts ...option.RequestOption) (res *MeetingBotLoginGroupLoginNewResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("meeting_bot_login_groups/%s/logins", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Remove one bot account from a login group.
func (r *MeetingBotLoginGroupLoginService) Delete(ctx context.Context, loginID string, body MeetingBotLoginGroupLoginDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	if loginID == "" {
		err = errors.New("missing required login_id parameter")
		return err
	}
	path := fmt.Sprintf("meeting_bot_login_groups/%s/logins/%s", url.PathEscape(body.ID), url.PathEscape(loginID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// One bot account in a login group. Passwords, certificates, and private keys are
// never returned.
type MeetingBotLogin struct {
	// Login ID.
	ID string `json:"id" api:"required"`
	// Failed sign-ins since the last success or upload.
	ConsecutiveSignInFailures int64     `json:"consecutive_sign_in_failures" api:"required"`
	CreatedAt                 time.Time `json:"created_at" api:"required" format:"date-time"`
	// The account's address, lowercased.
	Email string `json:"email" api:"required"`
	// Whether sessions can use the login.
	IsActive bool `json:"is_active" api:"required"`
	// When a sign-in with the login last failed.
	LastSignInFailedAt time.Time `json:"last_sign_in_failed_at" api:"required" format:"date-time"`
	// When a sign-in with the login last succeeded.
	LastSignInSucceededAt time.Time `json:"last_sign_in_succeeded_at" api:"required" format:"date-time"`
	// When a session last used the login.
	LastUsedAt time.Time `json:"last_used_at" api:"required" format:"date-time"`
	// `unused`: no sign-in attempted yet. `ready`: the last sign-in succeeded, or only
	// one has failed since. `failing`: two or more sign-ins failed in a row; fix the
	// account and upload the login again to reset it.
	//
	// Any of "unused", "ready", "failing".
	Status    MeetingBotLoginStatus `json:"status" api:"required"`
	UpdatedAt time.Time             `json:"updated_at" api:"required" format:"date-time"`
	// Google Meet only: the Workspace domain whose single sign-on profile trusts the
	// uploaded certificate. `null` for Teams.
	WorkspaceDomain string `json:"workspace_domain" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                        respjson.Field
		ConsecutiveSignInFailures respjson.Field
		CreatedAt                 respjson.Field
		Email                     respjson.Field
		IsActive                  respjson.Field
		LastSignInFailedAt        respjson.Field
		LastSignInSucceededAt     respjson.Field
		LastUsedAt                respjson.Field
		Status                    respjson.Field
		UpdatedAt                 respjson.Field
		WorkspaceDomain           respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingBotLogin) RawJSON() string { return r.JSON.raw }
func (r *MeetingBotLogin) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `unused`: no sign-in attempted yet. `ready`: the last sign-in succeeded, or only
// one has failed since. `failing`: two or more sign-ins failed in a row; fix the
// account and upload the login again to reset it.
type MeetingBotLoginStatus string

const (
	MeetingBotLoginStatusUnused  MeetingBotLoginStatus = "unused"
	MeetingBotLoginStatusReady   MeetingBotLoginStatus = "ready"
	MeetingBotLoginStatusFailing MeetingBotLoginStatus = "failing"
)

type MeetingBotLoginGroupLoginNewResponse struct {
	// One bot account in a login group. Passwords, certificates, and private keys are
	// never returned.
	Data MeetingBotLogin `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MeetingBotLoginGroupLoginNewResponse) RawJSON() string { return r.JSON.raw }
func (r *MeetingBotLoginGroupLoginNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingBotLoginGroupLoginNewParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	OfTeamsLogin *MeetingBotLoginGroupLoginNewParamsBodyTeamsLogin `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfGoogleMeetLogin *MeetingBotLoginGroupLoginNewParamsBodyGoogleMeetLogin `json:",inline"`

	paramObj
}

func (u MeetingBotLoginGroupLoginNewParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTeamsLogin, u.OfGoogleMeetLogin)
}
func (r *MeetingBotLoginGroupLoginNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Email, Password are required.
type MeetingBotLoginGroupLoginNewParamsBodyTeamsLogin struct {
	// Microsoft 365 work account address.
	Email string `json:"email" api:"required"`
	// The account's password, on a single line. The account must not require
	// multi-factor authentication.
	Password string `json:"password" api:"required"`
	paramObj
}

func (r MeetingBotLoginGroupLoginNewParamsBodyTeamsLogin) MarshalJSON() (data []byte, err error) {
	type shadow MeetingBotLoginGroupLoginNewParamsBodyTeamsLogin
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingBotLoginGroupLoginNewParamsBodyTeamsLogin) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Certificate, Email, PrivateKey are required.
type MeetingBotLoginGroupLoginNewParamsBodyGoogleMeetLogin struct {
	// PEM X.509 certificate uploaded as the verification certificate of the Workspace
	// single sign-on profile.
	Certificate string `json:"certificate" api:"required"`
	// Google Workspace user address.
	Email string `json:"email" api:"required"`
	// PEM RSA private key matching `certificate`, used to sign the SAML response for
	// this user.
	PrivateKey string `json:"private_key" api:"required"`
	// Workspace domain used as the SAML issuer. Defaults to the domain of `email`.
	WorkspaceDomain param.Opt[string] `json:"workspace_domain,omitzero"`
	paramObj
}

func (r MeetingBotLoginGroupLoginNewParamsBodyGoogleMeetLogin) MarshalJSON() (data []byte, err error) {
	type shadow MeetingBotLoginGroupLoginNewParamsBodyGoogleMeetLogin
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *MeetingBotLoginGroupLoginNewParamsBodyGoogleMeetLogin) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MeetingBotLoginGroupLoginDeleteParams struct {
	ID string `path:"id" api:"required" json:"-"`
	paramObj
}
