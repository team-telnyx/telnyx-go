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
	shimjson "github.com/team-telnyx/telnyx-go/v4/internal/encoding/json"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Register and manage speech-to-text (STT) engines you publish, and find the
// public engines other organizations published, so an AI Assistant, TeXML, Call
// Control or a WebSocket session can transcribe with one, using your own key for
// it, instead of a Telnyx-integrated vendor.
//
// SttIntegrationService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewSttIntegrationService] method instead.
type SttIntegrationService struct {
	Options []option.RequestOption
}

// NewSttIntegrationService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewSttIntegrationService(opts ...option.RequestOption) (r SttIntegrationService) {
	r = SttIntegrationService{}
	r.Options = opts
	return
}

// Register a WebSocket speech-to-text engine. The engine starts at `status: draft`
// and cannot serve other organizations' traffic until an admin approves it (your
// own organization can try it with its own key meanwhile). It is
// `visibility: private` unless you set `public`: a private engine can be used only
// by your organization, a public one by any organization once it is `active`. See
// the [Community STT engines guide](/docs/voice/stt/community-engines) for the
// full review flow.
//
// `websocket_url` must be `wss://` with a real host; a plain `ws://` URL is
// rejected, and so is a credential embedded in it. Callers bring their own key for
// your engine: Telnyx stores none, so there is nothing to register here. The
// engine needs at least one `models` entry.
func (r *SttIntegrationService) New(ctx context.Context, body SttIntegrationNewParams, opts ...option.RequestOption) (res *CommunitySttEngine, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "stt_integrations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Retrieve one of your own community STT engines by ID.
func (r *SttIntegrationService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *CommunitySttEngine, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("stt_integrations/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Update one of your own community STT engines. `PATCH` behaves the same as `PUT`:
// only the fields you send are changed. `name` cannot be changed after creation:
// it may be sent only if it equals the engine's current name, otherwise the
// request is rejected with a `422`. Changing `websocket_url`, any `supported_*`
// field, `models` (including any model's `supported_languages`), `default_model`,
// or narrowing-to-public `visibility` invalidates an existing approval — the
// engine returns to `review_status: null` and must be re-reviewed, since what was
// approved is no longer what's being served.
func (r *SttIntegrationService) Update(ctx context.Context, id string, body SttIntegrationUpdateParams, opts ...option.RequestOption) (res *CommunitySttEngine, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("stt_integrations/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List every community STT engine your organization has registered, at any status
// or visibility. Use `GET /stt_integrations/discoverable` instead to also see
// other organizations' public, active engines.
func (r *SttIntegrationService) List(ctx context.Context, query SttIntegrationListParams, opts ...option.RequestOption) (res *SttIntegrationListResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "stt_integrations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Delete one of your own community STT engines. The engine disappears from every
// listing and lookup and can no longer serve traffic, but its `name` stays
// reserved for your organization: no other organization can register it, and you
// can register it again later. An assistant or call still configured with that
// engine name cannot use it until an engine with that name exists again.
func (r *SttIntegrationService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("stt_integrations/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Pause an `active` engine so it stops serving traffic, without deleting it.
// Owner-initiated and owner-reversible via `enable`. Only an `active` engine can
// be disabled. While an engine is disabled, no organization can use it, including
// other organizations if it is `public`.
func (r *SttIntegrationService) Disable(ctx context.Context, id string, opts ...option.RequestOption) (res *CommunitySttEngine, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("stt_integrations/%s/disable", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Resume a `disabled` engine. Only a `disabled` engine can be enabled — this
// cannot clear a Telnyx-initiated `suspended` status (an SLA or abuse action).
// Contact support if your engine is suspended.
func (r *SttIntegrationService) Enable(ctx context.Context, id string, opts ...option.RequestOption) (res *CommunitySttEngine, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("stt_integrations/%s/enable", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Update one of your own community STT engines. Only the fields you send are
// changed. `name` cannot be changed after creation: it may be sent only if it
// equals the engine's current name, otherwise the request is rejected with a
// `422`. Changing `websocket_url`, any `supported_*` field, `models` (including
// any model's `supported_languages`), `default_model`, or narrowing-to-public
// `visibility` invalidates an existing approval — the engine returns to
// `review_status: null` and must be re-reviewed, since what was approved is no
// longer what's being served.
func (r *SttIntegrationService) Replace(ctx context.Context, id string, body SttIntegrationReplaceParams, opts ...option.RequestOption) (res *CommunitySttEngine, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("stt_integrations/%s", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// List every engine you own (any status or visibility), plus every other
// organization's engine that is `visibility: public` and `status: active`. Each
// entry is redacted to the fields needed to reference the engine — no owner
// identifiers, contact details or review-workflow detail, even for your own rows.
// A row with `status: active` can be used: set `transcription.model` to the row's
// `name`, or to `<name>/<model>` for one of its models, and
// `transcription.api_key_ref` to your own key for the engine (see its
// `documentation_url`). Your own `draft` engine can be tried by your organization
// only; your `disabled` and `suspended` engines are listed too, but cannot serve
// traffic. Using another organization's engine sends your callers' audio to the
// publisher's server, so check its `data_retention_policy_url` first. The
// publisher can withdraw a public engine at any time (by making it private,
// disabling or deleting it), after which calls that name it stop transcribing with
// it.
func (r *SttIntegrationService) GetDiscoverable(ctx context.Context, query SttIntegrationGetDiscoverableParams, opts ...option.RequestOption) (res *SttIntegrationGetDiscoverableResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "stt_integrations/discoverable"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// The full record of a community STT engine you own. Select it by the engine's
// `name` (not its `id`), with your own key for it (`api_key_ref`): on an
// assistant, `model` is the name, or `<name>/<model>` for one of its `models`; on
// Call Control, WebSocket streaming and TeXML, the name goes in the engine field
// and the model in a separate field.
type CommunitySttEngine struct {
	ID string `json:"id" api:"required"`
	// The model used when a call names none: the `name` of one of `models`. Always
	// present; with a single model, it is that model.
	DefaultModel string `json:"default_model" api:"required"`
	// The models your engine offers, each with the languages it supports. A caller
	// selects one by sending its `name` as `model` next to the engine's name; your
	// engine receives it as the `model` connect parameter. At least one, up to 20;
	// each `name` is 1-32 characters: lowercase letters, digits, hyphens, underscores
	// and dots, starting with a letter or digit. A model's `supported_languages` is
	// its own list: a model that lists none accepts any language. Models and their
	// languages are reviewed with the engine: changing them requires re-approval.
	// Sending `models` replaces the whole list.
	Models []CommunitySttEngineModel `json:"models" api:"required"`
	// The engine's unique name. Send it as the engine (for example the start of
	// `model` on an assistant).
	Name           string `json:"name" api:"required"`
	OrganizationID string `json:"organization_id" api:"required"`
	// Whether the engine can serve traffic right now — independent of `visibility` and
	// `review_status`. `draft`: not yet approved (new and awaiting its first review,
	// rejected and awaiting a fix, or approved earlier and awaiting re-review after a
	// review-sensitive change). `active`: serving traffic. `disabled`: owner-paused,
	// reversible via `enable`. `suspended`: Telnyx-paused (an SLA or abuse action) —
	// the owner cannot clear this by calling `enable`; Telnyx can reinstate it.
	//
	// Any of "draft", "active", "disabled", "suspended".
	Status CommunitySttEngineStatus `json:"status" api:"required"`
	UserID string                   `json:"user_id" api:"required"`
	// `private`: listed only for the owning organization, and usable only by it while
	// `status` is `draft` or `active`. `public`: once `status` is `active`, listed for
	// every organization via `GET /stt_integrations/discoverable` and usable by any
	// organization, by the engine's `name`. A public engine that is not `active`
	// (`draft`, `disabled` or `suspended`) is not usable by other organizations.
	//
	// Any of "private", "public".
	Visibility             CommunitySttEngineVisibility `json:"visibility" api:"required"`
	WebsocketURL           string                       `json:"websocket_url" api:"required"`
	ConnectTimeoutMs       int64                        `json:"connect_timeout_ms"`
	ContactEmail           string                       `json:"contact_email" api:"nullable"`
	CreatedAt              time.Time                    `json:"created_at" api:"nullable" format:"date-time"`
	DataRetentionPolicyURL string                       `json:"data_retention_policy_url" api:"nullable"`
	// An `https://` page where callers learn how to get a key for your engine and how
	// to use it.
	DocumentationURL string `json:"documentation_url" api:"nullable"`
	FallbackEngine   string `json:"fallback_engine" api:"nullable"`
	// An admin's note, set only alongside a `rejected` review decision.
	ReviewNotes string `json:"review_notes" api:"nullable"`
	// `pending`: submitted, awaiting an admin decision. `approved`: currently approved
	// for its last-submitted configuration. `rejected`: the last submission was
	// declined; see `review_notes`. `null`: never submitted, or a since-approved
	// engine had a review-sensitive field change and needs re-approval.
	//
	// Any of "pending", "approved", "rejected".
	ReviewStatus         CommunitySttEngineReviewStatus `json:"review_status" api:"nullable"`
	ReviewedAt           time.Time                      `json:"reviewed_at" api:"nullable" format:"date-time"`
	SupportedEncodings   []string                       `json:"supported_encodings" api:"nullable"`
	SupportedSampleRates []int64                        `json:"supported_sample_rates" api:"nullable"`
	UpdatedAt            time.Time                      `json:"updated_at" api:"nullable" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		DefaultModel           respjson.Field
		Models                 respjson.Field
		Name                   respjson.Field
		OrganizationID         respjson.Field
		Status                 respjson.Field
		UserID                 respjson.Field
		Visibility             respjson.Field
		WebsocketURL           respjson.Field
		ConnectTimeoutMs       respjson.Field
		ContactEmail           respjson.Field
		CreatedAt              respjson.Field
		DataRetentionPolicyURL respjson.Field
		DocumentationURL       respjson.Field
		FallbackEngine         respjson.Field
		ReviewNotes            respjson.Field
		ReviewStatus           respjson.Field
		ReviewedAt             respjson.Field
		SupportedEncodings     respjson.Field
		SupportedSampleRates   respjson.Field
		UpdatedAt              respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommunitySttEngine) RawJSON() string { return r.JSON.raw }
func (r *CommunitySttEngine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `pending`: submitted, awaiting an admin decision. `approved`: currently approved
// for its last-submitted configuration. `rejected`: the last submission was
// declined; see `review_notes`. `null`: never submitted, or a since-approved
// engine had a review-sensitive field change and needs re-approval.
type CommunitySttEngineReviewStatus string

const (
	CommunitySttEngineReviewStatusPending  CommunitySttEngineReviewStatus = "pending"
	CommunitySttEngineReviewStatusApproved CommunitySttEngineReviewStatus = "approved"
	CommunitySttEngineReviewStatusRejected CommunitySttEngineReviewStatus = "rejected"
)

type CommunitySttEngineListMeta struct {
	PageNumber   int64 `json:"page_number" api:"required"`
	PageSize     int64 `json:"page_size" api:"required"`
	TotalPages   int64 `json:"total_pages" api:"required"`
	TotalResults int64 `json:"total_results" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		PageNumber   respjson.Field
		PageSize     respjson.Field
		TotalPages   respjson.Field
		TotalResults respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommunitySttEngineListMeta) RawJSON() string { return r.JSON.raw }
func (r *CommunitySttEngineListMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One model an engine offers, with the languages it supports.
type CommunitySttEngineModel struct {
	// The model's name, sent by callers as `model` and to your engine as the `model`
	// connect parameter. 1-32 characters: lowercase letters, digits, hyphens,
	// underscores and dots, starting with a letter or digit.
	Name string `json:"name" api:"required"`
	// The languages this model supports. Omit or leave empty for no restriction. A
	// model's languages are its own.
	SupportedLanguages []string `json:"supported_languages"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name               respjson.Field
		SupportedLanguages respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommunitySttEngineModel) RawJSON() string { return r.JSON.raw }
func (r *CommunitySttEngineModel) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this CommunitySttEngineModel to a CommunitySttEngineModelParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// CommunitySttEngineModelParam.Overrides()
func (r CommunitySttEngineModel) ToParam() CommunitySttEngineModelParam {
	return param.Override[CommunitySttEngineModelParam](json.RawMessage(r.RawJSON()))
}

// One model an engine offers, with the languages it supports.
//
// The property Name is required.
type CommunitySttEngineModelParam struct {
	// The model's name, sent by callers as `model` and to your engine as the `model`
	// connect parameter. 1-32 characters: lowercase letters, digits, hyphens,
	// underscores and dots, starting with a letter or digit.
	Name string `json:"name" api:"required"`
	// The languages this model supports. Omit or leave empty for no restriction. A
	// model's languages are its own.
	SupportedLanguages []string `json:"supported_languages,omitzero"`
	paramObj
}

func (r CommunitySttEngineModelParam) MarshalJSON() (data []byte, err error) {
	type shadow CommunitySttEngineModelParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *CommunitySttEngineModelParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the engine can serve traffic right now — independent of `visibility` and
// `review_status`. `draft`: not yet approved (new and awaiting its first review,
// rejected and awaiting a fix, or approved earlier and awaiting re-review after a
// review-sensitive change). `active`: serving traffic. `disabled`: owner-paused,
// reversible via `enable`. `suspended`: Telnyx-paused (an SLA or abuse action) —
// the owner cannot clear this by calling `enable`; Telnyx can reinstate it.
type CommunitySttEngineStatus string

const (
	CommunitySttEngineStatusDraft     CommunitySttEngineStatus = "draft"
	CommunitySttEngineStatusActive    CommunitySttEngineStatus = "active"
	CommunitySttEngineStatusDisabled  CommunitySttEngineStatus = "disabled"
	CommunitySttEngineStatusSuspended CommunitySttEngineStatus = "suspended"
)

// `private`: listed only for the owning organization, and usable only by it while
// `status` is `draft` or `active`. `public`: once `status` is `active`, listed for
// every organization via `GET /stt_integrations/discoverable` and usable by any
// organization, by the engine's `name`. A public engine that is not `active`
// (`draft`, `disabled` or `suspended`) is not usable by other organizations.
type CommunitySttEngineVisibility string

const (
	CommunitySttEngineVisibilityPrivate CommunitySttEngineVisibility = "private"
	CommunitySttEngineVisibilityPublic  CommunitySttEngineVisibility = "public"
)

// Every field is optional — only the fields present in the request are changed.
// `name`, `websocket_url`, `models`, `default_model` and `visibility` reject an
// explicit `null` (they're required on the underlying record); omit a field
// entirely to leave it unchanged. Send `null` to clear `documentation_url`,
// `contact_email`, `data_retention_policy_url` or `fallback_engine`. `name` is
// immutable: send it only if it equals the current name.
type UpdateCommunitySttEngineRequestParam struct {
	// Send `null` to clear it; omit the field to leave it unchanged.
	ContactEmail param.Opt[string] `json:"contact_email,omitzero"`
	// Send `null` to clear it; omit the field to leave it unchanged.
	DataRetentionPolicyURL param.Opt[string] `json:"data_retention_policy_url,omitzero"`
	// An `https://` page where callers learn how to get a key for your engine and how
	// to use it, with a host and no credentials in it, at most 2048 characters. Send
	// `null` to clear it; omit the field to leave it unchanged.
	DocumentationURL param.Opt[string] `json:"documentation_url,omitzero" format:"uri"`
	// Send `null` to clear it; omit the field to leave it unchanged.
	FallbackEngine   param.Opt[string] `json:"fallback_engine,omitzero"`
	ConnectTimeoutMs param.Opt[int64]  `json:"connect_timeout_ms,omitzero"`
	// The model used when a call names none. Must be the `name` of one of `models`.
	// Required when the engine has more than one model; with a single model it is that
	// model and may be omitted.
	DefaultModel param.Opt[string] `json:"default_model,omitzero"`
	// The engine's unique name, and how you select it: send it as the engine (the
	// start of `model` on an assistant, `<name>` or `<name>/<model>`;
	// `transcription_engine` on Call Control and WebSocket streaming;
	// `transcriptionEngine` in TeXML) together with your own key (`api_key_ref`). 1-64
	// characters: lowercase letters, digits, hyphens and underscores, starting with a
	// letter or digit. Vendor names (`deepgram`, `azure`, `telnyx`, `google`, `xai`,
	// `assemblyai`, `speechmatics`, `soniox`, `parakeet`, `nvidia`, `omi-health`,
	// `humain`, `reson8`, `cohere`, `fish`, `fishaudio`, `fish-audio`, `openai`,
	// `distil-whisper`, and the spellings `omi_health`, `distil_whisper`,
	// `fish_audio`, `deepgram-flux` and `deepgram_flux`), Deepgram's models written
	// without the vendor (`flux`, `flux-multi`, `nova-2`, `nova-3` and
	// `nova-3-medical`), the legacy engine codes `a` and `b`, and `custom` are
	// reserved. Unique across all Telnyx accounts and cannot be changed after
	// creation.
	Name param.Opt[string] `json:"name,omitzero"`
	// Must be a `wss://` URL with a host on the public internet; the same rules as
	// when registering.
	WebsocketURL param.Opt[string] `json:"websocket_url,omitzero"`
	// The models your engine offers, each with the languages it supports. A caller
	// selects one by sending its `name` as `model` next to the engine's name; your
	// engine receives it as the `model` connect parameter. At least one, up to 20;
	// each `name` is 1-32 characters: lowercase letters, digits, hyphens, underscores
	// and dots, starting with a letter or digit. A model's `supported_languages` is
	// its own list: a model that lists none accepts any language. Models and their
	// languages are reviewed with the engine: changing them requires re-approval.
	// Sending `models` replaces the whole list.
	Models []CommunitySttEngineModelParam `json:"models,omitzero"`
	// Audio formats your engine accepts: any of `linear16`, `linear32`, `mulaw`,
	// `alaw`, `opus`, `amr_nb` and `speex`. It must include `linear32`, the format
	// calls and AI Assistants send. Declaring none (or an empty list) means your
	// engine receives `linear16`, `linear32`, `mulaw` or `alaw`; to receive `opus`,
	// `amr_nb` or `speex`, list them.
	//
	// Any of "linear16", "linear32", "mulaw", "alaw", "opus", "amr_nb", "speex".
	SupportedEncodings []string `json:"supported_encodings,omitzero"`
	// Audio sample rates (Hz) your engine accepts, from 1 to 48000. It must include
	// `16000`, the rate calls and AI Assistants send. Declaring none (or an empty
	// list) means your engine receives 8000 or 16000 Hz audio; to receive any other
	// rate, list it.
	SupportedSampleRates []int64 `json:"supported_sample_rates,omitzero"`
	// `private`: listed only for the owning organization, and usable only by it while
	// `status` is `draft` or `active`. `public`: once `status` is `active`, listed for
	// every organization via `GET /stt_integrations/discoverable` and usable by any
	// organization, by the engine's `name`. A public engine that is not `active`
	// (`draft`, `disabled` or `suspended`) is not usable by other organizations.
	//
	// Any of "private", "public".
	Visibility CommunitySttEngineVisibility `json:"visibility,omitzero"`
	paramObj
}

func (r UpdateCommunitySttEngineRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow UpdateCommunitySttEngineRequestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *UpdateCommunitySttEngineRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SttIntegrationListResponse struct {
	Data []CommunitySttEngine       `json:"data" api:"required"`
	Meta CommunitySttEngineListMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SttIntegrationListResponse) RawJSON() string { return r.JSON.raw }
func (r *SttIntegrationListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SttIntegrationGetDiscoverableResponse struct {
	Data []SttIntegrationGetDiscoverableResponseData `json:"data" api:"required"`
	Meta CommunitySttEngineListMeta                  `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SttIntegrationGetDiscoverableResponse) RawJSON() string { return r.JSON.raw }
func (r *SttIntegrationGetDiscoverableResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A redacted projection of a community STT engine, safe to show across
// organizations — excludes owner identifiers, `contact_email`, and review-workflow
// fields.
type SttIntegrationGetDiscoverableResponseData struct {
	ID string `json:"id" api:"required"`
	// The model used when a call names none: the `name` of one of `models`. Always
	// present; with a single model, it is that model.
	DefaultModel string `json:"default_model" api:"required"`
	// The models your engine offers, each with the languages it supports. A caller
	// selects one by sending its `name` as `model` next to the engine's name; your
	// engine receives it as the `model` connect parameter. At least one, up to 20;
	// each `name` is 1-32 characters: lowercase letters, digits, hyphens, underscores
	// and dots, starting with a letter or digit. A model's `supported_languages` is
	// its own list: a model that lists none accepts any language. Models and their
	// languages are reviewed with the engine: changing them requires re-approval.
	// Sending `models` replaces the whole list.
	Models []CommunitySttEngineModel `json:"models" api:"required"`
	// The engine's unique name. Send it as the engine (for example the start of
	// `model` on an assistant).
	Name string `json:"name" api:"required"`
	// Whether the engine can serve traffic right now — independent of `visibility` and
	// `review_status`. `draft`: not yet approved (new and awaiting its first review,
	// rejected and awaiting a fix, or approved earlier and awaiting re-review after a
	// review-sensitive change). `active`: serving traffic. `disabled`: owner-paused,
	// reversible via `enable`. `suspended`: Telnyx-paused (an SLA or abuse action) —
	// the owner cannot clear this by calling `enable`; Telnyx can reinstate it.
	//
	// Any of "draft", "active", "disabled", "suspended".
	Status CommunitySttEngineStatus `json:"status" api:"required"`
	// `private`: listed only for the owning organization, and usable only by it while
	// `status` is `draft` or `active`. `public`: once `status` is `active`, listed for
	// every organization via `GET /stt_integrations/discoverable` and usable by any
	// organization, by the engine's `name`. A public engine that is not `active`
	// (`draft`, `disabled` or `suspended`) is not usable by other organizations.
	//
	// Any of "private", "public".
	Visibility             CommunitySttEngineVisibility `json:"visibility" api:"required"`
	WebsocketURL           string                       `json:"websocket_url" api:"required"`
	ConnectTimeoutMs       int64                        `json:"connect_timeout_ms" api:"nullable"`
	CreatedAt              time.Time                    `json:"created_at" api:"nullable" format:"date-time"`
	DataRetentionPolicyURL string                       `json:"data_retention_policy_url" api:"nullable"`
	// Where to learn how to get a key for this engine and how to use it.
	DocumentationURL     string   `json:"documentation_url" api:"nullable"`
	SupportedEncodings   []string `json:"supported_encodings" api:"nullable"`
	SupportedSampleRates []int64  `json:"supported_sample_rates" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                     respjson.Field
		DefaultModel           respjson.Field
		Models                 respjson.Field
		Name                   respjson.Field
		Status                 respjson.Field
		Visibility             respjson.Field
		WebsocketURL           respjson.Field
		ConnectTimeoutMs       respjson.Field
		CreatedAt              respjson.Field
		DataRetentionPolicyURL respjson.Field
		DocumentationURL       respjson.Field
		SupportedEncodings     respjson.Field
		SupportedSampleRates   respjson.Field
		ExtraFields            map[string]respjson.Field
		raw                    string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SttIntegrationGetDiscoverableResponseData) RawJSON() string { return r.JSON.raw }
func (r *SttIntegrationGetDiscoverableResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SttIntegrationNewParams struct {
	// The models your engine offers, each with the languages it supports. A caller
	// selects one by sending its `name` as `model` next to the engine's name; your
	// engine receives it as the `model` connect parameter. At least one, up to 20;
	// each `name` is 1-32 characters: lowercase letters, digits, hyphens, underscores
	// and dots, starting with a letter or digit. A model's `supported_languages` is
	// its own list: a model that lists none accepts any language. Models and their
	// languages are reviewed with the engine: changing them requires re-approval.
	// Sending `models` replaces the whole list.
	Models []CommunitySttEngineModelParam `json:"models,omitzero" api:"required"`
	// The engine's unique name, and how you select it: send it as the engine (the
	// start of `model` on an assistant, `<name>` or `<name>/<model>`;
	// `transcription_engine` on Call Control and WebSocket streaming;
	// `transcriptionEngine` in TeXML) together with your own key (`api_key_ref`). 1-64
	// characters: lowercase letters, digits, hyphens and underscores, starting with a
	// letter or digit. Vendor names (`deepgram`, `azure`, `telnyx`, `google`, `xai`,
	// `assemblyai`, `speechmatics`, `soniox`, `parakeet`, `nvidia`, `omi-health`,
	// `humain`, `reson8`, `cohere`, `fish`, `fishaudio`, `fish-audio`, `openai`,
	// `distil-whisper`, and the spellings `omi_health`, `distil_whisper`,
	// `fish_audio`, `deepgram-flux` and `deepgram_flux`), Deepgram's models written
	// without the vendor (`flux`, `flux-multi`, `nova-2`, `nova-3` and
	// `nova-3-medical`), the legacy engine codes `a` and `b`, and `custom` are
	// reserved. Unique across all Telnyx accounts and cannot be changed after
	// creation.
	Name string `json:"name" api:"required"`
	// The engine's WebSocket endpoint. Must be a `wss://` URL with a host on the
	// public internet: plaintext `ws://`, private, loopback, link-local, shared
	// (carrier-grade NAT), benchmarking, documentation, multicast and reserved
	// addresses, numeric spellings of an address other than the plain dotted form, and
	// internal hostnames (single-label names and names ending in `.local`,
	// `.internal`, `.consul`, `.svc` or `.telnyx.io`, for example) are rejected. Do
	// not embed credentials in the URL: a query parameter whose name looks like a
	// credential (it contains `token`, `key`, `secret`, `password`, `pwd`, `auth`,
	// `credential` or `bearer`) is rejected, and callers send their own key.
	WebsocketURL string `json:"websocket_url" api:"required"`
	// The model used when a call names none. Must be the `name` of one of `models`.
	// Required when the engine has more than one model; with a single model it is that
	// model and may be omitted.
	DefaultModel param.Opt[string] `json:"default_model,omitzero"`
	// How long a caller waits for your engine's WebSocket handshake before giving up.
	ConnectTimeoutMs param.Opt[int64] `json:"connect_timeout_ms,omitzero"`
	// Not shown on `GET /stt_integrations/discoverable`; visible only on your own
	// engine record.
	ContactEmail           param.Opt[string] `json:"contact_email,omitzero"`
	DataRetentionPolicyURL param.Opt[string] `json:"data_retention_policy_url,omitzero"`
	// An `https://` page where callers learn how to get a key for your engine and how
	// to use it, with a host and no credentials in it, at most 2048 characters. Shown
	// in `GET /stt_integrations/discoverable`.
	DocumentationURL param.Opt[string] `json:"documentation_url,omitzero" format:"uri"`
	// Stored for your own reference only — not currently read by any caller, so
	// setting it has no effect on call behavior yet.
	FallbackEngine param.Opt[string] `json:"fallback_engine,omitzero"`
	// Audio formats your engine accepts: any of `linear16`, `linear32`, `mulaw`,
	// `alaw`, `opus`, `amr_nb` and `speex`. It must include `linear32`, the format
	// calls and AI Assistants send. Declaring none (or an empty list) means your
	// engine receives `linear16`, `linear32`, `mulaw` or `alaw`; to receive `opus`,
	// `amr_nb` or `speex`, list them.
	//
	// Any of "linear16", "linear32", "mulaw", "alaw", "opus", "amr_nb", "speex".
	SupportedEncodings []string `json:"supported_encodings,omitzero"`
	// Audio sample rates (Hz) your engine accepts, from 1 to 48000. It must include
	// `16000`, the rate calls and AI Assistants send. Declaring none (or an empty
	// list) means your engine receives 8000 or 16000 Hz audio; to receive any other
	// rate, list it.
	SupportedSampleRates []int64 `json:"supported_sample_rates,omitzero"`
	// `private`: listed only for the owning organization, and usable only by it while
	// `status` is `draft` or `active`. `public`: once `status` is `active`, listed for
	// every organization via `GET /stt_integrations/discoverable` and usable by any
	// organization, by the engine's `name`. A public engine that is not `active`
	// (`draft`, `disabled` or `suspended`) is not usable by other organizations.
	//
	// Any of "private", "public".
	Visibility CommunitySttEngineVisibility `json:"visibility,omitzero"`
	paramObj
}

func (r SttIntegrationNewParams) MarshalJSON() (data []byte, err error) {
	type shadow SttIntegrationNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *SttIntegrationNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SttIntegrationUpdateParams struct {
	// Every field is optional — only the fields present in the request are changed.
	// `name`, `websocket_url`, `models`, `default_model` and `visibility` reject an
	// explicit `null` (they're required on the underlying record); omit a field
	// entirely to leave it unchanged. Send `null` to clear `documentation_url`,
	// `contact_email`, `data_retention_policy_url` or `fallback_engine`. `name` is
	// immutable: send it only if it equals the current name.
	UpdateCommunitySttEngineRequest UpdateCommunitySttEngineRequestParam
	paramObj
}

func (r SttIntegrationUpdateParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.UpdateCommunitySttEngineRequest)
}
func (r *SttIntegrationUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SttIntegrationListParams struct {
	// Consolidated page parameter (deepObject style). Originally: page[size],
	// page[number]
	Page SttIntegrationListParamsPage `query:"page,omitzero" json:"-"`
	// Filter by status.
	//
	// Any of "draft", "active", "disabled", "suspended".
	Status CommunitySttEngineStatus `query:"status,omitzero" json:"-"`
	// Filter by visibility.
	//
	// Any of "private", "public".
	Visibility CommunitySttEngineVisibility `query:"visibility,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SttIntegrationListParams]'s query parameters as
// `url.Values`.
func (r SttIntegrationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated page parameter (deepObject style). Originally: page[size],
// page[number]
type SttIntegrationListParamsPage struct {
	Number param.Opt[int64] `query:"number,omitzero" json:"-"`
	// Clamped to 1-100.
	Size param.Opt[int64] `query:"size,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SttIntegrationListParamsPage]'s query parameters as
// `url.Values`.
func (r SttIntegrationListParamsPage) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type SttIntegrationReplaceParams struct {
	// Every field is optional — only the fields present in the request are changed.
	// `name`, `websocket_url`, `models`, `default_model` and `visibility` reject an
	// explicit `null` (they're required on the underlying record); omit a field
	// entirely to leave it unchanged. Send `null` to clear `documentation_url`,
	// `contact_email`, `data_retention_policy_url` or `fallback_engine`. `name` is
	// immutable: send it only if it equals the current name.
	UpdateCommunitySttEngineRequest UpdateCommunitySttEngineRequestParam
	paramObj
}

func (r SttIntegrationReplaceParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.UpdateCommunitySttEngineRequest)
}
func (r *SttIntegrationReplaceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type SttIntegrationGetDiscoverableParams struct {
	// Consolidated page parameter (deepObject style). Originally: page[size],
	// page[number]
	Page SttIntegrationGetDiscoverableParamsPage `query:"page,omitzero" json:"-"`
	// Filter by status.
	//
	// Any of "draft", "active", "disabled", "suspended".
	Status CommunitySttEngineStatus `query:"status,omitzero" json:"-"`
	// Filter by visibility.
	//
	// Any of "private", "public".
	Visibility CommunitySttEngineVisibility `query:"visibility,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SttIntegrationGetDiscoverableParams]'s query parameters as
// `url.Values`.
func (r SttIntegrationGetDiscoverableParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Consolidated page parameter (deepObject style). Originally: page[size],
// page[number]
type SttIntegrationGetDiscoverableParamsPage struct {
	Number param.Opt[int64] `query:"number,omitzero" json:"-"`
	// Clamped to 1-100.
	Size param.Opt[int64] `query:"size,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [SttIntegrationGetDiscoverableParamsPage]'s query parameters
// as `url.Values`.
func (r SttIntegrationGetDiscoverableParamsPage) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
