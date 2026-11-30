// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package constant

import (
	shimjson "github.com/team-telnyx/telnyx-go/v4/internal/encoding/json"
)

type Constant[T any] interface {
	Default() T
}

// ValueOf gives the default value of a constant from its type. It's helpful when
// constructing constants as variants in a one-of. Note that empty structs are
// marshalled by default. Usage: constant.ValueOf[constant.Foo]()
func ValueOf[T Constant[T]]() T {
	var t T
	return t.Default()
}

type Android string                // Always "android"
type Arithmetic string             // Always "arithmetic"
type Assistant string              // Always "assistant"
type AwsSigv4 string               // Always "aws_sigv4"
type Batch string                  // Always "batch"
type Bearer string                 // Always "bearer"
type BoolLiteral string            // Always "bool_literal"
type BoolOp string                 // Always "bool_op"
type Choice string                 // Always "choice"
type Click string                  // Always "click"
type ClientSideTool string         // Always "client_side_tool"
type Comparative string            // Always "comparative"
type Comparison string             // Always "comparison"
type Custom string                 // Always "custom"
type DeepgramFlux string           // Always "deepgram/flux"
type DeepgramFluxMulti string      // Always "deepgram/flux-multi"
type DeepgramNova3Medical string   // Always "deepgram/nova-3-medical"
type Default string                // Always "default"
type DomStable string              // Always "dom_stable"
type Ein string                    // Always "EIN"
type Expression string             // Always "expression"
type Fill string                   // Always "fill"
type Function string               // Always "function"
type Gap string                    // Always "gap"
type GuardrailEvent string         // Always "guardrail_event"
type GuardrailEvaluation string    // Always "guardrail.evaluation"
type Handoff string                // Always "handoff"
type Hangup string                 // Always "hangup"
type InferenceRequest string       // Always "inference.request"
type Invite string                 // Always "invite"
type Ios string                    // Always "ios"
type Jpeg string                   // Always "jpeg"
type JsonObject string             // Always "json_object"
type JsonSchema string             // Always "json_schema"
type Line string                   // Always "line"
type Litellm string                // Always "litellm"
type Llm string                    // Always "llm"
type MediaName string              // Always "media_name"
type MediaURL string               // Always "media_url"
type Navigate string               // Always "navigate"
type Node string                   // Always "node"
type None string                   // Always "none"
type Noul string                   // Always "noul"
type NumberLiteral string          // Always "number_literal"
type OAuthClientCredentials string // Always "oauth_client_credentials"
type Observe string                // Always "observe"
type Pay string                    // Always "pay"
type PendingOAuth string           // Always "pending_oauth"
type PredefinedMedia string        // Always "predefined_media"
type Press string                  // Always "press"
type ProviderRecordingMedia string // Always "provider_recording_media"
type Ref string                    // Always "ref"
type Refer string                  // Always "refer"
type RequestResponseDelayed string // Always "request_response_delayed"
type RequestStart string           // Always "request_start"
type Retention string              // Always "retention"
type Retrieval string              // Always "retrieval"
type Score string                  // Always "score"
type Screenshot string             // Always "screenshot"
type Scroll string                 // Always "scroll"
type Select string                 // Always "select"
type SendDtmf string               // Always "send_dtmf"
type SendMessage string            // Always "send_message"
type Simple string                 // Always "simple"
type SkipTurn string               // Always "skip_turn"
type StockSymbol string            // Always "STOCK_SYMBOL"
type StringLiteral string          // Always "string_literal"
type Telnyx string                 // Always "telnyx"
type Text string                   // Always "text"
type TokenGroup string             // Always "token_group"
type TokenKey string               // Always "token_key"
type Transfer string               // Always "transfer"
type UpdateDynamicVariables string // Always "update_dynamic_variables"
type URLPattern string             // Always "url_pattern"
type Variable string               // Always "variable"
type Video string                  // Always "video"
type Vision string                 // Always "vision"
type WaitFor string                // Always "wait_for"

func (c Android) Default() Android                               { return "android" }
func (c Arithmetic) Default() Arithmetic                         { return "arithmetic" }
func (c Assistant) Default() Assistant                           { return "assistant" }
func (c AwsSigv4) Default() AwsSigv4                             { return "aws_sigv4" }
func (c Batch) Default() Batch                                   { return "batch" }
func (c Bearer) Default() Bearer                                 { return "bearer" }
func (c BoolLiteral) Default() BoolLiteral                       { return "bool_literal" }
func (c BoolOp) Default() BoolOp                                 { return "bool_op" }
func (c Choice) Default() Choice                                 { return "choice" }
func (c Click) Default() Click                                   { return "click" }
func (c ClientSideTool) Default() ClientSideTool                 { return "client_side_tool" }
func (c Comparative) Default() Comparative                       { return "comparative" }
func (c Comparison) Default() Comparison                         { return "comparison" }
func (c Custom) Default() Custom                                 { return "custom" }
func (c DeepgramFlux) Default() DeepgramFlux                     { return "deepgram/flux" }
func (c DeepgramFluxMulti) Default() DeepgramFluxMulti           { return "deepgram/flux-multi" }
func (c DeepgramNova3Medical) Default() DeepgramNova3Medical     { return "deepgram/nova-3-medical" }
func (c Default) Default() Default                               { return "default" }
func (c DomStable) Default() DomStable                           { return "dom_stable" }
func (c Ein) Default() Ein                                       { return "EIN" }
func (c Expression) Default() Expression                         { return "expression" }
func (c Fill) Default() Fill                                     { return "fill" }
func (c Function) Default() Function                             { return "function" }
func (c Gap) Default() Gap                                       { return "gap" }
func (c GuardrailEvent) Default() GuardrailEvent                 { return "guardrail_event" }
func (c GuardrailEvaluation) Default() GuardrailEvaluation       { return "guardrail.evaluation" }
func (c Handoff) Default() Handoff                               { return "handoff" }
func (c Hangup) Default() Hangup                                 { return "hangup" }
func (c InferenceRequest) Default() InferenceRequest             { return "inference.request" }
func (c Invite) Default() Invite                                 { return "invite" }
func (c Ios) Default() Ios                                       { return "ios" }
func (c Jpeg) Default() Jpeg                                     { return "jpeg" }
func (c JsonObject) Default() JsonObject                         { return "json_object" }
func (c JsonSchema) Default() JsonSchema                         { return "json_schema" }
func (c Line) Default() Line                                     { return "line" }
func (c Litellm) Default() Litellm                               { return "litellm" }
func (c Llm) Default() Llm                                       { return "llm" }
func (c MediaName) Default() MediaName                           { return "media_name" }
func (c MediaURL) Default() MediaURL                             { return "media_url" }
func (c Navigate) Default() Navigate                             { return "navigate" }
func (c Node) Default() Node                                     { return "node" }
func (c None) Default() None                                     { return "none" }
func (c Noul) Default() Noul                                     { return "noul" }
func (c NumberLiteral) Default() NumberLiteral                   { return "number_literal" }
func (c OAuthClientCredentials) Default() OAuthClientCredentials { return "oauth_client_credentials" }
func (c Observe) Default() Observe                               { return "observe" }
func (c Pay) Default() Pay                                       { return "pay" }
func (c PendingOAuth) Default() PendingOAuth                     { return "pending_oauth" }
func (c PredefinedMedia) Default() PredefinedMedia               { return "predefined_media" }
func (c Press) Default() Press                                   { return "press" }
func (c ProviderRecordingMedia) Default() ProviderRecordingMedia { return "provider_recording_media" }
func (c Ref) Default() Ref                                       { return "ref" }
func (c Refer) Default() Refer                                   { return "refer" }
func (c RequestResponseDelayed) Default() RequestResponseDelayed { return "request_response_delayed" }
func (c RequestStart) Default() RequestStart                     { return "request_start" }
func (c Retention) Default() Retention                           { return "retention" }
func (c Retrieval) Default() Retrieval                           { return "retrieval" }
func (c Score) Default() Score                                   { return "score" }
func (c Screenshot) Default() Screenshot                         { return "screenshot" }
func (c Scroll) Default() Scroll                                 { return "scroll" }
func (c Select) Default() Select                                 { return "select" }
func (c SendDtmf) Default() SendDtmf                             { return "send_dtmf" }
func (c SendMessage) Default() SendMessage                       { return "send_message" }
func (c Simple) Default() Simple                                 { return "simple" }
func (c SkipTurn) Default() SkipTurn                             { return "skip_turn" }
func (c StockSymbol) Default() StockSymbol                       { return "STOCK_SYMBOL" }
func (c StringLiteral) Default() StringLiteral                   { return "string_literal" }
func (c Telnyx) Default() Telnyx                                 { return "telnyx" }
func (c Text) Default() Text                                     { return "text" }
func (c TokenGroup) Default() TokenGroup                         { return "token_group" }
func (c TokenKey) Default() TokenKey                             { return "token_key" }
func (c Transfer) Default() Transfer                             { return "transfer" }
func (c UpdateDynamicVariables) Default() UpdateDynamicVariables { return "update_dynamic_variables" }
func (c URLPattern) Default() URLPattern                         { return "url_pattern" }
func (c Variable) Default() Variable                             { return "variable" }
func (c Video) Default() Video                                   { return "video" }
func (c Vision) Default() Vision                                 { return "vision" }
func (c WaitFor) Default() WaitFor                               { return "wait_for" }

func (c Android) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c Arithmetic) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c Assistant) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c AwsSigv4) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c Batch) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c Bearer) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c BoolLiteral) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c BoolOp) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c Choice) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c Click) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c ClientSideTool) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c Comparative) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c Comparison) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c Custom) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c DeepgramFlux) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c DeepgramFluxMulti) MarshalJSON() ([]byte, error)      { return marshalString(c) }
func (c DeepgramNova3Medical) MarshalJSON() ([]byte, error)   { return marshalString(c) }
func (c Default) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c DomStable) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c Ein) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Expression) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c Fill) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c Function) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c Gap) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c GuardrailEvent) MarshalJSON() ([]byte, error)         { return marshalString(c) }
func (c GuardrailEvaluation) MarshalJSON() ([]byte, error)    { return marshalString(c) }
func (c Handoff) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c Hangup) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c InferenceRequest) MarshalJSON() ([]byte, error)       { return marshalString(c) }
func (c Invite) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c Ios) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Jpeg) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c JsonObject) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c JsonSchema) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c Line) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c Litellm) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c Llm) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c MediaName) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c MediaURL) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c Navigate) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c Node) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c None) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c Noul) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c NumberLiteral) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c OAuthClientCredentials) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Observe) MarshalJSON() ([]byte, error)                { return marshalString(c) }
func (c Pay) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c PendingOAuth) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c PredefinedMedia) MarshalJSON() ([]byte, error)        { return marshalString(c) }
func (c Press) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c ProviderRecordingMedia) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c Ref) MarshalJSON() ([]byte, error)                    { return marshalString(c) }
func (c Refer) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c RequestResponseDelayed) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c RequestStart) MarshalJSON() ([]byte, error)           { return marshalString(c) }
func (c Retention) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c Retrieval) MarshalJSON() ([]byte, error)              { return marshalString(c) }
func (c Score) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c Screenshot) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c Scroll) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c Select) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c SendDtmf) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c SendMessage) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c Simple) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c SkipTurn) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c StockSymbol) MarshalJSON() ([]byte, error)            { return marshalString(c) }
func (c StringLiteral) MarshalJSON() ([]byte, error)          { return marshalString(c) }
func (c Telnyx) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c Text) MarshalJSON() ([]byte, error)                   { return marshalString(c) }
func (c TokenGroup) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c TokenKey) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c Transfer) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c UpdateDynamicVariables) MarshalJSON() ([]byte, error) { return marshalString(c) }
func (c URLPattern) MarshalJSON() ([]byte, error)             { return marshalString(c) }
func (c Variable) MarshalJSON() ([]byte, error)               { return marshalString(c) }
func (c Video) MarshalJSON() ([]byte, error)                  { return marshalString(c) }
func (c Vision) MarshalJSON() ([]byte, error)                 { return marshalString(c) }
func (c WaitFor) MarshalJSON() ([]byte, error)                { return marshalString(c) }

type constant[T any] interface {
	Constant[T]
	*T
}

func marshalString[T ~string, PT constant[T]](v T) ([]byte, error) {
	var zero T
	if v == zero {
		v = PT(&v).Default()
	}
	return shimjson.Marshal(string(v))
}
