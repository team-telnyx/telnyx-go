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

// Store reusable reference recordings and clone them with any voice clone provider
// and model.
//
// VoiceSampleService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVoiceSampleService] method instead.
type VoiceSampleService struct {
	Options []option.RequestOption
}

// NewVoiceSampleService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVoiceSampleService(opts ...option.RequestOption) (r VoiceSampleService) {
	r = VoiceSampleService{}
	r.Options = opts
	return
}

// Stores a reference recording that can seed voice clones for any provider and
// model. Supported formats: WAV, MP3, FLAC, OGG, M4A. Maximum file size: 20MB. The
// audio is converted to 24 kHz mono WAV and trimmed to 60 seconds; each clone
// derives its own cut from it.
func (r *VoiceSampleService) New(ctx context.Context, body VoiceSampleNewParams, opts ...option.RequestOption) (res *VoiceSampleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "voice_samples"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns a single voice sample by ID.
func (r *VoiceSampleService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *VoiceSampleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("voice_samples/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a paginated list of voice samples for the authenticated organization.
func (r *VoiceSampleService) List(ctx context.Context, query VoiceSampleListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[VoiceSampleData], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "voice_samples"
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

// Returns a paginated list of voice samples for the authenticated organization.
func (r *VoiceSampleService) ListAutoPaging(ctx context.Context, query VoiceSampleListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[VoiceSampleData] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// Deletes the voice sample and its stored audio. Voice clones created from it keep
// working; their `voice_sample_id` becomes `null`. If the audio cannot be deleted,
// nothing is deleted and the request can be retried.
func (r *VoiceSampleService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("voice_samples/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Turns an existing uploaded voice clone's stored audio into a reusable voice
// sample and links the clone to it. The audio is the clone's processed copy (often
// 10 seconds), so the sample has `source: clone`.
func (r *VoiceSampleService) FromClone(ctx context.Context, body VoiceSampleFromCloneParams, opts ...option.RequestOption) (res *VoiceSampleResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "voice_samples/from_clone"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Downloads the stored master recording (24 kHz mono WAV, at most 60 seconds).
// With `model_id`, returns the exact cut a voice clone with that model would use
// instead.
func (r *VoiceSampleService) GetAudio(ctx context.Context, id string, query VoiceSampleGetAudioParams, opts ...option.RequestOption) (res *http.Response, err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "audio/wav")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("voice_samples/%s/audio", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Returns the cut a voice clone with this model would use (listen to it with
// `GET /voice_samples/{id}/audio`, passing the `provider` and `model_id` returned
// here and the same `language`; without `model_id`, `/audio` returns the full
// recording instead) and, for models that use a transcript (Qwen3TTS, Bayan), the
// transcript of that cut. Listen, fix the text if needed, and pass it as
// `ref_text` to `POST /voice_clones/from_sample`.
func (r *VoiceSampleService) GetReference(ctx context.Context, id string, query VoiceSampleGetReferenceParams, opts ...option.RequestOption) (res *VoiceSampleGetReferenceResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("voice_samples/%s/reference", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// A reusable reference recording for voice cloning.
type VoiceSampleData struct {
	// Unique identifier for the voice sample.
	ID string `json:"id" format:"uuid"`
	// Timestamp when the voice sample was created.
	CreatedAt time.Time `json:"created_at" format:"date-time"`
	// Duration of the stored audio in seconds (at most 60).
	DurationS float64 `json:"duration_s"`
	// ISO 639-1 language code of the voice sample.
	Language string `json:"language"`
	// Name of the voice sample.
	Name string `json:"name"`
	// Identifies the resource type.
	//
	// Any of "voice_sample".
	RecordType VoiceSampleDataRecordType `json:"record_type"`
	// User-supplied transcript of the full sample, if any.
	RefText string `json:"ref_text" api:"nullable"`
	// Stored audio size in bytes.
	Size int64 `json:"size"`
	// How the sample was created: `upload` for an uploaded recording, or `clone` when
	// rebuilt from a voice clone's stored copy (often only 10 seconds).
	//
	// Any of "upload", "clone".
	Source VoiceSampleDataSource `json:"source"`
	// Timestamp when the voice sample was last updated.
	UpdatedAt time.Time `json:"updated_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		DurationS   respjson.Field
		Language    respjson.Field
		Name        respjson.Field
		RecordType  respjson.Field
		RefText     respjson.Field
		Size        respjson.Field
		Source      respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VoiceSampleData) RawJSON() string { return r.JSON.raw }
func (r *VoiceSampleData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Identifies the resource type.
type VoiceSampleDataRecordType string

const (
	VoiceSampleDataRecordTypeVoiceSample VoiceSampleDataRecordType = "voice_sample"
)

// How the sample was created: `upload` for an uploaded recording, or `clone` when
// rebuilt from a voice clone's stored copy (often only 10 seconds).
type VoiceSampleDataSource string

const (
	VoiceSampleDataSourceUpload VoiceSampleDataSource = "upload"
	VoiceSampleDataSourceClone  VoiceSampleDataSource = "clone"
)

// Response envelope for a single voice sample.
type VoiceSampleResponse struct {
	// A reusable reference recording for voice cloning.
	Data VoiceSampleData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VoiceSampleResponse) RawJSON() string { return r.JSON.raw }
func (r *VoiceSampleResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Response envelope for a voice sample reference preview.
type VoiceSampleGetReferenceResponse struct {
	// The exact reference audio and transcript a voice clone with this model would
	// use.
	Data VoiceSampleGetReferenceResponseData `json:"data"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VoiceSampleGetReferenceResponse) RawJSON() string { return r.JSON.raw }
func (r *VoiceSampleGetReferenceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The exact reference audio and transcript a voice clone with this model would
// use.
type VoiceSampleGetReferenceResponseData struct {
	// Duration of the cut in seconds.
	DurationS float64 `json:"duration_s"`
	// Target model.
	ModelID string `json:"model_id"`
	// Provider of the target model.
	Provider string `json:"provider"`
	// Identifies the resource type.
	//
	// Any of "voice_sample_reference".
	RecordType string `json:"record_type"`
	// Transcript the clone would use: the sample's own `ref_text` when the cut keeps
	// the whole sample, otherwise an automatic transcript of the cut. Empty for models
	// that do not use a transcript, or when automatic transcription is needed but
	// unavailable in this region.
	RefText string `json:"ref_text"`
	// UUID of the voice sample.
	VoiceSampleID string `json:"voice_sample_id" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DurationS     respjson.Field
		ModelID       respjson.Field
		Provider      respjson.Field
		RecordType    respjson.Field
		RefText       respjson.Field
		VoiceSampleID respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VoiceSampleGetReferenceResponseData) RawJSON() string { return r.JSON.raw }
func (r *VoiceSampleGetReferenceResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VoiceSampleNewParams struct {
	// Reference audio file. Supported formats: WAV, MP3, FLAC, OGG, M4A. Maximum size:
	// 20MB. Trimmed to 60 seconds.
	AudioFile io.Reader `json:"audio_file,omitzero" api:"required" format:"binary"`
	// ISO 639-1 language spoken in the sample (for example `en` or `ar`). Must be
	// supported by at least one voice clone model. A regional code such as `en-US` is
	// stored as its base code (`en`); each voice clone maps it to its model's form.
	Language string `json:"language" api:"required"`
	// Name of the voice sample. Must not be blank and must be unique per organization.
	Name string `json:"name" api:"required"`
	// Optional exact transcript of the uploaded audio.
	RefText param.Opt[string] `json:"ref_text,omitzero"`
	paramObj
}

func (r VoiceSampleNewParams) MarshalMultipart() (data []byte, contentType string, err error) {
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

type VoiceSampleListParams struct {
	// Case-insensitive substring filter on the name field.
	FilterName param.Opt[string] `query:"filter[name],omitzero" json:"-"`
	// Page number for pagination (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of results per page.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Sort order. Prefix with `-` for descending. Defaults to `-created_at`.
	//
	// Any of "name", "-name", "created_at", "-created_at".
	Sort VoiceSampleListParamsSort `query:"sort,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VoiceSampleListParams]'s query parameters as `url.Values`.
func (r VoiceSampleListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Sort order. Prefix with `-` for descending. Defaults to `-created_at`.
type VoiceSampleListParamsSort string

const (
	VoiceSampleListParamsSortName          VoiceSampleListParamsSort = "name"
	VoiceSampleListParamsSortNameDesc      VoiceSampleListParamsSort = "-name"
	VoiceSampleListParamsSortCreatedAt     VoiceSampleListParamsSort = "created_at"
	VoiceSampleListParamsSortCreatedAtDesc VoiceSampleListParamsSort = "-created_at"
)

type VoiceSampleFromCloneParams struct {
	// UUID of an uploaded voice clone of this organization.
	VoiceCloneID string `json:"voice_clone_id" api:"required" format:"uuid"`
	// ISO 639-1 language of the audio. Defaults to the clone's language; required when
	// the clone's language is `auto` or unset.
	Language param.Opt[string] `json:"language,omitzero"`
	// Name of the voice sample. Must be unique per organization. Defaults to the
	// clone's name.
	Name param.Opt[string] `json:"name,omitzero"`
	// Optional exact transcript of the clone's stored audio.
	RefText param.Opt[string] `json:"ref_text,omitzero"`
	paramObj
}

func (r VoiceSampleFromCloneParams) MarshalJSON() (data []byte, err error) {
	type shadow VoiceSampleFromCloneParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VoiceSampleFromCloneParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VoiceSampleGetAudioParams struct {
	// Clone language to check against the target model, as on
	// `POST /voice_clones/from_sample`. Defaults to the voice sample's language,
	// mapped to the model's language code. A language the model doesn't support
	// returns `422` with `source.pointer` `/language`. On `/audio`, ignored without
	// `model_id`.
	Language param.Opt[string] `query:"language,omitzero" json:"-"`
	// Target voice clone model. Must match `provider`: `telnyx` with `Qwen3TTS`,
	// `Ultra`, or `Bayan`; `minimax` with `speech-2.8-turbo`; `resemble` with `Pro`,
	// `Turbo`, or `Urdu`. Any other pair returns `422`. On `/reference`, defaults to
	// `Qwen3TTS` for `telnyx` or `speech-2.8-turbo` for `minimax`. On `/audio`, omit
	// it to download the full stored recording.
	//
	// Any of "Qwen3TTS", "Ultra", "Bayan", "speech-2.8-turbo", "Pro", "Turbo", "Urdu".
	ModelID VoiceSampleGetAudioParamsModelID `query:"model_id,omitzero" json:"-"`
	// Provider of the target model. Defaults to `telnyx`.
	//
	// Any of "telnyx", "minimax", "resemble".
	Provider VoiceSampleGetAudioParamsProvider `query:"provider,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VoiceSampleGetAudioParams]'s query parameters as
// `url.Values`.
func (r VoiceSampleGetAudioParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Target voice clone model. Must match `provider`: `telnyx` with `Qwen3TTS`,
// `Ultra`, or `Bayan`; `minimax` with `speech-2.8-turbo`; `resemble` with `Pro`,
// `Turbo`, or `Urdu`. Any other pair returns `422`. On `/reference`, defaults to
// `Qwen3TTS` for `telnyx` or `speech-2.8-turbo` for `minimax`. On `/audio`, omit
// it to download the full stored recording.
type VoiceSampleGetAudioParamsModelID string

const (
	VoiceSampleGetAudioParamsModelIDQwen3Tts       VoiceSampleGetAudioParamsModelID = "Qwen3TTS"
	VoiceSampleGetAudioParamsModelIDUltra          VoiceSampleGetAudioParamsModelID = "Ultra"
	VoiceSampleGetAudioParamsModelIDBayan          VoiceSampleGetAudioParamsModelID = "Bayan"
	VoiceSampleGetAudioParamsModelIDSpeech2_8Turbo VoiceSampleGetAudioParamsModelID = "speech-2.8-turbo"
	VoiceSampleGetAudioParamsModelIDPro            VoiceSampleGetAudioParamsModelID = "Pro"
	VoiceSampleGetAudioParamsModelIDTurbo          VoiceSampleGetAudioParamsModelID = "Turbo"
	VoiceSampleGetAudioParamsModelIDUrdu           VoiceSampleGetAudioParamsModelID = "Urdu"
)

// Provider of the target model. Defaults to `telnyx`.
type VoiceSampleGetAudioParamsProvider string

const (
	VoiceSampleGetAudioParamsProviderTelnyx   VoiceSampleGetAudioParamsProvider = "telnyx"
	VoiceSampleGetAudioParamsProviderMinimax  VoiceSampleGetAudioParamsProvider = "minimax"
	VoiceSampleGetAudioParamsProviderResemble VoiceSampleGetAudioParamsProvider = "resemble"
)

type VoiceSampleGetReferenceParams struct {
	// Clone language to check against the target model, as on
	// `POST /voice_clones/from_sample`. Defaults to the voice sample's language,
	// mapped to the model's language code. A language the model doesn't support
	// returns `422` with `source.pointer` `/language`. On `/audio`, ignored without
	// `model_id`.
	Language param.Opt[string] `query:"language,omitzero" json:"-"`
	// Target voice clone model. Must match `provider`: `telnyx` with `Qwen3TTS`,
	// `Ultra`, or `Bayan`; `minimax` with `speech-2.8-turbo`; `resemble` with `Pro`,
	// `Turbo`, or `Urdu`. Any other pair returns `422`. On `/reference`, defaults to
	// `Qwen3TTS` for `telnyx` or `speech-2.8-turbo` for `minimax`. On `/audio`, omit
	// it to download the full stored recording.
	//
	// Any of "Qwen3TTS", "Ultra", "Bayan", "speech-2.8-turbo", "Pro", "Turbo", "Urdu".
	ModelID VoiceSampleGetReferenceParamsModelID `query:"model_id,omitzero" json:"-"`
	// Provider of the target model. Defaults to `telnyx`.
	//
	// Any of "telnyx", "minimax", "resemble".
	Provider VoiceSampleGetReferenceParamsProvider `query:"provider,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VoiceSampleGetReferenceParams]'s query parameters as
// `url.Values`.
func (r VoiceSampleGetReferenceParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Target voice clone model. Must match `provider`: `telnyx` with `Qwen3TTS`,
// `Ultra`, or `Bayan`; `minimax` with `speech-2.8-turbo`; `resemble` with `Pro`,
// `Turbo`, or `Urdu`. Any other pair returns `422`. On `/reference`, defaults to
// `Qwen3TTS` for `telnyx` or `speech-2.8-turbo` for `minimax`. On `/audio`, omit
// it to download the full stored recording.
type VoiceSampleGetReferenceParamsModelID string

const (
	VoiceSampleGetReferenceParamsModelIDQwen3Tts       VoiceSampleGetReferenceParamsModelID = "Qwen3TTS"
	VoiceSampleGetReferenceParamsModelIDUltra          VoiceSampleGetReferenceParamsModelID = "Ultra"
	VoiceSampleGetReferenceParamsModelIDBayan          VoiceSampleGetReferenceParamsModelID = "Bayan"
	VoiceSampleGetReferenceParamsModelIDSpeech2_8Turbo VoiceSampleGetReferenceParamsModelID = "speech-2.8-turbo"
	VoiceSampleGetReferenceParamsModelIDPro            VoiceSampleGetReferenceParamsModelID = "Pro"
	VoiceSampleGetReferenceParamsModelIDTurbo          VoiceSampleGetReferenceParamsModelID = "Turbo"
	VoiceSampleGetReferenceParamsModelIDUrdu           VoiceSampleGetReferenceParamsModelID = "Urdu"
)

// Provider of the target model. Defaults to `telnyx`.
type VoiceSampleGetReferenceParamsProvider string

const (
	VoiceSampleGetReferenceParamsProviderTelnyx   VoiceSampleGetReferenceParamsProvider = "telnyx"
	VoiceSampleGetReferenceParamsProviderMinimax  VoiceSampleGetReferenceParamsProvider = "minimax"
	VoiceSampleGetReferenceParamsProviderResemble VoiceSampleGetReferenceParamsProvider = "resemble"
)
