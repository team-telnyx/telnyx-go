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
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
	"github.com/team-telnyx/telnyx-go/v4/shared/constant"
	"github.com/tidwall/gjson"
)

// AISandboxService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAISandboxService] method instead.
type AISandboxService struct {
	Options []option.RequestOption
	// Run commands in a running sandbox.
	Execs AISandboxExecService
	// Read, write, list and delete files inside a running sandbox.
	Files AISandboxFileService
	// Create, find, wait for, tag and terminate sandboxes, and close the main
	// process's stdin.
	Stdin AISandboxStdinService
}

// NewAISandboxService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAISandboxService(opts ...option.RequestOption) (r AISandboxService) {
	r = AISandboxService{}
	r.Options = opts
	r.Execs = NewAISandboxExecService(opts...)
	r.Files = NewAISandboxFileService(opts...)
	r.Stdin = NewAISandboxStdinService(opts...)
	return
}

// Creates a sandbox and returns it at once in state `queued`. It then starts in
// the background (`queued` → `preparing`, when its GPUs need preparing →
// `scheduled` → `starting` → `running`); follow it with
// `GET /ai/sandboxes/{sandbox_id}`, or wait for it to end with
// `GET /ai/sandboxes/{sandbox_id}/wait`.
//
// Set `gpu` to a type and a count from its `allowed_counts`, as listed by
// `GET /ai/sandbox-gpu-types`: from one GPU up to the type's largest count, which
// is a whole GPU node. The sandbox's CPU, memory and disk are the type's per-GPU
// sizes × the count.
//
// Defaults: `timeout` 300 s (send `null` for no limit), `queue_timeout` 600 s,
// network mode `public`.
//
// When there's no capacity, the sandbox waits in the queue for up to
// `queue_timeout`; queued and preparing time isn't billed. A create that would
// take your organization over its GPU limit for the type fails at once with
// `quota_exceeded`; contact support to raise the limit.
//
// Each identifier in `secrets` names one of your organization's integration
// secrets and becomes an environment variable named by the identifier in upper
// case (`hf_token` → `HF_TOKEN`), holding the secret's value when the sandbox
// starts. Only `bearer` secrets whose identifiers are lowercase letters, digits
// and `_` (not starting with a digit) can be named; anything else fails at once
// with `invalid_env` or `unknown_secret`. A secret deleted before the sandbox
// starts ends it with `secret_not_found`.
//
// Send an `Idempotency-Key`: if the response is lost, a retry with the same key
// returns the same sandbox instead of starting (and billing) a second one.
func (r *AISandboxService) New(ctx context.Context, params AISandboxNewParams, opts ...option.RequestOption) (res *SandboxRespData, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	path := "ai/sandboxes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns one sandbox: its `state`, `termination_reason`, `exit_code` and `ready`,
// what was requested, and what was resolved. Poll it to follow a sandbox starting
// up (`state: running`, `ready: true`).
//
// Terminated sandboxes stay readable for at least 30 days.
func (r *AISandboxService) Get(ctx context.Context, sandboxID string, opts ...option.RequestOption) (res *SandboxRespData, err error) {
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Replaces the sandbox's whole tag set; `{}` clears it. Tags are the only thing
// you can change after create; any other field is rejected. Works on terminated
// sandboxes too.
func (r *AISandboxService) Update(ctx context.Context, sandboxID string, params AISandboxUpdateParams, opts ...option.RequestOption) (res *SandboxRespData, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Lists your organization's sandboxes, newest first. Without `state`, only
// non-terminated sandboxes are listed; add `state=terminated` for finished ones.
// Filter by exact `name`, or by tags with `tag[<key>]=<value>`; every given tag
// must match.
//
// Terminated sandboxes stay readable for at least 30 days.
func (r *AISandboxService) List(ctx context.Context, query AISandboxListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[Sandbox], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "ai/sandboxes"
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

// Lists your organization's sandboxes, newest first. Without `state`, only
// non-terminated sandboxes are listed; add `state=terminated` for finished ones.
// Filter by exact `name`, or by tags with `tag[<key>]=<value>`; every given tag
// must match.
//
// Terminated sandboxes stay readable for at least 30 days.
func (r *AISandboxService) ListAutoPaging(ctx context.Context, query AISandboxListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[Sandbox] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, query, opts...))
}

// The output (stdout and stderr) of the sandbox's main process. Exec output isn't
// included; read it through the exec attach WebSocket.
//
//   - **`follow=false` (default):** one page of stored output as JSON, in order.
//     Paging uses a cursor, not page numbers, because the log keeps growing: pass
//     `meta.next_page_after` as `page[after]` for the next page.
//     `meta.next_page_after` is `null` once you've reached the end of what's stored
//     so far; keep your last position to poll a running sandbox.
//   - **`follow=true`:** a Server-Sent Events stream (`text/event-stream`): the
//     output stored so far, then new output a few seconds after the sandbox prints
//     it. Every `log` and `gap` event's `id` is a position: after a cut connection
//     (e.g. the edge proxy's ~600 s connection limit), reconnect with
//     `Last-Event-ID` (or `page[after]`) to continue without gaps or duplicates. A
//     heartbeat comment arrives every 30 s. Once the sandbox has ended and every
//     stored line was sent, an `end` event says how its log ended: `complete`,
//     `incomplete` (with `reason`), or `settling` (a later read may return more);
//     then the stream closes. A sandbox that hasn't ended, queued ones included,
//     never gets `end`.
//
// Every line names its stream, and `stream=stdout|stderr` keeps only that stream's
// lines (and the gaps that touch it), with either value of `follow`. Lines are in
// the order they were stored, which closely follows the order the sandbox printed
// them (lines a few seconds apart can interleave); each carries the time it was
// written, to the nanosecond. Lines are cut at 256 KiB, and bytes that weren't
// valid UTF-8 appear as U+FFFD.
//
// Output that isn't available is shown in place as a `gap` entry, never skipped,
// with its reason: `expired` (past its retention, or removed or changed in your
// bucket), `log_bucket_unavailable` (your bucket couldn't be written) or
// `size_cap_reached`. A position that isn't one this API returned is a `422`.
//
// The logs are stored in your own Cloud Storage bucket (the sandbox's
// `log_bucket`), where you can also read them with any S3 tool: under
// `sandboxes/{sandbox_id}/`, zstd-compressed NDJSON objects, one record per line,
// `{"ts": …, "stream": "stdout"|"stderr", "line": …}`: chunk objects
// (`chunks/<sha256>.ndjson.zst`) while the sandbox runs, then the whole log as
// `logs-<id>-<nnnn>.ndjson.zst`.
func (r *AISandboxService) GetLogs(ctx context.Context, sandboxID string, params AISandboxGetLogsParams, opts ...option.RequestOption) (res *AISandboxGetLogsResponse, err error) {
	if !param.IsOmitted(params.LastEventID) {
		opts = append(opts, option.WithHeader("Last-Event-ID", fmt.Sprintf("%v", params.LastEventID.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/logs", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// The latest values plus a per-minute series for a time range: CPU, memory, disk,
// network, and each GPU's utilization and memory. The range defaults to the last
// 60 minutes of the sandbox's life (up to now, or to its end) and spans at most 24
// h; the series has one point per 60 s, is empty where nothing is stored, and is
// kept 30 days.
//
// CPU, network and disk are measured on the host, outside the sandbox; disk is the
// bytes used on `/data`, the sandbox's disk, refreshed every one to two minutes,
// and doesn't include the root filesystem. Memory and GPU numbers are reported
// from inside the sandbox. Memory, disk and GPU numbers are for display only. GPU
// numbers are read inside the sandbox with `nvidia-smi` about every 15 s, so they
// need an image with glibc. A sandbox's last few seconds, and a sandbox that lives
// less than about 15 s, may not be measured.
func (r *AISandboxService) GetMetrics(ctx context.Context, sandboxID string, query AISandboxGetMetricsParams, opts ...option.RequestOption) (res *AISandboxGetMetricsResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/metrics", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Long-poll: returns as soon as the sandbox is `terminated`, or after at most 10
// s, whichever comes first, always with `200` and the sandbox as it is then. If
// `state` isn't `terminated` yet, call again. This is how you wait for a
// long-running sandbox without holding one connection open.
func (r *AISandboxService) GetWait(ctx context.Context, sandboxID string, query AISandboxGetWaitParams, opts ...option.RequestOption) (res *SandboxRespData, err error) {
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/wait", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Stops the sandbox. A queued or preparing sandbox is cancelled at once. A sandbox
// that has been placed is stopped asynchronously: its processes get `SIGTERM`,
// then `SIGKILL` if they're still running after a grace period, and it reaches
// `terminated` with `termination_reason: terminated_by_user` and the main
// process's `exit_code` if it ran. The response shows the sandbox as it is now;
// use `GET /ai/sandboxes/{sandbox_id}/wait` to see it end.
//
// If the sandbox already ended on its own, its own reason stays. Terminating a
// terminated sandbox succeeds and changes nothing.
func (r *AISandboxService) Terminate(ctx context.Context, sandboxID string, body AISandboxTerminateParams, opts ...option.RequestOption) (res *SandboxRespData, err error) {
	if !param.IsOmitted(body.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", body.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/terminate", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// The GPU type and count to rent. Only types listed by `GET /ai/sandbox-gpu-types`
// are accepted, with a count from their `allowed_counts`; anything else fails with
// `resources_not_allowed`. The type's largest count is a whole node of that type.
type GPUSpec struct {
	// A count from the type's `allowed_counts`: from one GPU up to the node's GPU
	// count, which rents the whole node.
	Count int64 `json:"count" api:"required"`
	// GPU type, e.g. `B300`.
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Count       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r GPUSpec) RawJSON() string { return r.JSON.raw }
func (r *GPUSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this GPUSpec to a GPUSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// GPUSpecParam.Overrides()
func (r GPUSpec) ToParam() GPUSpecParam {
	return param.Override[GPUSpecParam](json.RawMessage(r.RawJSON()))
}

// The GPU type and count to rent. Only types listed by `GET /ai/sandbox-gpu-types`
// are accepted, with a count from their `allowed_counts`; anything else fails with
// `resources_not_allowed`. The type's largest count is a whole node of that type.
//
// The properties Count, Type are required.
type GPUSpecParam struct {
	// A count from the type's `allowed_counts`: from one GPU up to the node's GPU
	// count, which rents the whole node.
	Count int64 `json:"count" api:"required"`
	// GPU type, e.g. `B300`.
	Type string `json:"type" api:"required"`
	paramObj
}

func (r GPUSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow GPUSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *GPUSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The container image to run. The image must be publicly pullable and have a
// `linux/amd64` variant.
type ImageSpec struct {
	// Image reference, e.g. `ghcr.io/acme/trainer:1.4`. The image must be publicly
	// pullable and have a `linux/amd64` variant. The registry must be a public DNS
	// name; IP literals, `localhost`, single-label hosts and internal registries fail
	// with `registry_not_allowed`.
	Ref string `json:"ref" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ref         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ImageSpec) RawJSON() string { return r.JSON.raw }
func (r *ImageSpec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ImageSpec to a ImageSpecParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ImageSpecParam.Overrides()
func (r ImageSpec) ToParam() ImageSpecParam {
	return param.Override[ImageSpecParam](json.RawMessage(r.RawJSON()))
}

// The container image to run. The image must be publicly pullable and have a
// `linux/amd64` variant.
//
// The property Ref is required.
type ImageSpecParam struct {
	// Image reference, e.g. `ghcr.io/acme/trainer:1.4`. The image must be publicly
	// pullable and have a `linux/amd64` variant. The registry must be a public DNS
	// name; IP literals, `localhost`, single-label hosts and internal registries fail
	// with `registry_not_allowed`.
	Ref string `json:"ref" api:"required"`
	paramObj
}

func (r ImageSpecParam) MarshalJSON() (data []byte, err error) {
	type shadow ImageSpecParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ImageSpecParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Which output stream a line came from.
type LogStream string

const (
	LogStreamStdout LogStream = "stdout"
	LogStreamStderr LogStream = "stderr"
)

// ReadinessProbeUnion contains all possible properties and values from
// [ReadinessProbeTcpPortProbe], [ReadinessProbeExecProbe].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type ReadinessProbeUnion struct {
	// This field is a union of [int64], [any]
	TcpPort ReadinessProbeUnionTcpPort `json:"tcp_port"`
	// This field is a union of [any], [[]string]
	Exec ReadinessProbeUnionExec `json:"exec"`
	JSON struct {
		TcpPort respjson.Field
		Exec    respjson.Field
		raw     string
	} `json:"-"`
}

func (u ReadinessProbeUnion) AsTcpPortProbe() (v ReadinessProbeTcpPortProbe) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u ReadinessProbeUnion) AsExecProbe() (v ReadinessProbeExecProbe) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u ReadinessProbeUnion) RawJSON() string { return u.JSON.raw }

func (r *ReadinessProbeUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ReadinessProbeUnionTcpPort is an implicit subunion of [ReadinessProbeUnion].
// ReadinessProbeUnionTcpPort provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [ReadinessProbeUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfInt OfReadinessProbeExecProbeTcpPort]
type ReadinessProbeUnionTcpPort struct {
	// This field will be present if the value is a [int64] instead of an object.
	OfInt int64 `json:",inline"`
	// This field will be present if the value is a [any] instead of an object.
	OfReadinessProbeExecProbeTcpPort any `json:",inline"`
	JSON                             struct {
		OfInt                            respjson.Field
		OfReadinessProbeExecProbeTcpPort respjson.Field
		raw                              string
	} `json:"-"`
}

func (r *ReadinessProbeUnionTcpPort) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ReadinessProbeUnionExec is an implicit subunion of [ReadinessProbeUnion].
// ReadinessProbeUnionExec provides convenient access to the sub-properties of the
// union.
//
// For type safety it is recommended to directly use a variant of the
// [ReadinessProbeUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfReadinessProbeTcpPortProbeExec OfStringArray]
type ReadinessProbeUnionExec struct {
	// This field will be present if the value is a [any] instead of an object.
	OfReadinessProbeTcpPortProbeExec any `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfReadinessProbeTcpPortProbeExec respjson.Field
		OfStringArray                    respjson.Field
		raw                              string
	} `json:"-"`
}

func (r *ReadinessProbeUnionExec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this ReadinessProbeUnion to a ReadinessProbeUnionParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// ReadinessProbeUnionParam.Overrides()
func (r ReadinessProbeUnion) ToParam() ReadinessProbeUnionParam {
	return param.Override[ReadinessProbeUnionParam](json.RawMessage(r.RawJSON()))
}

type ReadinessProbeTcpPortProbe struct {
	// Ready once this port accepts connections inside the sandbox.
	TcpPort int64 `json:"tcp_port" api:"required"`
	// Not set for a TCP port probe.
	Exec any `json:"exec" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		TcpPort     respjson.Field
		Exec        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReadinessProbeTcpPortProbe) RawJSON() string { return r.JSON.raw }
func (r *ReadinessProbeTcpPortProbe) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ReadinessProbeExecProbe struct {
	// Ready once this command (argv) exits with 0.
	Exec []string `json:"exec" api:"required"`
	// Not set for an exec probe.
	TcpPort any `json:"tcp_port" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Exec        respjson.Field
		TcpPort     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ReadinessProbeExecProbe) RawJSON() string { return r.JSON.raw }
func (r *ReadinessProbeExecProbe) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func ReadinessProbeParamOfTcpPortProbe(tcpPort int64) ReadinessProbeUnionParam {
	var variant ReadinessProbeTcpPortProbeParam
	variant.TcpPort = tcpPort
	return ReadinessProbeUnionParam{OfTcpPortProbe: &variant}
}

func ReadinessProbeParamOfExecProbe(exec []string) ReadinessProbeUnionParam {
	var variant ReadinessProbeExecProbeParam
	variant.Exec = exec
	return ReadinessProbeUnionParam{OfExecProbe: &variant}
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ReadinessProbeUnionParam struct {
	OfTcpPortProbe *ReadinessProbeTcpPortProbeParam `json:",omitzero,inline"`
	OfExecProbe    *ReadinessProbeExecProbeParam    `json:",omitzero,inline"`
	paramUnion
}

func (u ReadinessProbeUnionParam) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfTcpPortProbe, u.OfExecProbe)
}
func (u *ReadinessProbeUnionParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

func (u *ReadinessProbeUnionParam) asAny() any {
	if !param.IsOmitted(u.OfTcpPortProbe) {
		return u.OfTcpPortProbe
	} else if !param.IsOmitted(u.OfExecProbe) {
		return u.OfExecProbe
	}
	return nil
}

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u ReadinessProbeUnionParam) GetTcpPort() (res readinessProbeUnionParamTcpPort) {
	if vt := u.OfTcpPortProbe; vt != nil {
		res.any = &vt.TcpPort
	} else if vt := u.OfExecProbe; vt != nil {
		res.any = &vt.TcpPort
	}
	return
}

// Can have the runtime types [*int64], [*any]
type readinessProbeUnionParamTcpPort struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *int64:
//	case *any:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u readinessProbeUnionParamTcpPort) AsAny() any { return u.any }

// Returns a subunion which exports methods to access subproperties
//
// Or use AsAny() to get the underlying value
func (u ReadinessProbeUnionParam) GetExec() (res readinessProbeUnionParamExec) {
	if vt := u.OfTcpPortProbe; vt != nil {
		res.any = &vt.Exec
	} else if vt := u.OfExecProbe; vt != nil {
		res.any = &vt.Exec
	}
	return
}

// Can have the runtime types [*any], [\*[]string]
type readinessProbeUnionParamExec struct{ any }

// Use the following switch statement to get the type of the union:
//
//	switch u.AsAny().(type) {
//	case *any:
//	case *[]string:
//	default:
//	    fmt.Errorf("not present")
//	}
func (u readinessProbeUnionParamExec) AsAny() any { return u.any }

func init() {
	apijson.RegisterUnion[ReadinessProbeUnionParam](
		"",
		apijson.Variant[ReadinessProbeTcpPortProbeParam](gjson.JSON),
		apijson.Variant[ReadinessProbeExecProbeParam](gjson.JSON),
	)
}

// The property TcpPort is required.
type ReadinessProbeTcpPortProbeParam struct {
	// Ready once this port accepts connections inside the sandbox.
	TcpPort int64 `json:"tcp_port" api:"required"`
	// Not set for a TCP port probe.
	Exec any `json:"exec"`
	paramObj
}

func (r ReadinessProbeTcpPortProbeParam) MarshalJSON() (data []byte, err error) {
	type shadow ReadinessProbeTcpPortProbeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReadinessProbeTcpPortProbeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Exec is required.
type ReadinessProbeExecProbeParam struct {
	// Ready once this command (argv) exits with 0.
	Exec []string `json:"exec,omitzero" api:"required"`
	// Not set for an exec probe.
	TcpPort any `json:"tcp_port"`
	paramObj
}

func (r ReadinessProbeExecProbeParam) MarshalJSON() (data []byte, err error) {
	type shadow ReadinessProbeExecProbeParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ReadinessProbeExecProbeParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A sandbox: one container image running in its own virtual machine. Terminated
// sandboxes stay readable for at least 30 days.
type Sandbox struct {
	// Sandbox ID (`sb-…`).
	ID string `json:"id" api:"required"`
	// Allowed CIDRs, if any.
	CidrAllowlist []string `json:"cidr_allowlist" api:"required"`
	// As requested.
	Command []string `json:"command" api:"required"`
	// CPU cores: the GPU type's per-GPU default × the GPU count.
	CPU float64 `json:"cpu" api:"required"`
	// When it was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Size in GiB of `/data`, the sandbox's own disk: the GPU type's per-GPU default ×
	// the GPU count. Writing past it fails with "no space left on device", and the
	// sandbox keeps running. Everything written outside `/data` counts against the
	// root filesystem's separate limit (`root_disk_gib` in the GPU types list); going
	// past that ends the sandbox with `disk_limit_exceeded`.
	DiskGib int64 `json:"disk_gib" api:"required"`
	// As requested.
	Env map[string]string `json:"env" api:"required"`
	// The main process's exit code; set whenever it ran.
	ExitCode int64 `json:"exit_code" api:"required"`
	// The rented GPU type and count.
	GPU GPUSpec `json:"gpu" api:"required"`
	// Idle timeout in seconds, if set.
	IdleTimeout int64 `json:"idle_timeout" api:"required"`
	// The container image to run. The image must be publicly pullable and have a
	// `linux/amd64` variant.
	Image ImageSpec `json:"image" api:"required"`
	// The bucket the sandbox's logs go to, the bucket created for you included; `null`
	// until it's known.
	LogBucket string `json:"log_bucket" api:"required"`
	// Some output is permanently missing from the archive.
	LogsIncomplete bool `json:"logs_incomplete" api:"required"`
	// Why some of the sandbox's output is permanently missing from the archive:
	// `log_bucket_unavailable` (the log bucket couldn't be written), `node_lost` (the
	// sandbox's node was lost), `logs_missing` (output was lost on its way to the
	// archive), `logs_unverified` (the sandbox's output couldn't be counted, so the
	// archive can't be shown complete), or `size_cap_reached` (the output passed the
	// size cap).
	//
	// Any of "log_bucket_unavailable", "node_lost", "logs_missing", "logs_unverified",
	// "size_cap_reached".
	LogsIncompleteReason SandboxLogsIncompleteReason `json:"logs_incomplete_reason" api:"required"`
	// Memory in MiB: the GPU type's per-GPU default × the GPU count.
	MemoryMib int64 `json:"memory_mib" api:"required"`
	// Name, if one was given.
	Name string `json:"name" api:"required"`
	// Fixed at create.
	//
	// Any of "public", "blocked", "allowlist".
	NetworkMode SandboxNetworkMode `json:"network_mode" api:"required"`
	// Queue timeout in seconds.
	QueueTimeout int64 `json:"queue_timeout" api:"required"`
	// How to tell the sandbox is ready; drives the `ready` field. Set exactly one of
	// `tcp_port` or `exec`; the other may be omitted or `null`.
	ReadinessProbe ReadinessProbeUnion `json:"readiness_probe" api:"required"`
	// Whether the readiness probe passes. Without a probe, `true` once `running`.
	Ready bool `json:"ready" api:"required"`
	// What actually runs, resolved before the sandbox is placed. Set once the image is
	// resolved.
	Resolved SandboxResolved `json:"resolved" api:"required"`
	// The identifiers of the integration secrets given to the sandbox as environment
	// variables. Values are never shown.
	Secrets []string `json:"secrets" api:"required"`
	// When it entered `running`.
	StartedAt time.Time `json:"started_at" api:"required" format:"date-time"`
	// Lifecycle state: `queued` → `preparing` (GPU preparation, when needed) →
	// `scheduled` → `starting` (pulling the image) → `running` → `terminated`. Any
	// non-terminal state can go straight to `terminated`, which is final.
	//
	// Any of "queued", "preparing", "scheduled", "starting", "running", "terminated".
	State SandboxState `json:"state" api:"required"`
	// Your tags.
	Tags map[string]string `json:"tags" api:"required"`
	// When it entered `terminated`.
	TerminatedAt time.Time `json:"terminated_at" api:"required" format:"date-time"`
	// Why the sandbox ended, when there's more to say than `termination_reason`. Set
	// in three cases only. With `image_pull_failed`, before the sandbox ran: the
	// registry's own message, or what Telnyx's checks of the image found (the
	// reference, the image's platform, ENTRYPOINT/CMD, WorkingDir or User). Text from
	// your registry is shown as received, cleaned of control characters. With
	// `internal_error`: a short reason from Telnyx, such as the sandbox's disk not
	// being ready. With `secret_not_found`: which secret couldn't be read, and why.
	TerminationMessage string `json:"termination_message" api:"required"`
	// Why the sandbox ended. Always set once `state` is `terminated`.
	//
	//   - Before running: `queue_timeout`, `terminated_by_user` (cancelled while
	//     queued), `image_pull_failed` (the image can't be used; `termination_message`
	//     says why when it's known), `no_command` (the image has no ENTRYPOINT or CMD
	//     and no `command` was given), `secret_not_found` (a secret named in `secrets`
	//     couldn't be read when the sandbox started; `termination_message` says which),
	//     `account_suspended`, `killed_by_operator`, `spend_limit_reached`,
	//     `internal_error`.
	//   - From running: `exit` (see `exit_code`), `timeout`, `idle_timeout`,
	//     `terminated_by_user`, `oom_killed`, `disk_limit_exceeded`,
	//     `account_suspended`, `killed_by_operator`, `spend_limit_reached`, `node_lost`,
	//     `internal_error`.
	//
	// `spend_limit_reached`: your account, or the API key that created the sandbox,
	// reached its Sandboxes spend limit. A sandbox ended this way isn't restarted when
	// the limit is raised.
	//
	// Any of "exit", "timeout", "idle_timeout", "queue_timeout", "terminated_by_user",
	// "image_pull_failed", "no_command", "secret_not_found", "oom_killed",
	// "disk_limit_exceeded", "account_suspended", "killed_by_operator",
	// "spend_limit_reached", "node_lost", "internal_error".
	TerminationReason SandboxTerminationReason `json:"termination_reason" api:"required"`
	// Maximum lifetime in seconds; `null` means no limit.
	Timeout int64 `json:"timeout" api:"required"`
	// As requested.
	Workdir string `json:"workdir" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                   respjson.Field
		CidrAllowlist        respjson.Field
		Command              respjson.Field
		CPU                  respjson.Field
		CreatedAt            respjson.Field
		DiskGib              respjson.Field
		Env                  respjson.Field
		ExitCode             respjson.Field
		GPU                  respjson.Field
		IdleTimeout          respjson.Field
		Image                respjson.Field
		LogBucket            respjson.Field
		LogsIncomplete       respjson.Field
		LogsIncompleteReason respjson.Field
		MemoryMib            respjson.Field
		Name                 respjson.Field
		NetworkMode          respjson.Field
		QueueTimeout         respjson.Field
		ReadinessProbe       respjson.Field
		Ready                respjson.Field
		Resolved             respjson.Field
		Secrets              respjson.Field
		StartedAt            respjson.Field
		State                respjson.Field
		Tags                 respjson.Field
		TerminatedAt         respjson.Field
		TerminationMessage   respjson.Field
		TerminationReason    respjson.Field
		Timeout              respjson.Field
		Workdir              respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Sandbox) RawJSON() string { return r.JSON.raw }
func (r *Sandbox) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why some of the sandbox's output is permanently missing from the archive:
// `log_bucket_unavailable` (the log bucket couldn't be written), `node_lost` (the
// sandbox's node was lost), `logs_missing` (output was lost on its way to the
// archive), `logs_unverified` (the sandbox's output couldn't be counted, so the
// archive can't be shown complete), or `size_cap_reached` (the output passed the
// size cap).
type SandboxLogsIncompleteReason string

const (
	SandboxLogsIncompleteReasonLogBucketUnavailable SandboxLogsIncompleteReason = "log_bucket_unavailable"
	SandboxLogsIncompleteReasonNodeLost             SandboxLogsIncompleteReason = "node_lost"
	SandboxLogsIncompleteReasonLogsMissing          SandboxLogsIncompleteReason = "logs_missing"
	SandboxLogsIncompleteReasonLogsUnverified       SandboxLogsIncompleteReason = "logs_unverified"
	SandboxLogsIncompleteReasonSizeCapReached       SandboxLogsIncompleteReason = "size_cap_reached"
)

// Fixed at create.
type SandboxNetworkMode string

const (
	SandboxNetworkModePublic    SandboxNetworkMode = "public"
	SandboxNetworkModeBlocked   SandboxNetworkMode = "blocked"
	SandboxNetworkModeAllowlist SandboxNetworkMode = "allowlist"
)

// What actually runs, resolved before the sandbox is placed. Set once the image is
// resolved.
type SandboxResolved struct {
	// Final argv.
	Command []string `json:"command" api:"required"`
	// Image pinned by digest: `host/repo@sha256:…`.
	Image string `json:"image" api:"required"`
	// Final working directory.
	Workdir string `json:"workdir" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Command     respjson.Field
		Image       respjson.Field
		Workdir     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxResolved) RawJSON() string { return r.JSON.raw }
func (r *SandboxResolved) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the sandbox ended. Always set once `state` is `terminated`.
//
//   - Before running: `queue_timeout`, `terminated_by_user` (cancelled while
//     queued), `image_pull_failed` (the image can't be used; `termination_message`
//     says why when it's known), `no_command` (the image has no ENTRYPOINT or CMD
//     and no `command` was given), `secret_not_found` (a secret named in `secrets`
//     couldn't be read when the sandbox started; `termination_message` says which),
//     `account_suspended`, `killed_by_operator`, `spend_limit_reached`,
//     `internal_error`.
//   - From running: `exit` (see `exit_code`), `timeout`, `idle_timeout`,
//     `terminated_by_user`, `oom_killed`, `disk_limit_exceeded`,
//     `account_suspended`, `killed_by_operator`, `spend_limit_reached`, `node_lost`,
//     `internal_error`.
//
// `spend_limit_reached`: your account, or the API key that created the sandbox,
// reached its Sandboxes spend limit. A sandbox ended this way isn't restarted when
// the limit is raised.
type SandboxTerminationReason string

const (
	SandboxTerminationReasonExit              SandboxTerminationReason = "exit"
	SandboxTerminationReasonTimeout           SandboxTerminationReason = "timeout"
	SandboxTerminationReasonIdleTimeout       SandboxTerminationReason = "idle_timeout"
	SandboxTerminationReasonQueueTimeout      SandboxTerminationReason = "queue_timeout"
	SandboxTerminationReasonTerminatedByUser  SandboxTerminationReason = "terminated_by_user"
	SandboxTerminationReasonImagePullFailed   SandboxTerminationReason = "image_pull_failed"
	SandboxTerminationReasonNoCommand         SandboxTerminationReason = "no_command"
	SandboxTerminationReasonSecretNotFound    SandboxTerminationReason = "secret_not_found"
	SandboxTerminationReasonOomKilled         SandboxTerminationReason = "oom_killed"
	SandboxTerminationReasonDiskLimitExceeded SandboxTerminationReason = "disk_limit_exceeded"
	SandboxTerminationReasonAccountSuspended  SandboxTerminationReason = "account_suspended"
	SandboxTerminationReasonKilledByOperator  SandboxTerminationReason = "killed_by_operator"
	SandboxTerminationReasonSpendLimitReached SandboxTerminationReason = "spend_limit_reached"
	SandboxTerminationReasonNodeLost          SandboxTerminationReason = "node_lost"
	SandboxTerminationReasonInternalError     SandboxTerminationReason = "internal_error"
)

type SandboxRespData struct {
	// A sandbox: one container image running in its own virtual machine. Terminated
	// sandboxes stay readable for at least 30 days.
	Data Sandbox `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r SandboxRespData) RawJSON() string { return r.JSON.raw }
func (r *SandboxRespData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Lifecycle state: `queued` → `preparing` (GPU preparation, when needed) →
// `scheduled` → `starting` (pulling the image) → `running` → `terminated`. Any
// non-terminal state can go straight to `terminated`, which is final.
type SandboxState string

const (
	SandboxStateQueued     SandboxState = "queued"
	SandboxStatePreparing  SandboxState = "preparing"
	SandboxStateScheduled  SandboxState = "scheduled"
	SandboxStateStarting   SandboxState = "starting"
	SandboxStateRunning    SandboxState = "running"
	SandboxStateTerminated SandboxState = "terminated"
)

// A page of stored output, in order. Paged by cursor: pass `meta.next_page_after`
// as `page[after]` for the next page.
type AISandboxGetLogsResponse struct {
	Data []AISandboxGetLogsResponseDataUnion `json:"data" api:"required"`
	// Pagination metadata for log reads, which page by cursor. A growing log can't be
	// numbered or counted stably, so there's no `page_number`, `total_pages` or
	// `total_results`.
	Meta AISandboxGetLogsResponseMeta `json:"meta" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		Meta        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetLogsResponse) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetLogsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AISandboxGetLogsResponseDataUnion contains all possible properties and values
// from [AISandboxGetLogsResponseDataLine], [AISandboxGetLogsResponseDataGap].
//
// Use the [AISandboxGetLogsResponseDataUnion.AsAny] method to switch on the
// variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AISandboxGetLogsResponseDataUnion struct {
	// This field is from variant [AISandboxGetLogsResponseDataLine].
	Line     string `json:"line"`
	Position string `json:"position"`
	// This field is from variant [AISandboxGetLogsResponseDataLine].
	Stream LogStream `json:"stream"`
	// This field is from variant [AISandboxGetLogsResponseDataLine].
	Ts time.Time `json:"ts"`
	// Any of "line", "gap".
	Type string `json:"type"`
	// This field is from variant [AISandboxGetLogsResponseDataGap].
	FromTs time.Time `json:"from_ts"`
	// This field is from variant [AISandboxGetLogsResponseDataGap].
	Reason string `json:"reason"`
	// This field is from variant [AISandboxGetLogsResponseDataGap].
	Records int64 `json:"records"`
	// This field is from variant [AISandboxGetLogsResponseDataGap].
	ToTs time.Time `json:"to_ts"`
	JSON struct {
		Line     respjson.Field
		Position respjson.Field
		Stream   respjson.Field
		Ts       respjson.Field
		Type     respjson.Field
		FromTs   respjson.Field
		Reason   respjson.Field
		Records  respjson.Field
		ToTs     respjson.Field
		raw      string
	} `json:"-"`
}

// anyAISandboxGetLogsResponseData is implemented by each variant of
// [AISandboxGetLogsResponseDataUnion] to add type safety for the return type of
// [AISandboxGetLogsResponseDataUnion.AsAny]
type anyAISandboxGetLogsResponseData interface {
	implAISandboxGetLogsResponseDataUnion()
}

func (AISandboxGetLogsResponseDataLine) implAISandboxGetLogsResponseDataUnion() {}
func (AISandboxGetLogsResponseDataGap) implAISandboxGetLogsResponseDataUnion()  {}

// Use the following switch statement to find the correct variant
//
//	switch variant := AISandboxGetLogsResponseDataUnion.AsAny().(type) {
//	case telnyx.AISandboxGetLogsResponseDataLine:
//	case telnyx.AISandboxGetLogsResponseDataGap:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u AISandboxGetLogsResponseDataUnion) AsAny() anyAISandboxGetLogsResponseData {
	switch u.Type {
	case "line":
		return u.AsLine()
	case "gap":
		return u.AsGap()
	}
	return nil
}

func (u AISandboxGetLogsResponseDataUnion) AsLine() (v AISandboxGetLogsResponseDataLine) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AISandboxGetLogsResponseDataUnion) AsGap() (v AISandboxGetLogsResponseDataGap) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AISandboxGetLogsResponseDataUnion) RawJSON() string { return u.JSON.raw }

func (r *AISandboxGetLogsResponseDataUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One line of the sandbox's output.
type AISandboxGetLogsResponseDataLine struct {
	// The text, without its newline. Lines are cut at 256 KiB, and bytes that weren't
	// valid UTF-8 appear as U+FFFD.
	Line string `json:"line" api:"required"`
	// Opaque position of this line; pass it as `page[after]` (or `Last-Event-ID`) to
	// continue right after it.
	Position string `json:"position" api:"required"`
	// `stdout` or `stderr`.
	//
	// Any of "stdout", "stderr".
	Stream LogStream `json:"stream" api:"required"`
	// When the container runtime wrote the line.
	Ts   time.Time     `json:"ts" api:"required" format:"date-time"`
	Type constant.Line `json:"type" default:"line"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Line        respjson.Field
		Position    respjson.Field
		Stream      respjson.Field
		Ts          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetLogsResponseDataLine) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetLogsResponseDataLine) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Output that isn't available, reported in place instead of being skipped.
type AISandboxGetLogsResponseDataGap struct {
	// Start of the missing range; `null` when unknown.
	FromTs time.Time `json:"from_ts" api:"required" format:"date-time"`
	// Opaque position of the gap; pass it as `page[after]` (or `Last-Event-ID`) to
	// continue right after it.
	Position string `json:"position" api:"required"`
	// Why the output isn't there: `expired` (past its retention, removed from your
	// bucket, or changed there), `log_bucket_unavailable` (your log bucket couldn't be
	// written, so the output wasn't stored), or `size_cap_reached` (the sandbox's
	// output passed the size cap).
	//
	// Any of "expired", "log_bucket_unavailable", "size_cap_reached".
	Reason string `json:"reason" api:"required"`
	// How many lines are missing; `null` when unknown.
	Records int64 `json:"records" api:"required"`
	// Which output stream a line came from.
	//
	// Any of "stdout", "stderr".
	Stream LogStream `json:"stream" api:"required"`
	// End of the missing range; `null` when unknown.
	ToTs time.Time    `json:"to_ts" api:"required" format:"date-time"`
	Type constant.Gap `json:"type" default:"gap"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FromTs      respjson.Field
		Position    respjson.Field
		Reason      respjson.Field
		Records     respjson.Field
		Stream      respjson.Field
		ToTs        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetLogsResponseDataGap) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetLogsResponseDataGap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Pagination metadata for log reads, which page by cursor. A growing log can't be
// numbered or counted stably, so there's no `page_number`, `total_pages` or
// `total_results`.
type AISandboxGetLogsResponseMeta struct {
	// Value to pass as `page[after]` to get the next page. `null` means you have
	// reached the end of the output available so far.
	NextPageAfter string `json:"next_page_after" api:"required"`
	// Records per page.
	PageSize int64 `json:"page_size" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		NextPageAfter respjson.Field
		PageSize      respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetLogsResponseMeta) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetLogsResponseMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISandboxGetMetricsResponse struct {
	// Latest values plus the per-minute series for the requested range.
	Data AISandboxGetMetricsResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetMetricsResponse) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetMetricsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Latest values plus the per-minute series for the requested range.
type AISandboxGetMetricsResponseData struct {
	// Start of the range.
	From time.Time `json:"from" api:"required" format:"date-time"`
	// The most recent sample (taken every 15 s).
	Latest AISandboxGetMetricsResponseDataLatest `json:"latest" api:"required"`
	// The sandbox.
	SandboxID string `json:"sandbox_id" api:"required"`
	// Per-minute samples in the range; empty when none are stored.
	Series []AISandboxGetMetricsResponseDataSeries `json:"series" api:"required"`
	// Series resolution in seconds (always 60).
	StepSeconds int64 `json:"step_seconds" api:"required"`
	// End of the range.
	To time.Time `json:"to" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		Latest      respjson.Field
		SandboxID   respjson.Field
		Series      respjson.Field
		StepSeconds respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetMetricsResponseData) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetMetricsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The most recent sample (taken every 15 s).
type AISandboxGetMetricsResponseDataLatest struct {
	// Host-measured (trusted). Average since the previous sample (usually about 15 s
	// earlier; for the first, since the sandbox started), in cores: CPU used by the
	// whole sandbox VM, its virtualization overhead included, so a busy sandbox can
	// read above its `cpu`, by up to 1 core. `null` when not reported for this period.
	CPUCores float64 `json:"cpu_cores" api:"required"`
	// Bytes used on `/data`, the sandbox's disk, measured outside the sandbox every
	// one to two minutes; for display only. It doesn't include the root filesystem.
	// `null` when not measured.
	DiskBytes int64 `json:"disk_bytes" api:"required"`
	// One entry per GPU, ordered by `index`; `null` when not reported for this period
	// (for example, sandboxes started before GPU metrics, or images without glibc).
	GPUs []AISandboxGetMetricsResponseDataLatestGPU `json:"gpus" api:"required"`
	// Guest-reported, display only. Memory used inside the sandbox: its processes,
	// page cache in active use, and what it keeps in memory, such as files in
	// `/dev/shm` and the kept output of its execs. Not the sandbox VM's total. Bytes,
	// at the latest sample. `null` when not reported for this period.
	MemBytes int64 `json:"mem_bytes" api:"required"`
	// Host-measured (trusted). Bytes received by the sandbox since the previous sample
	// (usually about 15 s earlier; for the first, since the sandbox started). `null`
	// when not reported.
	NetRxBytes int64 `json:"net_rx_bytes" api:"required"`
	// Host-measured (trusted). Bytes sent from the sandbox since the previous sample
	// (usually about 15 s earlier; for the first, since the sandbox started). `null`
	// when not reported.
	NetTxBytes int64 `json:"net_tx_bytes" api:"required"`
	// When the latest sample was taken. Each value in `latest` is from within a minute
	// of it, except `disk_bytes`, which is refreshed every one to two minutes and
	// shown for up to four, and `gpus`; both may be newer than `ts`.
	Ts time.Time `json:"ts" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CPUCores    respjson.Field
		DiskBytes   respjson.Field
		GPUs        respjson.Field
		MemBytes    respjson.Field
		NetRxBytes  respjson.Field
		NetTxBytes  respjson.Field
		Ts          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetMetricsResponseDataLatest) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetMetricsResponseDataLatest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One GPU in the latest sample.
type AISandboxGetMetricsResponseDataLatestGPU struct {
	// The GPU's number as `nvidia-smi` shows it inside the sandbox.
	Index int64 `json:"index" api:"required"`
	// Guest-reported, display only. GPU memory in use, as `nvidia-smi` reports it (the
	// driver's own allocations included), bytes, measured in MiB. `null` when not
	// reported.
	MemBytes int64 `json:"mem_bytes" api:"required"`
	// Guest-reported, display only. Share of time a kernel was running on the GPU,
	// percent, averaged over the GPU driver's recent samples before the reading; not
	// how many of the GPU's cores were busy. `null` when not reported.
	Util float64 `json:"util" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Index       respjson.Field
		MemBytes    respjson.Field
		Util        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetMetricsResponseDataLatestGPU) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetMetricsResponseDataLatestGPU) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One minute of usage.
type AISandboxGetMetricsResponseDataSeries struct {
	// Host-measured (trusted). Average over the minute, in cores: CPU used by the
	// whole sandbox VM, its virtualization overhead included, so a busy sandbox can
	// read above its `cpu`, by up to 1 core. `null` when not reported for this period.
	CPUCoresAvg float64 `json:"cpu_cores_avg" api:"required"`
	// Host-measured (trusted). Peak in the minute: the busiest interval between two
	// samples (about 15 s), in cores: CPU used by the whole sandbox VM, its
	// virtualization overhead included, so a busy sandbox can read above its `cpu`, by
	// up to 1 core. `null` when not reported for this period.
	CPUCoresMax float64 `json:"cpu_cores_max" api:"required"`
	// Bytes used on `/data` at the minute's last measurement. `null` when not measured
	// in that minute.
	DiskBytes int64 `json:"disk_bytes" api:"required"`
	// One entry per GPU, ordered by `index`; `null` when not reported for this period
	// (for example, sandboxes started before GPU metrics, or images without glibc).
	GPUs []AISandboxGetMetricsResponseDataSeriesGPU `json:"gpus" api:"required"`
	// Guest-reported, display only. Memory used inside the sandbox: its processes,
	// page cache in active use, and what it keeps in memory, such as files in
	// `/dev/shm` and the kept output of its execs. Not the sandbox VM's total. Average
	// of the minute's samples (about every 15 s), bytes. `null` when not reported for
	// this period.
	MemBytesAvg int64 `json:"mem_bytes_avg" api:"required"`
	// Guest-reported, display only. Memory used inside the sandbox: its processes,
	// page cache in active use, and what it keeps in memory, such as files in
	// `/dev/shm` and the kept output of its execs. Not the sandbox VM's total. Highest
	// of the minute's samples, bytes. `null` when not reported for this period.
	MemBytesMax int64 `json:"mem_bytes_max" api:"required"`
	// Host-measured (trusted). Bytes received by the sandbox in the minute. After a
	// gap in measurement, the gap's bytes are in the first minute measured after it.
	// `null` when not reported.
	NetRxBytes int64 `json:"net_rx_bytes" api:"required"`
	// Host-measured (trusted). Bytes sent from the sandbox in the minute. After a gap
	// in measurement, the gap's bytes are in the first minute measured after it.
	// `null` when not reported.
	NetTxBytes int64 `json:"net_tx_bytes" api:"required"`
	// Start of the minute.
	Ts time.Time `json:"ts" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CPUCoresAvg respjson.Field
		CPUCoresMax respjson.Field
		DiskBytes   respjson.Field
		GPUs        respjson.Field
		MemBytesAvg respjson.Field
		MemBytesMax respjson.Field
		NetRxBytes  respjson.Field
		NetTxBytes  respjson.Field
		Ts          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetMetricsResponseDataSeries) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetMetricsResponseDataSeries) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One GPU in a per-minute sample.
type AISandboxGetMetricsResponseDataSeriesGPU struct {
	// The GPU's number as `nvidia-smi` shows it inside the sandbox.
	Index int64 `json:"index" api:"required"`
	// Guest-reported, display only. GPU memory in use, as `nvidia-smi` reports it (the
	// driver's own allocations included), measured in MiB. Average of the minute's
	// readings, bytes. `null` when not reported for this period.
	MemBytes int64 `json:"mem_bytes" api:"required"`
	// Guest-reported, display only. GPU memory in use, as `nvidia-smi` reports it (the
	// driver's own allocations included), measured in MiB. Highest of the minute's
	// readings, bytes. `null` when not reported for this period.
	MemBytesMax int64 `json:"mem_bytes_max" api:"required"`
	// Guest-reported, display only. Share of time a kernel was running on the GPU,
	// percent, averaged over the GPU driver's recent samples before each reading; not
	// how many of the GPU's cores were busy. Average of the minute's readings (about
	// every 15 s), percent. `null` when not reported for this period.
	UtilAvg float64 `json:"util_avg" api:"required"`
	// Guest-reported, display only. Share of time a kernel was running on the GPU,
	// percent, averaged over the GPU driver's recent samples before each reading; not
	// how many of the GPU's cores were busy. The minute's busiest reading, percent.
	// `null` when not reported for this period.
	UtilMax float64 `json:"util_max" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Index       respjson.Field
		MemBytes    respjson.Field
		MemBytesMax respjson.Field
		UtilAvg     respjson.Field
		UtilMax     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxGetMetricsResponseDataSeriesGPU) RawJSON() string { return r.JSON.raw }
func (r *AISandboxGetMetricsResponseDataSeriesGPU) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISandboxNewParams struct {
	// The GPU type and a count from its `allowed_counts`, as listed by
	// `GET /ai/sandbox-gpu-types`. The sandbox gets that many GPUs of the type, with
	// the type's per-GPU CPU, memory and disk × the count.
	GPU GPUSpecParam `json:"gpu,omitzero" api:"required"`
	// The container image to run. The image must be publicly pullable and have a
	// `linux/amd64` variant.
	Image ImageSpecParam `json:"image,omitzero" api:"required"`
	// End the sandbox (reason `idle_timeout`) after this many seconds of no activity.
	// Activity is an exec running, starting or finishing, and stdin written to an exec
	// or to the main process. Reading output doesn't count, nor do file calls
	// (reading, writing, listing or deleting files), nor does the main process's own
	// work: a sandbox whose main process is a server, with nothing else going on, ends
	// after `idle_timeout`. Must not exceed `timeout` when that is a number. Default:
	// none.
	IdleTimeout param.Opt[int64] `json:"idle_timeout,omitzero"`
	// Your own Cloud Storage bucket for this sandbox's logs. It must exist, belong to
	// your organization, be in the Cloud Storage region this service keeps sandbox
	// logs in, and be writable; otherwise the create fails with
	// `log_bucket_not_allowed`. Omit it to use a bucket created for you in your
	// account, with a 30-day lifecycle rule; the sandbox waits for that bucket before
	// it waits for capacity.
	LogBucket param.Opt[string] `json:"log_bucket,omitzero"`
	// Optional name, unique among your non-terminated sandboxes (else
	// `name_conflict`); reusable once the sandbox holding it is terminated. Look it up
	// with `GET /ai/sandboxes?name=…`.
	Name param.Opt[string] `json:"name,omitzero"`
	// Maximum lifetime in seconds. Omitted: 300 s. `null`: no limit; the sandbox runs
	// until it's terminated. There's no maximum. Send an explicit `null` for no limit:
	// a client that drops null fields gets the 300 s default.
	Timeout param.Opt[int64] `json:"timeout,omitzero"`
	// Absolute working directory (else `invalid_workdir`). Defaults to the image's
	// WorkingDir, then `/`. Execs default to it too.
	Workdir param.Opt[string] `json:"workdir,omitzero"`
	// No network at all, not even DNS (network mode `blocked`). Can't be combined with
	// `cidr_allowlist`.
	BlockNetwork param.Opt[bool] `json:"block_network,omitzero"`
	// How long to wait before placement, in seconds: resolving the image, waiting for
	// capacity and preparing GPUs all count. Then the sandbox ends with
	// `queue_timeout`, so with `0` it always does. Queued and preparing time isn't
	// billed.
	QueueTimeout   param.Opt[int64]  `json:"queue_timeout,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Allow outbound traffic only to these CIDRs (network mode `allowlist`). Internal
	// address ranges are always excluded; a CIDR entirely inside them fails with
	// `cidr_not_allowed`. DNS isn't included: allow your resolver's addresses, or
	// connect by IP. Can't be combined with `block_network`.
	CidrAllowlist []string `json:"cidr_allowlist,omitzero"`
	// Full argv to run, replacing the image's ENTRYPOINT and CMD. Omit it to run the
	// image's own ENTRYPOINT + CMD; if the image has neither, the sandbox ends with
	// `termination_reason: no_command`.
	Command []string `json:"command,omitzero"`
	// Environment variables, on top of the image's. Names must be POSIX names and
	// can't start with `TELNYX_SANDBOX_`; at most 256 variables, 32 KiB each and 256
	// KiB in total (else `invalid_env`). A secret wins over a plain variable of the
	// same name.
	Env map[string]string `json:"env,omitzero"`
	// How to tell the sandbox is ready; drives the `ready` field. Set exactly one of
	// `tcp_port` or `exec`; the other may be omitted or `null`.
	ReadinessProbe ReadinessProbeUnionParam `json:"readiness_probe,omitzero"`
	// Identifiers of integration secrets, each given to the sandbox as an environment
	// variable named by the identifier in upper case (`hf_token` → `HF_TOKEN`),
	// holding the secret's value when the sandbox starts. Identifiers must be
	// lowercase letters, digits and `_`, not starting with a digit, at most 253
	// characters; at most 32 secrets, none twice (else `invalid_env`). Only `bearer`
	// secrets of your organization can be named (else `unknown_secret`). A secret wins
	// over an `env` variable of the same name. Values are never stored or returned. If
	// a secret is deleted before the sandbox starts, the sandbox ends with
	// `secret_not_found`.
	Secrets []string `json:"secrets,omitzero"`
	// Your own key/value labels, e.g. `{"project": "llm-ft"}`. At most 20 tags; keys
	// 1–63 characters, values up to 255. Filter on them with
	// `GET /ai/sandboxes?tag[<key>]=<value>`.
	Tags map[string]string `json:"tags,omitzero"`
	paramObj
}

func (r AISandboxNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AISandboxNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AISandboxNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISandboxUpdateParams struct {
	// Replaces the whole tag set; `{}` clears it. Your own key/value labels, e.g.
	// `{"project": "llm-ft"}`. At most 20 tags; keys 1–63 characters, values up
	// to 255. Filter on them with `GET /ai/sandboxes?tag[<key>]=<value>`.
	Tags           map[string]string `json:"tags,omitzero" api:"required"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}

func (r AISandboxUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AISandboxUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AISandboxUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISandboxListParams struct {
	// Exact sandbox name.
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	// Page number (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page (max 100).
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// One or more states (repeat the parameter). Without it, only non-terminated
	// sandboxes are listed.
	State []SandboxState `query:"state,omitzero" json:"-"`
	// Filter by tags: `tag[<key>]=<value>`, repeatable; every given tag must match.
	Tag map[string]string `query:"tag,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxListParams]'s query parameters as `url.Values`.
func (r AISandboxListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxGetLogsParams struct {
	// `false`: one page of stored output as JSON. `true`: a Server-Sent Events stream
	// of the stored output, then new output as it's stored, until the sandbox ends.
	Follow param.Opt[bool] `query:"follow,omitzero" json:"-"`
	// Continue after this position (`meta.next_page_after`, or an event `id`). Omit it
	// to start at the beginning of the retained log.
	PageAfter param.Opt[string] `query:"page[after],omitzero" json:"-"`
	// Entries per page (max 100); `follow=false` only.
	PageSize    param.Opt[int64]  `query:"page[size],omitzero" json:"-"`
	LastEventID param.Opt[string] `header:"Last-Event-ID,omitzero" json:"-"`
	// Only `stdout` or only `stderr` (and the gaps that touch it), with either value
	// of `follow`.
	//
	// Any of "stdout", "stderr".
	Stream LogStream `query:"stream,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxGetLogsParams]'s query parameters as `url.Values`.
func (r AISandboxGetLogsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxGetMetricsParams struct {
	// Start of the range (RFC 3339, with a UTC offset). Default: 60 minutes before
	// `to`, clipped to the sandbox's lifetime.
	From param.Opt[time.Time] `query:"from,omitzero" format:"date-time" json:"-"`
	// End of the range (RFC 3339, with a UTC offset). Default: now, or the sandbox's
	// end if it has ended.
	To param.Opt[time.Time] `query:"to,omitzero" format:"date-time" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxGetMetricsParams]'s query parameters as
// `url.Values`.
func (r AISandboxGetMetricsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxGetWaitParams struct {
	// Seconds to wait. The server waits at most 10 s; larger values are clamped. `0`
	// returns at once.
	Timeout param.Opt[int64] `query:"timeout,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxGetWaitParams]'s query parameters as `url.Values`.
func (r AISandboxGetWaitParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxTerminateParams struct {
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}
