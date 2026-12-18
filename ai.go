// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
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

// AIService contains methods and other services that help with interacting with
// the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAIService] method instead.
type AIService struct {
	Options []option.RequestOption
	// Configure AI assistant specifications
	Assistants AIAssistantService
	Audio      AIAudioService
	Chat       AIChatService
	// Identify common themes and patterns in your embedded documents
	Clusters AIClusterService
	// Create and manage logical collections of your Telnyx data, tune retrieval
	// settings, manage sources, and run collection-scoped semantic search.
	Collections AICollectionService
	// Manage historical AI assistant conversations
	Conversations AIConversationService
	// Embed documents and perform text searches
	Embeddings   AIEmbeddingService
	Integrations AIIntegrationService
	McpServers   AIMcpServerService
	Missions     AIMissionService
	OpenAI       AIOpenAIService
	// Configure AI assistant specifications
	Tools     AIToolService
	Anthropic AIAnthropicService
	Knowledge AIKnowledgeService
	Typesafe  AITypesafeService
	Memory    AIMemoryService
	// Create and manage real-time AI avatars
	Avatars   AIAvatarService
	Tests     AITestService
	Sandboxes AISandboxService
}

// NewAIService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAIService(opts ...option.RequestOption) (r AIService) {
	r = AIService{}
	r.Options = opts
	r.Assistants = NewAIAssistantService(opts...)
	r.Audio = NewAIAudioService(opts...)
	r.Chat = NewAIChatService(opts...)
	r.Clusters = NewAIClusterService(opts...)
	r.Collections = NewAICollectionService(opts...)
	r.Conversations = NewAIConversationService(opts...)
	r.Embeddings = NewAIEmbeddingService(opts...)
	r.Integrations = NewAIIntegrationService(opts...)
	r.McpServers = NewAIMcpServerService(opts...)
	r.Missions = NewAIMissionService(opts...)
	r.OpenAI = NewAIOpenAIService(opts...)
	r.Tools = NewAIToolService(opts...)
	r.Anthropic = NewAIAnthropicService(opts...)
	r.Knowledge = NewAIKnowledgeService(opts...)
	r.Typesafe = NewAITypesafeService(opts...)
	r.Memory = NewAIMemoryService(opts...)
	r.Avatars = NewAIAvatarService(opts...)
	r.Tests = NewAITestService(opts...)
	r.Sandboxes = NewAISandboxService(opts...)
	return
}

// Performs semantic vector search across conversation history records.
//
// **How it works:**
//
//  1. The query text is embedded into a 1024-dimensional vector using the
//     multilingual-e5-large model.
//  2. The vector is compared against indexed record chunks using semantic
//     similarity search.
//  3. When no region is specified, all regions are queried in parallel (fan-out)
//     and results are merged by score.
//  4. Results are ranked by similarity score (descending) and paginated via
//     `page[number]` / `page[size]`.
//
// **Authentication:** Requires a Telnyx API key via `Authorization: Bearer <key>`.
// Results are automatically scoped to the caller's organization —
// `organization_id` is injected from the auth token and cannot be overridden.
//
// **Chunking:** Records are split into chunks of up to 480 tokens with 64-token
// overlap at ingestion time. Each search result represents a single chunk, with
// `chunk_index` and `chunk_total` indicating its position within the original
// record.
//
// **Filtering:** Use `filter[field][operator]=value` query parameters to narrow
// results before vector search.
//
// Top-level filterable fields: `user_id`, `region`, `record_id`,
// `record_created_at`, `ingested_at`, `retention`
//
// Note: `retention` is filter-only — it can be used to narrow results but is not
// returned in the response body.
//
// Metadata fields: any field not in the list above is resolved to
// `data.metadata.<field>` (e.g., `filter[language]=en` →
// `data.metadata.language`).
//
// Supported filter operators:
//
// - `eq` — exact match (default when no operator specified)
// - `in` — match any of comma-separated values
// - `gte`, `gt`, `lte`, `lt` — range comparisons (useful for date filtering)
// - `contains` — wildcard substring match
//
// **Examples:**
//
// - `GET /v2/ai/conversation_histories?q=billing+issue&page[size]=10`
// - `GET /v2/ai/conversation_histories?q=setup+guide&region=USA&min_score=0.5`
// - `GET /v2/ai/conversation_histories?q=refund&filter[record_created_at][gte]=2026-01-01T00:00:00Z`
// - `GET /v2/ai/conversation_histories?q=outage&filter[region][in]=USA,DEU`
// - `GET /v2/ai/conversation_histories?q=hold+time&filter[language]=en`
func (r *AIService) GetConversationHistories(ctx context.Context, query AIGetConversationHistoriesParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[AIGetConversationHistoriesResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ai/conversation_histories"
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

// Performs semantic vector search across conversation history records.
//
// **How it works:**
//
//  1. The query text is embedded into a 1024-dimensional vector using the
//     multilingual-e5-large model.
//  2. The vector is compared against indexed record chunks using semantic
//     similarity search.
//  3. When no region is specified, all regions are queried in parallel (fan-out)
//     and results are merged by score.
//  4. Results are ranked by similarity score (descending) and paginated via
//     `page[number]` / `page[size]`.
//
// **Authentication:** Requires a Telnyx API key via `Authorization: Bearer <key>`.
// Results are automatically scoped to the caller's organization —
// `organization_id` is injected from the auth token and cannot be overridden.
//
// **Chunking:** Records are split into chunks of up to 480 tokens with 64-token
// overlap at ingestion time. Each search result represents a single chunk, with
// `chunk_index` and `chunk_total` indicating its position within the original
// record.
//
// **Filtering:** Use `filter[field][operator]=value` query parameters to narrow
// results before vector search.
//
// Top-level filterable fields: `user_id`, `region`, `record_id`,
// `record_created_at`, `ingested_at`, `retention`
//
// Note: `retention` is filter-only — it can be used to narrow results but is not
// returned in the response body.
//
// Metadata fields: any field not in the list above is resolved to
// `data.metadata.<field>` (e.g., `filter[language]=en` →
// `data.metadata.language`).
//
// Supported filter operators:
//
// - `eq` — exact match (default when no operator specified)
// - `in` — match any of comma-separated values
// - `gte`, `gt`, `lte`, `lt` — range comparisons (useful for date filtering)
// - `contains` — wildcard substring match
//
// **Examples:**
//
// - `GET /v2/ai/conversation_histories?q=billing+issue&page[size]=10`
// - `GET /v2/ai/conversation_histories?q=setup+guide&region=USA&min_score=0.5`
// - `GET /v2/ai/conversation_histories?q=refund&filter[record_created_at][gte]=2026-01-01T00:00:00Z`
// - `GET /v2/ai/conversation_histories?q=outage&filter[region][in]=USA,DEU`
// - `GET /v2/ai/conversation_histories?q=hold+time&filter[language]=en`
func (r *AIService) GetConversationHistoriesAutoPaging(ctx context.Context, query AIGetConversationHistoriesParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[AIGetConversationHistoriesResponse] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.GetConversationHistories(ctx, query, opts...))
}

// Tells you whether Sandboxes is enabled for your organization. During the
// invite-only preview, only enabled organizations can use the other Sandboxes
// endpoints; for any other organization they answer
// `403 sandboxes_not_whitelisted`. This endpoint answers `200` either way.
//
// `whitelisted: true` doesn't override the other checks: account verification,
// quotas, and `sandboxes_disabled` or `sandbox_creation_paused` still apply.
func (r *AIService) GetSandboxAccess(ctx context.Context, opts ...option.RequestOption) (res *AIGetSandboxAccessResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "ai/sandbox-access"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists the GPU types you can rent: each with the GPU counts it can be rented
// with, the CPU, memory and disk a sandbox of that type gets per GPU, and your
// organization's current price for it (`prices`). Types are priced per GPU per
// minute and billed per second while a sandbox runs.
//
// A sandbox's `gpu.count` must be one of the type's `allowed_counts`. The largest
// is the number of GPUs on a node of the type, so it rents the whole node; a
// smaller count, such as `1`, rents that many of the node's GPUs. Read the count
// from this list rather than hard-coding it. A sandbox's CPU, memory and disk are
// the type's per-GPU defaults × its GPU count. Requesting a type or count that
// isn't listed fails with `resources_not_allowed`.
func (r *AIService) GetSandboxGPUTypes(ctx context.Context, query AIGetSandboxGPUTypesParams, opts ...option.RequestOption) (res *AIGetSandboxGPUTypesResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "ai/sandbox-gpu-types"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Generate a summary of a file's contents.
//
// Supports the following text formats:
//
// - PDF, HTML, txt, json, csv
//
// Supports the following media formats (billed for both the transcription and
// summary):
//
// - flac, mp3, mp4, mpeg, mpga, m4a, ogg, wav, or webm
// - Up to 100 MB
func (r *AIService) Summarize(ctx context.Context, params AISummarizeParams, opts ...option.RequestOption) (res *AISummarizeResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "ai/summarize"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// A whole-number resource per GPU.
type IntRange struct {
	// Per GPU: what a sandbox of this type gets, multiplied by its GPU count.
	Default int64 `json:"default" api:"required"`
	// Equal to `default`.
	Max int64 `json:"max" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Default     respjson.Field
		Max         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r IntRange) RawJSON() string { return r.JSON.raw }
func (r *IntRange) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Metadata for a model available on Telnyx Inference. Returned by
// `GET /v2/ai/openai/models` (and the deprecated `GET /v2/ai/models`). Open-source
// models live under their Hugging Face organization (e.g. `moonshotai/Kimi-K2.6`,
// `zai-org/GLM-5.1-FP8`, `MiniMaxAI/MiniMax-M2.7`); fine-tuned models are owned by
// the Telnyx organization that trained them.
type ModelMetadata struct {
	// Model identifier. For open-source models, follows the
	// `{organization}/{model_name}` convention from Hugging Face (e.g.
	// `moonshotai/Kimi-K2.6`).
	ID string `json:"id" api:"required"`
	// Maximum total tokens (prompt + completion) supported by the model in a single
	// request.
	ContextLength int64 `json:"context_length" api:"required"`
	// Timestamp at which the model was registered on Telnyx Inference (ISO 8601).
	Created time.Time `json:"created" api:"required" format:"date-time"`
	// ISO language codes the model supports (e.g. `en`, `es`).
	Languages []string `json:"languages" api:"required"`
	// License the model is distributed under, e.g. `Apache 2.0`, `MIT`,
	// `Llama 3 Community License`.
	License string `json:"license" api:"required"`
	// Organization that originally published the model, matching the prefix of `id`
	// for open-source models.
	Organization string `json:"organization" api:"required"`
	// Owner of the model. `Telnyx` for Telnyx-hosted open-source models, the upstream
	// provider name for proxied models, or the Telnyx organization id for fine-tuned
	// models.
	OwnedBy string `json:"owned_by" api:"required"`
	// Total parameter count of the model.
	Parameters int64 `json:"parameters" api:"required"`
	// Billing tier the model belongs to. Used together with `pricing` to determine
	// cost per 1M tokens.
	//
	// Any of "small", "medium", "large", "unlisted".
	Tier ModelMetadataTier `json:"tier" api:"required"`
	// Base model the fine-tuned model was trained from. Only set for fine-tuned
	// models.
	BaseModel string `json:"base_model" api:"nullable"`
	// Whether the model is in preview. New Telnyx-hosted models launch in preview; the
	// label is removed once the model is established.
	Beta bool `json:"beta"`
	// Short, human-readable summary of what the model is best suited for.
	Description string `json:"description" api:"nullable"`
	// Whether the model can be used as a base for fine-tuning. Fine-tuning jobs are no
	// longer served by the Telnyx API.
	IsFineTunable bool `json:"is_fine_tunable"`
	// Whether the model accepts image inputs in chat completions (multimodal vision
	// support).
	IsVisionSupported bool `json:"is_vision_supported"`
	// Model-specific completion-token ceiling. For Chat Completions, this value clamps
	// explicit output limits and the 8192 default when that default applies. Models
	// excluded from the default leave an omitted or null output limit unset for the
	// serving engine, even when this metadata declares a ceiling; see
	// `ChatCompletionRequest.max_tokens` for the hosted default and exclusion lists.
	// This field does not report the effective default. `null` means no separate
	// completion ceiling is declared; input and output together must still fit
	// `context_length`.
	MaxCompletionTokens int64 `json:"max_completion_tokens" api:"nullable"`
	// Object type. Always `model`.
	Object string `json:"object"`
	// Human-readable parameter count, e.g. `1.0T`, `753.9B`, `8B`.
	ParametersStr string `json:"parameters_str" api:"nullable"`
	// Mapping of token kind to price, as strings to preserve precision. Typical keys
	// are `prompt`, `cached_prompt`, and `completion`. When pricing is available the
	// block also includes `currency` (ISO 4217 code matching the account's configured
	// billing currency) and `unit` (the denomination the prices are quoted in,
	// currently always `1M_tokens` for token-priced models).
	Pricing map[string]string `json:"pricing"`
	// Whether Telnyx currently recommends this model as the LLM powering a Telnyx AI
	// Assistant.
	RecommendedForAssistants bool `json:"recommended_for_assistants"`
	// Public region names where the model is currently deployed (e.g. `us-central-1`,
	// `eu-central-1`).
	Regions []string `json:"regions"`
	// Service tiers supported by this Telnyx-hosted model. Use one of these values as
	// `service_tier` in Chat Completions or Responses requests. This field is omitted
	// for externally hosted models.
	//
	// Any of "default", "priority", "flex".
	ServiceTiers []string `json:"service_tiers"`
	// Reasoning-effort values this reasoning model accepts on Chat Completions and
	// Responses (`reasoning.effort`). Use one of these values as `reasoning_effort`;
	// any other value is rejected with a `400` error naming the value and the
	// supported set. This field is omitted for models that do not reason.
	//
	// Any of "none", "minimal", "low", "medium", "high", "xhigh", "max".
	SupportedReasoningEfforts []string `json:"supported_reasoning_efforts"`
	// Primary task the model is intended for, e.g. `text-generation`,
	// `audio-text-to-text`, `feature-extraction` (embeddings).
	Task string `json:"task"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                        respjson.Field
		ContextLength             respjson.Field
		Created                   respjson.Field
		Languages                 respjson.Field
		License                   respjson.Field
		Organization              respjson.Field
		OwnedBy                   respjson.Field
		Parameters                respjson.Field
		Tier                      respjson.Field
		BaseModel                 respjson.Field
		Beta                      respjson.Field
		Description               respjson.Field
		IsFineTunable             respjson.Field
		IsVisionSupported         respjson.Field
		MaxCompletionTokens       respjson.Field
		Object                    respjson.Field
		ParametersStr             respjson.Field
		Pricing                   respjson.Field
		RecommendedForAssistants  respjson.Field
		Regions                   respjson.Field
		ServiceTiers              respjson.Field
		SupportedReasoningEfforts respjson.Field
		Task                      respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ModelMetadata) RawJSON() string { return r.JSON.raw }
func (r *ModelMetadata) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Billing tier the model belongs to. Used together with `pricing` to determine
// cost per 1M tokens.
type ModelMetadataTier string

const (
	ModelMetadataTierSmall    ModelMetadataTier = "small"
	ModelMetadataTierMedium   ModelMetadataTier = "medium"
	ModelMetadataTierLarge    ModelMetadataTier = "large"
	ModelMetadataTierUnlisted ModelMetadataTier = "unlisted"
)

type ModelsResponse struct {
	Data   []ModelMetadata `json:"data" api:"required"`
	Object string          `json:"object"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Object      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ModelsResponse) RawJSON() string { return r.JSON.raw }
func (r *ModelsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Pagination metadata for page-number lists (`page[number]` / `page[size]`).
type SandboxesMeta struct {
	// The page returned (1-based).
	PageNumber int64 `json:"page_number" api:"required"`
	// Items per page.
	PageSize int64 `json:"page_size" api:"required"`
	// Number of pages.
	TotalPages int64 `json:"total_pages" api:"required"`
	// Number of items across all pages.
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
func (r SandboxesMeta) RawJSON() string { return r.JSON.raw }
func (r *SandboxesMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single search result representing one chunk of a conversation history record.
// Records are split into chunks of up to 480 tokens with 64-token overlap at
// ingestion time.
type AIGetConversationHistoriesResponse struct {
	// Unique chunk identifier.
	ID string `json:"id" api:"required"`
	// Zero-based index of this chunk within the parent record.
	ChunkIndex int64 `json:"chunk_index" api:"required"`
	// Total number of chunks the parent record was split into.
	ChunkTotal int64 `json:"chunk_total" api:"required"`
	// When the record was chunked, embedded, and indexed (ISO 8601).
	IngestedAt time.Time `json:"ingested_at" api:"required" format:"date-time"`
	// Identifier of the organization that owns this record.
	OrganizationID string `json:"organization_id" api:"required"`
	// When the original record was created (ISO 8601).
	RecordCreatedAt time.Time `json:"record_created_at" api:"required" format:"date-time"`
	// Identifier of the parent record. Multiple chunks from the same record share this
	// ID.
	RecordID string `json:"record_id" api:"required"`
	// The region where this record is stored.
	//
	// Any of "USA", "DEU", "AUS", "UAE".
	Region AIGetConversationHistoriesResponseRegion `json:"region" api:"required"`
	// Cosine similarity score between the query vector and this chunk's vector. Higher
	// values indicate greater semantic relevance.
	Score float64 `json:"score" api:"required"`
	// The text content of this chunk (up to 480 tokens).
	Text string `json:"text" api:"required"`
	// Identifier of the user who owns this record.
	UserID string `json:"user_id" api:"required"`
	// Arbitrary metadata attached to the record at ingestion time. Filterable via
	// filter[field]=value query parameters.
	Metadata map[string]any `json:"metadata"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID              respjson.Field
		ChunkIndex      respjson.Field
		ChunkTotal      respjson.Field
		IngestedAt      respjson.Field
		OrganizationID  respjson.Field
		RecordCreatedAt respjson.Field
		RecordID        respjson.Field
		Region          respjson.Field
		Score           respjson.Field
		Text            respjson.Field
		UserID          respjson.Field
		Metadata        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIGetConversationHistoriesResponse) RawJSON() string { return r.JSON.raw }
func (r *AIGetConversationHistoriesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The region where this record is stored.
type AIGetConversationHistoriesResponseRegion string

const (
	AIGetConversationHistoriesResponseRegionUsa AIGetConversationHistoriesResponseRegion = "USA"
	AIGetConversationHistoriesResponseRegionDeu AIGetConversationHistoriesResponseRegion = "DEU"
	AIGetConversationHistoriesResponseRegionAus AIGetConversationHistoriesResponseRegion = "AUS"
	AIGetConversationHistoriesResponseRegionUae AIGetConversationHistoriesResponseRegion = "UAE"
)

type AIGetSandboxAccessResponse struct {
	// Whether Sandboxes is enabled for your organization.
	Data AIGetSandboxAccessResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIGetSandboxAccessResponse) RawJSON() string { return r.JSON.raw }
func (r *AIGetSandboxAccessResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether Sandboxes is enabled for your organization.
type AIGetSandboxAccessResponseData struct {
	// `true` when Sandboxes is enabled for your organization. Account verification,
	// quotas and disabling (`sandboxes_disabled`, `sandbox_creation_paused`) still
	// apply.
	Whitelisted bool `json:"whitelisted" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Whitelisted respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIGetSandboxAccessResponseData) RawJSON() string { return r.JSON.raw }
func (r *AIGetSandboxAccessResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIGetSandboxGPUTypesResponse struct {
	Data []AIGetSandboxGPUTypesResponseData `json:"data" api:"required"`
	// Pagination metadata for page-number lists (`page[number]` / `page[size]`).
	Meta SandboxesMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIGetSandboxGPUTypesResponse) RawJSON() string { return r.JSON.raw }
func (r *AIGetSandboxGPUTypesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A GPU type you can rent; only types you can rent now are listed.
type AIGetSandboxGPUTypesResponseData struct {
	// The GPU counts that can be requested as `gpu.count`, in ascending order. The
	// largest is the number of GPUs on a node of this type, so it rents the whole
	// node. Read `gpu.count` from this list rather than hard-coding it.
	AllowedCounts []int64 `json:"allowed_counts" api:"required"`
	// CPU cores per GPU: a sandbox of this type gets `default` × its GPU count.
	CPU AIGetSandboxGPUTypesResponseDataCPU `json:"cpu" api:"required"`
	// Size in GiB of `/data`, the sandbox's own disk, per GPU: a sandbox of this type
	// gets `default` × its GPU count.
	DiskGib IntRange `json:"disk_gib" api:"required"`
	// Memory in MiB per GPU: a sandbox of this type gets `default` × its GPU count.
	MemoryMib IntRange `json:"memory_mib" api:"required"`
	// Your organization's current price for this type, billed per second while a
	// sandbox runs. A sandbox costs `amount` × `gpu.count` per minute. Prices can
	// change, and a change applies to running sandboxes too. `null` when the price
	// isn't available right now; it doesn't mean the type is free.
	Prices []AIGetSandboxGPUTypesResponseDataPrice `json:"prices" api:"required"`
	// Limit in GiB of the root filesystem: the image plus everything written outside
	// `/data`. It's for the whole sandbox, whatever its GPU count. Going past it ends
	// the sandbox with `disk_limit_exceeded`.
	RootDiskGib int64 `json:"root_disk_gib" api:"required"`
	// GPU type, e.g. `B300`. Pass it as `gpu.type`.
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AllowedCounts respjson.Field
		CPU           respjson.Field
		DiskGib       respjson.Field
		MemoryMib     respjson.Field
		Prices        respjson.Field
		RootDiskGib   respjson.Field
		Type          respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIGetSandboxGPUTypesResponseData) RawJSON() string { return r.JSON.raw }
func (r *AIGetSandboxGPUTypesResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CPU cores per GPU: a sandbox of this type gets `default` × its GPU count.
type AIGetSandboxGPUTypesResponseDataCPU struct {
	// Per GPU: what a sandbox of this type gets, multiplied by its GPU count.
	Default float64 `json:"default" api:"required"`
	// Equal to `default`.
	Max float64 `json:"max" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Default     respjson.Field
		Max         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIGetSandboxGPUTypesResponseDataCPU) RawJSON() string { return r.JSON.raw }
func (r *AIGetSandboxGPUTypesResponseDataCPU) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What one unit of a type costs.
type AIGetSandboxGPUTypesResponseDataPrice struct {
	// Price per unit, as a decimal string.
	Amount string `json:"amount" api:"required"`
	// ISO 4217 currency code, e.g. `USD`.
	Currency string `json:"currency" api:"required"`
	// Billing code the type is charged under, e.g. `SANDBOXES-B300-USA`.
	SKU string `json:"sku" api:"required"`
	// What `amount` pays for: `gpu-minute`, one GPU for one minute.
	Unit string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		SKU         respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AIGetSandboxGPUTypesResponseDataPrice) RawJSON() string { return r.JSON.raw }
func (r *AIGetSandboxGPUTypesResponseDataPrice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISummarizeResponse struct {
	Data AISummarizeResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISummarizeResponse) RawJSON() string { return r.JSON.raw }
func (r *AISummarizeResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISummarizeResponseData struct {
	Summary string `json:"summary" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Summary     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISummarizeResponseData) RawJSON() string { return r.JSON.raw }
func (r *AISummarizeResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AIGetConversationHistoriesParams struct {
	// Natural language search query. The text is embedded into a 1024-dimensional
	// vector and compared against indexed record chunks using semantic similarity.
	Q string `query:"q" api:"required" json:"-"`
	// Only include records ingested (chunked, embedded, and indexed) on or after this
	// ISO 8601 timestamp.
	FilterIngestedAtGte param.Opt[time.Time] `query:"filter[ingested_at][gte],omitzero" format:"date-time" json:"-"`
	// Only include records ingested (chunked, embedded, and indexed) on or before this
	// ISO 8601 timestamp.
	FilterIngestedAtLte param.Opt[time.Time] `query:"filter[ingested_at][lte],omitzero" format:"date-time" json:"-"`
	// Only include records whose original creation time is on or after this ISO 8601
	// timestamp.
	FilterRecordCreatedAtGte param.Opt[time.Time] `query:"filter[record_created_at][gte],omitzero" format:"date-time" json:"-"`
	// Only include records whose original creation time is on or before this ISO 8601
	// timestamp.
	FilterRecordCreatedAtLte param.Opt[time.Time] `query:"filter[record_created_at][lte],omitzero" format:"date-time" json:"-"`
	// Filter to chunks belonging to a specific parent record (exact match).
	FilterRecordID param.Opt[string] `query:"filter[record_id],omitzero" json:"-"`
	// Filter by the region stored on the record. Comma-separated to match multiple
	// regions (USA, DEU, AUS, UAE). Distinct from the `region` parameter, which
	// selects which cluster(s) are queried.
	FilterRegionIn param.Opt[string] `query:"filter[region][in],omitzero" json:"-"`
	// Filter by retention policy (exact match). Filter-only: not returned in the
	// response body.
	FilterRetention param.Opt[string] `query:"filter[retention],omitzero" json:"-"`
	// Filter to records owned by a specific user (exact match).
	FilterUserID param.Opt[string] `query:"filter[user_id],omitzero" json:"-"`
	// Minimum cosine similarity score threshold (0.0 to 1.0). Results below this
	// threshold are excluded.
	MinScore param.Opt[float64] `query:"min_score,omitzero" json:"-"`
	// Page number to return (1-based). Defaults to 1.
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of results per page. Defaults to 20, maximum 100.
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// Restrict search to a specific region. When omitted, all regions are queried in
	// parallel (fan-out) and results are merged by similarity score.
	//
	// Any of "USA", "DEU", "AUS", "UAE".
	Region AIGetConversationHistoriesParamsRegion `query:"region,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIGetConversationHistoriesParams]'s query parameters as
// `url.Values`.
func (r AIGetConversationHistoriesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Restrict search to a specific region. When omitted, all regions are queried in
// parallel (fan-out) and results are merged by similarity score.
type AIGetConversationHistoriesParamsRegion string

const (
	AIGetConversationHistoriesParamsRegionUsa AIGetConversationHistoriesParamsRegion = "USA"
	AIGetConversationHistoriesParamsRegionDeu AIGetConversationHistoriesParamsRegion = "DEU"
	AIGetConversationHistoriesParamsRegionAus AIGetConversationHistoriesParamsRegion = "AUS"
	AIGetConversationHistoriesParamsRegionUae AIGetConversationHistoriesParamsRegion = "UAE"
)

type AIGetSandboxGPUTypesParams struct {
	// Page number (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page (max 100).
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AIGetSandboxGPUTypesParams]'s query parameters as
// `url.Values`.
func (r AIGetSandboxGPUTypesParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISummarizeParams struct {
	// The name of the bucket that contains the file to be summarized.
	Bucket string `json:"bucket" api:"required"`
	// The name of the file to be summarized.
	Filename string `json:"filename" api:"required"`
	// A system prompt to guide the summary generation.
	SystemPrompt   param.Opt[string] `json:"system_prompt,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}

func (r AISummarizeParams) MarshalJSON() (data []byte, err error) {
	type shadow AISummarizeParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AISummarizeParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
