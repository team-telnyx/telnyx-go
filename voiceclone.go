// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apiform"
	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Capture and manage voice identities as clones for use in text-to-speech
// synthesis.
//
// VoiceCloneService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVoiceCloneService] method instead.
type VoiceCloneService struct {
	Options []option.RequestOption
}

// NewVoiceCloneService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVoiceCloneService(opts ...option.RequestOption) (r VoiceCloneService) {
	r = VoiceCloneService{}
	r.Options = opts
	return
}

// Creates a new voice clone by capturing the voice identity of an existing voice
// design. The clone can then be used for text-to-speech synthesis.
func (r *VoiceCloneService) New(ctx context.Context, body VoiceCloneNewParams, opts ...option.RequestOption) (res *VoiceCloneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "voice_clones"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Updates the name, language, or gender of a voice clone.
func (r *VoiceCloneService) Update(ctx context.Context, id string, body VoiceCloneUpdateParams, opts ...option.RequestOption) (res *VoiceCloneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("voice_clones/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Returns a paginated list of voice clones belonging to the authenticated account.
func (r *VoiceCloneService) List(ctx context.Context, query VoiceCloneListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[VoiceCloneData], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "voice_clones"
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

// Returns a paginated list of voice clones belonging to the authenticated account.
func (r *VoiceCloneService) ListAutoPaging(ctx context.Context, query VoiceCloneListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[VoiceCloneData] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Permanently deletes a voice clone. This action cannot be undone.
func (r *VoiceCloneService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("voice_clones/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Creates a new voice clone by uploading an audio file directly. Supported
// formats: WAV, MP3, FLAC, OGG, M4A. Maximum file size: 20MB. Reference audio is
// trimmed per model: Qwen3TTS, Bayan, and Resemble use the first 10 seconds, Ultra
// uses up to 60 seconds, and Minimax accepts 10 seconds to 5 minutes. Ultra clones
// return `202` with status `pending`; all other models return `201` with status
// `active`. Bayan clones require `ref_text` (the exact transcript of the reference
// audio) and support `ar` (default) and `en` only. Resemble clones
// (`provider: resemble`) take `model_id` `Pro`, `Turbo`, or `Urdu`.
func (r *VoiceCloneService) NewFromUpload(ctx context.Context, body VoiceCloneNewFromUploadParams, opts ...option.RequestOption) (res *VoiceCloneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "voice_clones/from_upload"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Downloads the WAV audio sample that was used to create the voice clone.
func (r *VoiceCloneService) DownloadSample(ctx context.Context, id string, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "audio/wav")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("voice_clones/%s/sample", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Clones a stored voice sample with any provider and model. The sample is cut per
// model: 10 seconds, cut at a pause for Qwen3TTS, Bayan, and Resemble; up to 60
// seconds for Ultra; as is for Minimax. For models that use a transcript
// (Qwen3TTS, Bayan), `ref_text` is transcribed from that exact cut unless given.
// Automatic transcription is available only in US data locality; elsewhere, Bayan
// clones require `ref_text`. Preview the cut and its transcript with
// `GET /voice_samples/{id}/reference`. Ultra clones return `202` with status
// `pending`; all other models return `201` with status `active`.
func (r *VoiceCloneService) FromSample(ctx context.Context, body VoiceCloneFromSampleParams, opts ...option.RequestOption) (res *VoiceCloneResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "voice_clones/from_sample"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// A voice clone object.
type VoiceCloneData struct {
	// Unique identifier for the voice clone.
	ID string `json:"id" format:"uuid"`
	// Timestamp when the voice clone was created.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender VoiceCloneDataGender `json:"gender" api:"nullable"`
	// Voice style description. If not explicitly set on upload, falls back to the
	// source design's prompt text.
	Label string `json:"label" api:"nullable"`
	// Language code of the voice clone (ISO 639-1, or the Resemble catalogue code such
	// as `en-US`).
	Language string `json:"language" api:"nullable"`
	// TTS model identifier for the voice clone.
	//
	// Any of "Qwen3TTS", "Ultra", "Bayan", "speech-2.8-turbo", "Pro", "Turbo", "Urdu".
	ModelID VoiceCloneDataModelID `json:"model_id"`
	// Name of the voice clone.
	Name string `json:"name"`
	// Voice synthesis provider used for this clone.
	//
	// Any of "telnyx", "minimax", "resemble".
	Provider VoiceCloneDataProvider `json:"provider"`
	// List of TTS model identifiers supported by this clone's provider.
	ProviderSupportedModels []string `json:"provider_supported_models"`
	// Provider-specific voice identifier used for TTS synthesis. May differ from the
	// clone UUID depending on the provider and model.
	ProviderVoiceID string `json:"provider_voice_id" api:"nullable"`
	// Identifies the resource type.
	//
	// Any of "voice_clone".
	RecordType VoiceCloneDataRecordType `json:"record_type"`
	// UUID of the source voice design. `null` for clones created from an upload or a
	// voice sample.
	SourceVoiceDesignID string `json:"source_voice_design_id" api:"nullable" format:"uuid"`
	// Version of the source voice design used. `null` for clones created from an
	// upload or a voice sample.
	SourceVoiceDesignVersion int64 `json:"source_voice_design_version" api:"nullable"`
	// Clone status. pending for Ultra clones while on-prem import is in progress,
	// active once ready, failed if verification timed out, expired if not kept alive.
	//
	// Any of "active", "pending", "failed", "expired".
	Status VoiceCloneDataStatus `json:"status"`
	// Timestamp when the voice clone was last updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// UUID of the voice sample this clone was created from or backs, if any. Becomes
	// `null` when that voice sample is deleted.
	VoiceSampleID string `json:"voice_sample_id" api:"nullable" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                       respjson.Field
		CreatedAt                respjson.Field
		Gender                   respjson.Field
		Label                    respjson.Field
		Language                 respjson.Field
		ModelID                  respjson.Field
		Name                     respjson.Field
		Provider                 respjson.Field
		ProviderSupportedModels  respjson.Field
		ProviderVoiceID          respjson.Field
		RecordType               respjson.Field
		SourceVoiceDesignID      respjson.Field
		SourceVoiceDesignVersion respjson.Field
		Status                   respjson.Field
		UpdatedAt                respjson.Field
		VoiceSampleID            respjson.Field
		ExtraFields              map[string]respjson.Field
		raw                      string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VoiceCloneData) RawJSON() string { return r.JSON.raw }
func (r *VoiceCloneData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Gender of the voice clone.
type VoiceCloneDataGender string

const (
	VoiceCloneDataGenderMale    VoiceCloneDataGender = "male"
	VoiceCloneDataGenderFemale  VoiceCloneDataGender = "female"
	VoiceCloneDataGenderNeutral VoiceCloneDataGender = "neutral"
)

// TTS model identifier for the voice clone.
type VoiceCloneDataModelID string

const (
	VoiceCloneDataModelIDQwen3Tts       VoiceCloneDataModelID = "Qwen3TTS"
	VoiceCloneDataModelIDUltra          VoiceCloneDataModelID = "Ultra"
	VoiceCloneDataModelIDBayan          VoiceCloneDataModelID = "Bayan"
	VoiceCloneDataModelIDSpeech2_8Turbo VoiceCloneDataModelID = "speech-2.8-turbo"
	VoiceCloneDataModelIDPro            VoiceCloneDataModelID = "Pro"
	VoiceCloneDataModelIDTurbo          VoiceCloneDataModelID = "Turbo"
	VoiceCloneDataModelIDUrdu           VoiceCloneDataModelID = "Urdu"
)

// Voice synthesis provider used for this clone.
type VoiceCloneDataProvider string

const (
	VoiceCloneDataProviderTelnyx   VoiceCloneDataProvider = "telnyx"
	VoiceCloneDataProviderMinimax  VoiceCloneDataProvider = "minimax"
	VoiceCloneDataProviderResemble VoiceCloneDataProvider = "resemble"
)

// Identifies the resource type.
type VoiceCloneDataRecordType string

const (
	VoiceCloneDataRecordTypeVoiceClone VoiceCloneDataRecordType = "voice_clone"
)

// Clone status. pending for Ultra clones while on-prem import is in progress,
// active once ready, failed if verification timed out, expired if not kept alive.
type VoiceCloneDataStatus string

const (
	VoiceCloneDataStatusActive  VoiceCloneDataStatus = "active"
	VoiceCloneDataStatusPending VoiceCloneDataStatus = "pending"
	VoiceCloneDataStatusFailed  VoiceCloneDataStatus = "failed"
	VoiceCloneDataStatusExpired VoiceCloneDataStatus = "expired"
)

// Response envelope for a single voice clone.
type VoiceCloneResponse struct {
	// A voice clone object.
	Data VoiceCloneData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VoiceCloneResponse) RawJSON() string { return r.JSON.raw }
func (r *VoiceCloneResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Pagination metadata returned with list responses.
type VoiceDesignsPaginationMeta struct {
	// Current page number (1-based).
	PageNumber int64 `json:"page_number"`
	// Number of results per page.
	PageSize int64 `json:"page_size"`
	// Total number of pages.
	TotalPages int64 `json:"total_pages"`
	// Total number of results across all pages.
	TotalResults int64 `json:"total_results"`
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
func (r VoiceDesignsPaginationMeta) RawJSON() string { return r.JSON.raw }
func (r *VoiceDesignsPaginationMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VoiceCloneNewParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set. Create
	// a voice clone from a voice design using the Telnyx provider.
	OfTelnyxDesignClone *VoiceCloneNewParamsVoiceCloneRequestTelnyxDesignClone `json:",inline"`
	// This field is a request body variant, only one variant field can be set. Create
	// a voice clone from a voice design using the Minimax provider.
	OfMinimaxDesignClone *VoiceCloneNewParamsVoiceCloneRequestMinimaxDesignClone `json:",inline"`

	paramObj
}

func (u VoiceCloneNewParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTelnyxDesignClone, u.OfMinimaxDesignClone)
}
func (r *VoiceCloneNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Create a voice clone from a voice design using the Telnyx provider.
//
// The properties Gender, Language, Name, VoiceDesignID are required.
type VoiceCloneNewParamsVoiceCloneRequestTelnyxDesignClone struct {
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender string `json:"gender,omitzero" api:"required"`
	// ISO 639-1 language code for the clone. Supports the combined Telnyx language
	// set.
	Language string `json:"language" api:"required"`
	// Name for the voice clone.
	Name string `json:"name" api:"required"`
	// UUID of the source voice design to clone.
	VoiceDesignID string `json:"voice_design_id" api:"required" format:"uuid"`
	// Voice synthesis provider. Defaults to `telnyx`.
	//
	// Any of "telnyx", "minimax".
	Provider string `json:"provider,omitzero"`
	paramObj
}

func (r VoiceCloneNewParamsVoiceCloneRequestTelnyxDesignClone) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneNewParamsVoiceCloneRequestTelnyxDesignClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneNewParamsVoiceCloneRequestTelnyxDesignClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceCloneNewParamsVoiceCloneRequestTelnyxDesignClone](
		"gender", "male", "female", "neutral",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewParamsVoiceCloneRequestTelnyxDesignClone](
		"provider", "telnyx", "minimax",
	)
}

// Create a voice clone from a voice design using the Minimax provider.
//
// The properties Gender, Language, Name, Provider, VoiceDesignID are required.
type VoiceCloneNewParamsVoiceCloneRequestMinimaxDesignClone struct {
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender string `json:"gender,omitzero" api:"required"`
	// ISO 639-1 language code for the clone. Supports the Minimax language set.
	Language string `json:"language" api:"required"`
	// Name for the voice clone.
	Name string `json:"name" api:"required"`
	// Voice synthesis provider. Must be `minimax`.
	//
	// Any of "telnyx", "minimax".
	Provider string `json:"provider,omitzero" api:"required"`
	// UUID of the source voice design to clone.
	VoiceDesignID string `json:"voice_design_id" api:"required" format:"uuid"`
	paramObj
}

func (r VoiceCloneNewParamsVoiceCloneRequestMinimaxDesignClone) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneNewParamsVoiceCloneRequestMinimaxDesignClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneNewParamsVoiceCloneRequestMinimaxDesignClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceCloneNewParamsVoiceCloneRequestMinimaxDesignClone](
		"gender", "male", "female", "neutral",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewParamsVoiceCloneRequestMinimaxDesignClone](
		"provider", "telnyx", "minimax",
	)
}

type VoiceCloneUpdateParams struct {
	// New name for the voice clone.
	Name string `json:"name" api:"required"`
	// Updated ISO 639-1 language code or `auto`.
	Language param.Opt[string] `json:"language,omitzero"`
	// Updated gender for the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender VoiceCloneUpdateParamsGender `json:"gender,omitzero"`
	paramObj
}

func (r VoiceCloneUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Updated gender for the voice clone.
type VoiceCloneUpdateParamsGender string

const (
	VoiceCloneUpdateParamsGenderMale    VoiceCloneUpdateParamsGender = "male"
	VoiceCloneUpdateParamsGenderFemale  VoiceCloneUpdateParamsGender = "female"
	VoiceCloneUpdateParamsGenderNeutral VoiceCloneUpdateParamsGender = "neutral"
)

type VoiceCloneListParams struct {
	// When `true`, only voice clones that `POST /voice_samples/from_clone` accepts:
	// uploaded clones with their own stored audio that do not back a voice sample yet.
	FilterImportable param.Opt[bool] `query:"filter[importable],omitzero" json:"-"`
	// Case-insensitive substring filter on the name field.
	FilterName param.Opt[string] `query:"filter[name],omitzero" json:"-"`
	// Only voice clones created from, or turned into, this voice sample. A malformed
	// ID returns an empty list.
	FilterVoiceSampleID param.Opt[string] `query:"filter[voice_sample_id],omitzero" format:"uuid" json:"-"`
	// Page number for pagination (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Filter by TTS model. Case-insensitive.
	//
	// Any of "Qwen3TTS", "Ultra", "Bayan", "speech-2.8-turbo", "Pro", "Turbo", "Urdu".
	FilterModelID VoiceCloneListParamsFilterModelID `query:"filter[model_id],omitzero" json:"-"`
	// Filter by voice synthesis provider. Case-insensitive.
	//
	// Any of "telnyx", "minimax", "resemble".
	FilterProvider VoiceCloneListParamsFilterProvider `query:"filter[provider],omitzero" json:"-"`
	// Sort order. Prefix with `-` for descending. Defaults to `-created_at`.
	//
	// Any of "name", "-name", "created_at", "-created_at".
	Sort VoiceCloneListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VoiceCloneListParams]'s query parameters as `url.Values`.
func (r VoiceCloneListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by TTS model. Case-insensitive.
type VoiceCloneListParamsFilterModelID string

const (
	VoiceCloneListParamsFilterModelIDQwen3Tts       VoiceCloneListParamsFilterModelID = "Qwen3TTS"
	VoiceCloneListParamsFilterModelIDUltra          VoiceCloneListParamsFilterModelID = "Ultra"
	VoiceCloneListParamsFilterModelIDBayan          VoiceCloneListParamsFilterModelID = "Bayan"
	VoiceCloneListParamsFilterModelIDSpeech2_8Turbo VoiceCloneListParamsFilterModelID = "speech-2.8-turbo"
	VoiceCloneListParamsFilterModelIDPro            VoiceCloneListParamsFilterModelID = "Pro"
	VoiceCloneListParamsFilterModelIDTurbo          VoiceCloneListParamsFilterModelID = "Turbo"
	VoiceCloneListParamsFilterModelIDUrdu           VoiceCloneListParamsFilterModelID = "Urdu"
)

// Filter by voice synthesis provider. Case-insensitive.
type VoiceCloneListParamsFilterProvider string

const (
	VoiceCloneListParamsFilterProviderTelnyx   VoiceCloneListParamsFilterProvider = "telnyx"
	VoiceCloneListParamsFilterProviderMinimax  VoiceCloneListParamsFilterProvider = "minimax"
	VoiceCloneListParamsFilterProviderResemble VoiceCloneListParamsFilterProvider = "resemble"
)

// Sort order. Prefix with `-` for descending. Defaults to `-created_at`.
type VoiceCloneListParamsSort string

const (
	VoiceCloneListParamsSortName          VoiceCloneListParamsSort = "name"
	VoiceCloneListParamsSortNameDesc      VoiceCloneListParamsSort = "-name"
	VoiceCloneListParamsSortCreatedAt     VoiceCloneListParamsSort = "created_at"
	VoiceCloneListParamsSortCreatedAtDesc VoiceCloneListParamsSort = "-created_at"
)

type VoiceCloneNewFromUploadParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	// Upload-based voice clone using the Telnyx Qwen3TTS model (default).
	OfTelnyxQwen3TtsClone *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Upload-based voice clone using the Telnyx Ultra model.
	OfTelnyxUltraClone *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Upload-based voice clone using the Telnyx Bayan model (Arabic and English). The
	// clone is `active` on creation. Use it as voice `Telnyx.Bayan.<clone_id>`.
	OfTelnyxBayanClone *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Upload-based voice clone using the Minimax provider.
	OfMinimaxClone *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	// Upload-based voice clone using the Resemble provider. The clone is `active` on
	// creation. Use it as voice `Resemble.<model_id>.<clone_id>`.
	OfResembleClone *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone `json:",inline"`

	paramObj
}

func (r VoiceCloneNewFromUploadParams) MarshalMultipart() (data []byte, contentType string, err error) {
	buf := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buf)
	err = apiform.MarshalRoot(r, writer)
	if err == nil {
		err = apiform.WriteExtras(writer, r.ExtraFields())
	}
	if err != nil {
		writer.Close()
		return nil, "", err
	}
	err = writer.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

// Upload-based voice clone using the Telnyx Qwen3TTS model (default).
//
// The properties AudioFile, Gender, Language, Name, Provider are required.
type VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone struct {
	// Audio file to clone the voice from. Supported formats: WAV, MP3, FLAC, OGG, M4A.
	// For best quality, provide 5–10 seconds of clear, uninterrupted speech. Maximum
	// size: 20MB.
	AudioFile io.Reader `json:"audio_file,omitzero" api:"required" format:"binary"`
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender string `json:"gender,omitzero" api:"required"`
	// ISO 639-1 language code from the Qwen language set.
	Language string `json:"language" api:"required"`
	// Name for the voice clone.
	Name string `json:"name" api:"required"`
	// Voice synthesis provider. Must be `telnyx`.
	//
	// Any of "telnyx", "minimax".
	Provider string `json:"provider,omitzero" api:"required"`
	// Optional custom label describing the voice style.
	Label param.Opt[string] `json:"label,omitzero"`
	// Optional transcript of the audio file. Providing this improves clone quality.
	RefText param.Opt[string] `json:"ref_text,omitzero"`
	// TTS model identifier. Nullable/omittable — defaults to Qwen3TTS.
	//
	// Any of "Qwen3TTS".
	ModelID string `json:"model_id,omitzero"`
	paramObj
}

func (r VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone](
		"gender", "male", "female", "neutral",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone](
		"provider", "telnyx", "minimax",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxQwen3TtsClone](
		"model_id", "Qwen3TTS",
	)
}

// Upload-based voice clone using the Telnyx Ultra model.
//
// The properties AudioFile, Gender, Language, ModelID, Name, Provider are
// required.
type VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone struct {
	// Audio file to clone the voice from. Supported formats: WAV, MP3, FLAC, OGG, M4A.
	// For best quality, provide up to 60 seconds of clear, uninterrupted speech.
	// Maximum size: 20MB.
	AudioFile io.Reader `json:"audio_file,omitzero" api:"required" format:"binary"`
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender string `json:"gender,omitzero" api:"required"`
	// ISO 639-1 language code from the Ultra language set (42 languages).
	Language string `json:"language" api:"required"`
	// TTS model identifier. Must be `Ultra`.
	//
	// Any of "Ultra".
	ModelID string `json:"model_id,omitzero" api:"required"`
	// Name for the voice clone.
	Name string `json:"name" api:"required"`
	// Voice synthesis provider. Must be `telnyx`.
	//
	// Any of "telnyx", "minimax".
	Provider string `json:"provider,omitzero" api:"required"`
	// Optional custom label describing the voice style.
	Label param.Opt[string] `json:"label,omitzero"`
	// Optional transcript of the audio file. Providing this improves clone quality.
	RefText param.Opt[string] `json:"ref_text,omitzero"`
	paramObj
}

func (r VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone](
		"gender", "male", "female", "neutral",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone](
		"model_id", "Ultra",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxUltraClone](
		"provider", "telnyx", "minimax",
	)
}

// Upload-based voice clone using the Telnyx Bayan model (Arabic and English). The
// clone is `active` on creation. Use it as voice `Telnyx.Bayan.<clone_id>`.
//
// The properties AudioFile, Gender, ModelID, Name, RefText are required.
type VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone struct {
	// Audio file to clone the voice from. Supported formats: WAV, MP3, FLAC, OGG, M4A.
	// Converted to 24 kHz mono WAV and trimmed to the first 10 seconds. For best
	// quality, provide about 10 seconds of clean, single-speaker speech. Maximum size:
	// 20MB.
	AudioFile io.Reader `json:"audio_file,omitzero" api:"required" format:"binary"`
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender string `json:"gender,omitzero" api:"required"`
	// TTS model identifier. Must be `Bayan`.
	//
	// Any of "Bayan".
	ModelID string `json:"model_id,omitzero" api:"required"`
	// Name for the voice clone.
	Name string `json:"name" api:"required"`
	// Exact transcript of the reference audio. Required for Bayan: a missing, empty,
	// or whitespace-only value returns `422` with `source.pointer` `/ref_text`. An
	// inaccurate transcript can make synthesis with the clone truncated or garbled.
	// Record a known script of about 10 seconds and pass it verbatim.
	RefText string `json:"ref_text" api:"required"`
	// Optional custom label describing the voice style.
	Label param.Opt[string] `json:"label,omitzero"`
	// Language of the reference audio: `ar` (Arabic) or `en` (English). Defaults to
	// `ar`. Other values return `422`.
	//
	// Any of "ar", "en".
	Language string `json:"language,omitzero"`
	// Voice synthesis provider. Defaults to `telnyx`.
	//
	// Any of "telnyx".
	Provider string `json:"provider,omitzero"`
	paramObj
}

func (r VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone](
		"gender", "male", "female", "neutral",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone](
		"model_id", "Bayan",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone](
		"language", "ar", "en",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestTelnyxBayanClone](
		"provider", "telnyx",
	)
}

// Upload-based voice clone using the Minimax provider.
//
// The properties AudioFile, Gender, Language, Name, Provider are required.
type VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone struct {
	// Audio file to clone the voice from. Supported formats: WAV, MP3, FLAC, OGG, M4A.
	// For best quality, provide 5–10 seconds of clear, uninterrupted speech. Maximum
	// size: 20MB.
	AudioFile io.Reader `json:"audio_file,omitzero" api:"required" format:"binary"`
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender string `json:"gender,omitzero" api:"required"`
	// ISO 639-1 language code from the Minimax language set.
	Language string `json:"language" api:"required"`
	// Name for the voice clone.
	Name string `json:"name" api:"required"`
	// Voice synthesis provider. Must be `minimax`.
	//
	// Any of "telnyx", "minimax".
	Provider string `json:"provider,omitzero" api:"required"`
	// Optional custom label describing the voice style.
	Label param.Opt[string] `json:"label,omitzero"`
	// Optional transcript of the audio file. Providing this improves clone quality.
	RefText param.Opt[string] `json:"ref_text,omitzero"`
	// TTS model identifier. Nullable — defaults to speech-2.8-turbo.
	//
	// Any of "speech-2.8-turbo".
	ModelID string `json:"model_id,omitzero"`
	paramObj
}

func (r VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone](
		"gender", "male", "female", "neutral",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone](
		"provider", "telnyx", "minimax",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestMinimaxClone](
		"model_id", "speech-2.8-turbo",
	)
}

// Upload-based voice clone using the Resemble provider. The clone is `active` on
// creation. Use it as voice `Resemble.<model_id>.<clone_id>`.
//
// The properties AudioFile, Gender, ModelID, Name, Provider are required.
type VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone struct {
	// Audio file to clone the voice from. Supported formats: WAV, MP3, FLAC, OGG, M4A.
	// Converted to WAV and trimmed to the first 10 seconds. For best quality, provide
	// about 10 seconds of clean, single-speaker speech. Maximum size: 20MB.
	AudioFile io.Reader `json:"audio_file,omitzero" api:"required" format:"binary"`
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender string `json:"gender,omitzero" api:"required"`
	// Resemble model: `Pro`, `Turbo` (English only), or `Urdu`. A clone works only
	// with this model.
	//
	// Any of "Pro", "Turbo", "Urdu".
	ModelID string `json:"model_id,omitzero" api:"required"`
	// Name for the voice clone.
	Name string `json:"name" api:"required"`
	// Voice synthesis provider. Must be `resemble`.
	//
	// Any of "resemble".
	Provider string `json:"provider,omitzero" api:"required"`
	// Optional custom label describing the voice style.
	Label param.Opt[string] `json:"label,omitzero"`
	// Language of the reference audio, matched case-insensitively. Pro: required, one
	// of `ar`, `da`, `de`, `el`, `en-US`, `es`, `fi`, `fr-fr`, `he`, `hi`, `it`, `ja`,
	// `ko`, `ms`, `nl`, `no`, `pl`, `pt`, `ru`, `sv`, `sw`, `tr`, `zh`. Turbo: `en` or
	// `en-US` (default `en-US`). Urdu: `ur` (default). Other values return `422`.
	//
	// Any of "ar", "da", "de", "el", "en", "en-US", "es", "fi", "fr-fr", "he", "hi",
	// "it", "ja", "ko", "ms", "nl", "no", "pl", "pt", "ru", "sv", "sw", "tr", "ur",
	// "zh".
	Language string `json:"language,omitzero"`
	paramObj
}

func (r VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone](
		"gender", "male", "female", "neutral",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone](
		"model_id", "Pro", "Turbo", "Urdu",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone](
		"provider", "resemble",
	)
	apijson.RegisterFieldValidator[VoiceCloneNewFromUploadParamsVoiceCloneUploadRequestResembleClone](
		"language", "ar", "da", "de", "el", "en", "en-US", "es", "fi", "fr-fr", "he", "hi", "it", "ja", "ko", "ms", "nl", "no", "pl", "pt", "ru", "sv", "sw", "tr", "ur", "zh",
	)
}

type VoiceCloneFromSampleParams struct {
	// Name for the voice clone. Must not be blank and must be unique per organization
	// and provider.
	Name string `json:"name" api:"required"`
	// UUID of the voice sample to clone from.
	VoiceSampleID string `json:"voice_sample_id" api:"required" format:"uuid"`
	// Optional custom label describing the voice style.
	Label param.Opt[string] `json:"label,omitzero"`
	// Clone language. Defaults to the voice sample's language, mapped to the model's
	// language code (for example `en` becomes `en-US` for Resemble `Pro`). A language
	// the model doesn't support returns `422`.
	Language param.Opt[string] `json:"language,omitzero"`
	// Exact transcript of this model's cut, overriding the automatic one. Preview the
	// cut and its transcript with `GET /voice_samples/{id}/reference`. When omitted,
	// the sample's own `ref_text` is used if the cut keeps the whole sample; otherwise
	// the cut is transcribed automatically, in US data locality only. Bayan needs a
	// transcript, so outside US data locality pass `ref_text` unless the sample's own
	// `ref_text` applies.
	RefText param.Opt[string] `json:"ref_text,omitzero"`
	// Gender of the voice clone.
	//
	// Any of "male", "female", "neutral".
	Gender VoiceCloneFromSampleParamsGender `json:"gender,omitzero"`
	// Model to clone with. Valid `provider` and `model_id` pairs: `telnyx` with
	// `Qwen3TTS`, `Ultra`, or `Bayan`; `minimax` with `speech-2.8-turbo`; `resemble`
	// with `Pro`, `Turbo`, or `Urdu`. Any other pair returns `422`. Defaults to
	// `Qwen3TTS` for `telnyx` or `speech-2.8-turbo` for `minimax`; required for
	// `resemble`.
	//
	// Any of "Qwen3TTS", "Ultra", "Bayan", "speech-2.8-turbo", "Pro", "Turbo", "Urdu".
	ModelID VoiceCloneFromSampleParamsModelID `json:"model_id,omitzero"`
	// Voice clone provider. Defaults to `telnyx`.
	//
	// Any of "telnyx", "minimax", "resemble".
	Provider VoiceCloneFromSampleParamsProvider `json:"provider,omitzero"`
	paramObj
}

func (r VoiceCloneFromSampleParams) MarshalJSON() (data []byte, err error) {
	type shadow VoiceCloneFromSampleParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceCloneFromSampleParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Gender of the voice clone.
type VoiceCloneFromSampleParamsGender string

const (
	VoiceCloneFromSampleParamsGenderMale    VoiceCloneFromSampleParamsGender = "male"
	VoiceCloneFromSampleParamsGenderFemale  VoiceCloneFromSampleParamsGender = "female"
	VoiceCloneFromSampleParamsGenderNeutral VoiceCloneFromSampleParamsGender = "neutral"
)

// Model to clone with. Valid `provider` and `model_id` pairs: `telnyx` with
// `Qwen3TTS`, `Ultra`, or `Bayan`; `minimax` with `speech-2.8-turbo`; `resemble`
// with `Pro`, `Turbo`, or `Urdu`. Any other pair returns `422`. Defaults to
// `Qwen3TTS` for `telnyx` or `speech-2.8-turbo` for `minimax`; required for
// `resemble`.
type VoiceCloneFromSampleParamsModelID string

const (
	VoiceCloneFromSampleParamsModelIDQwen3Tts       VoiceCloneFromSampleParamsModelID = "Qwen3TTS"
	VoiceCloneFromSampleParamsModelIDUltra          VoiceCloneFromSampleParamsModelID = "Ultra"
	VoiceCloneFromSampleParamsModelIDBayan          VoiceCloneFromSampleParamsModelID = "Bayan"
	VoiceCloneFromSampleParamsModelIDSpeech2_8Turbo VoiceCloneFromSampleParamsModelID = "speech-2.8-turbo"
	VoiceCloneFromSampleParamsModelIDPro            VoiceCloneFromSampleParamsModelID = "Pro"
	VoiceCloneFromSampleParamsModelIDTurbo          VoiceCloneFromSampleParamsModelID = "Turbo"
	VoiceCloneFromSampleParamsModelIDUrdu           VoiceCloneFromSampleParamsModelID = "Urdu"
)

// Voice clone provider. Defaults to `telnyx`.
type VoiceCloneFromSampleParamsProvider string

const (
	VoiceCloneFromSampleParamsProviderTelnyx   VoiceCloneFromSampleParamsProvider = "telnyx"
	VoiceCloneFromSampleParamsProviderMinimax  VoiceCloneFromSampleParamsProvider = "minimax"
	VoiceCloneFromSampleParamsProviderResemble VoiceCloneFromSampleParamsProvider = "resemble"
)
