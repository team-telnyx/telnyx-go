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
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Run commands in a running sandbox.
//
// AISandboxExecService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAISandboxExecService] method instead.
type AISandboxExecService struct {
	Options []option.RequestOption
	// Run commands in a running sandbox.
	Stdin AISandboxExecStdinService
}

// NewAISandboxExecService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAISandboxExecService(opts ...option.RequestOption) (r AISandboxExecService) {
	r = AISandboxExecService{}
	r.Options = opts
	r.Stdin = NewAISandboxExecStdinService(opts...)
	return
}

// Starts a command inside a running sandbox and returns the exec at once:
// `running`, or `exited` with its `exit_code` if it already finished. It doesn't
// wait for the command or stream its output: attach to the exec's WebSocket for
// its output and stdin, or wait for the exit code with
// `GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}?wait=…`.
//
// If the sandbox can't confirm the start within a few seconds (it may still be
// starting up), the exec comes back `starting`, and the start completes in the
// background: follow it with `GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}`. A
// start that can't be confirmed within 5 minutes ends `failed` with reason
// `agent_unavailable`.
//
// The process keeps running when you disconnect. It uses the sandbox's working
// directory and environment unless you override them.
//
// Send an `Idempotency-Key`: a retry with the same key returns the same exec
// instead of starting the command twice, and completes a start that was still
// `starting`.
func (r *AISandboxExecService) New(ctx context.Context, sandboxID string, params AISandboxExecNewParams, opts ...option.RequestOption) (res *ExecRespData, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/execs", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Returns the exec: `status`, `exit_code` and `reason`. With `wait`, it's a
// long-poll: it returns as soon as the exec has ended, or after at most 10 s,
// always with `200`; call again until `status` is `exited`, `failed` or
// `terminated`. If the sandbox can't answer, you get the last known state.
func (r *AISandboxExecService) Get(ctx context.Context, execID string, params AISandboxExecGetParams, opts ...option.RequestOption) (res *ExecRespData, err error) {
	opts = slices.Concat(r.Options, opts)
	if params.SandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	if execID == "" {
		err = errors.New("missing required exec_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/execs/%s", url.PathEscape(params.SandboxID), url.PathEscape(execID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

// Lists the sandbox's execs, newest first, optionally filtered by `status`. Works
// on terminated sandboxes too, while they're readable. A status here may lag the
// process by up to about 15 s; `GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}`
// asks the sandbox.
func (r *AISandboxExecService) List(ctx context.Context, sandboxID string, query AISandboxExecListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[Exec], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/execs", url.PathEscape(sandboxID))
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

// Lists the sandbox's execs, newest first, optionally filtered by `status`. Works
// on terminated sandboxes too, while they're readable. A status here may lag the
// process by up to about 15 s; `GET /ai/sandboxes/{sandbox_id}/execs/{exec_id}`
// asks the sandbox.
func (r *AISandboxExecService) ListAutoPaging(ctx context.Context, sandboxID string, query AISandboxExecListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[Exec] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, sandboxID, query, opts...))
}

// Sends a signal to the exec's process group (default `SIGKILL`). It's
// asynchronous: the response shows the exec as it is right after; with `SIGKILL`
// it ends shortly after with `status` `exited` and `exit_code` 137 (128 + the
// signal number). Signalling an exec that already ended changes nothing.
//
// An exec still `starting` can only be cancelled: `SIGKILL` makes sure the command
// never runs (it ends `failed` with reason `cancelled`); another signal gets
// `exec_not_started`. Retry once it's `running`.
//
// With an `Idempotency-Key`, a retry replays the first answer. Two overlapping
// requests with the same key may both deliver the signal.
func (r *AISandboxExecService) Kill(ctx context.Context, execID string, params AISandboxExecKillParams, opts ...option.RequestOption) (res *ExecRespData, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if params.SandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	if execID == "" {
		err = errors.New("missing required exec_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/execs/%s/kill", url.PathEscape(params.SandboxID), url.PathEscape(execID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// A process started in a sandbox. It keeps running when clients disconnect. Execs
// live as long as their sandbox.
type Exec struct {
	// Exec ID (`exec-…`).
	ID string `json:"id" api:"required"`
	// Argv.
	Command []string `json:"command" api:"required"`
	// When it was started.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// The extra environment variables given.
	Env map[string]string `json:"env" api:"required"`
	// Set once `exited`. A process killed by a signal reports 128 + the signal number
	// (e.g. 137 for SIGKILL).
	ExitCode int64 `json:"exit_code" api:"required"`
	// When it ended.
	FinishedAt time.Time `json:"finished_at" api:"required" format:"date-time"`
	// Why an exec is `failed` or `terminated`:
	//
	//   - `sandbox_terminated`: the sandbox ended (or was ending) first;
	//   - `timeout`: the exec's `timeout` was reached;
	//   - `agent_unavailable`: the sandbox didn't confirm the start in time;
	//   - `cancelled`: killed with `SIGKILL` before its start was confirmed. If the
	//     start had in fact reached the sandbox, the exec moves on to what really ran,
	//     then exits from the kill;
	//   - `agent_error`: the sandbox returned an inconsistent answer.
	//
	// Any of "sandbox_terminated", "timeout", "agent_unavailable", "cancelled",
	// "agent_error".
	Reason ExecReason `json:"reason" api:"required"`
	// The sandbox it runs in.
	SandboxID string `json:"sandbox_id" api:"required"`
	// `starting` → `running` → `exited`. `failed`: the process was never confirmed
	// started (see `reason`: `sandbox_terminated`, `agent_unavailable`, `cancelled` or
	// `agent_error`). An `agent_unavailable` or `cancelled` exec can still move on to
	// `running`, `exited` or `terminated` if its start did reach the sandbox.
	// `terminated`: the process was stopped because the sandbox ended or the exec's
	// `timeout` was reached.
	//
	// Any of "starting", "running", "exited", "failed", "terminated".
	Status ExecStatus `json:"status" api:"required"`
	// Exec timeout in seconds, if set.
	Timeout int64 `json:"timeout" api:"required"`
	// Working directory: the one given, else the sandbox's. `null` when neither is
	// known: the sandbox was created without `workdir` and its image's wasn't read.
	Workdir string `json:"workdir" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Command     respjson.Field
		CreatedAt   respjson.Field
		Env         respjson.Field
		ExitCode    respjson.Field
		FinishedAt  respjson.Field
		Reason      respjson.Field
		SandboxID   respjson.Field
		Status      respjson.Field
		Timeout     respjson.Field
		Workdir     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Exec) RawJSON() string { return r.JSON.raw }
func (r *Exec) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why an exec is `failed` or `terminated`:
//
//   - `sandbox_terminated`: the sandbox ended (or was ending) first;
//   - `timeout`: the exec's `timeout` was reached;
//   - `agent_unavailable`: the sandbox didn't confirm the start in time;
//   - `cancelled`: killed with `SIGKILL` before its start was confirmed. If the
//     start had in fact reached the sandbox, the exec moves on to what really ran,
//     then exits from the kill;
//   - `agent_error`: the sandbox returned an inconsistent answer.
type ExecReason string

const (
	ExecReasonSandboxTerminated ExecReason = "sandbox_terminated"
	ExecReasonTimeout           ExecReason = "timeout"
	ExecReasonAgentUnavailable  ExecReason = "agent_unavailable"
	ExecReasonCancelled         ExecReason = "cancelled"
	ExecReasonAgentError        ExecReason = "agent_error"
)

type ExecRespData struct {
	// A process started in a sandbox. It keeps running when clients disconnect. Execs
	// live as long as their sandbox.
	Data Exec `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ExecRespData) RawJSON() string { return r.JSON.raw }
func (r *ExecRespData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `starting` → `running` → `exited`. `failed`: the process was never confirmed
// started (see `reason`: `sandbox_terminated`, `agent_unavailable`, `cancelled` or
// `agent_error`). An `agent_unavailable` or `cancelled` exec can still move on to
// `running`, `exited` or `terminated` if its start did reach the sandbox.
// `terminated`: the process was stopped because the sandbox ended or the exec's
// `timeout` was reached.
type ExecStatus string

const (
	ExecStatusStarting   ExecStatus = "starting"
	ExecStatusRunning    ExecStatus = "running"
	ExecStatusExited     ExecStatus = "exited"
	ExecStatusFailed     ExecStatus = "failed"
	ExecStatusTerminated ExecStatus = "terminated"
)

type AISandboxExecNewParams struct {
	// Argv to run, e.g. `["python", "train.py"]`: at most 4096 arguments, each at most
	// 131071 bytes in UTF-8, at most 1 MiB in total, with no NUL byte (else
	// `invalid_command`).
	Command []string `json:"command,omitzero" api:"required"`
	// Stop the process after this many seconds (status `terminated`, reason
	// `timeout`). Default: no limit. At most 2147483647 (about 68 years); it never
	// outlives the sandbox.
	Timeout param.Opt[int64] `json:"timeout,omitzero"`
	// Absolute working directory (else `invalid_workdir`). Defaults to the sandbox's
	// working directory.
	Workdir        param.Opt[string] `json:"workdir,omitzero"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Extra environment variables on top of the sandbox's environment. Same rules as
	// on create: POSIX names, no `TELNYX_SANDBOX_` prefix, size limits (else
	// `invalid_env`).
	Env map[string]string `json:"env,omitzero"`
	paramObj
}

func (r AISandboxExecNewParams) MarshalJSON() (data []byte, err error) {
	type shadow AISandboxExecNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AISandboxExecNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISandboxExecGetParams struct {
	SandboxID string `path:"sandbox_id" api:"required" json:"-"`
	// Seconds to wait for the exec to end. `0` (default) returns at once; the server
	// waits at most 10 s and clamps larger values.
	Wait param.Opt[int64] `query:"wait,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxExecGetParams]'s query parameters as `url.Values`.
func (r AISandboxExecGetParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxExecListParams struct {
	// Page number (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page (max 100).
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	// One or more statuses (repeat the parameter).
	Status []ExecStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxExecListParams]'s query parameters as
// `url.Values`.
func (r AISandboxExecListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxExecKillParams struct {
	SandboxID      string            `path:"sandbox_id" api:"required" json:"-"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	// Default `SIGKILL`.
	//
	// Any of "SIGTERM", "SIGKILL", "SIGINT", "SIGHUP", "SIGQUIT", "SIGUSR1",
	// "SIGUSR2".
	Signal AISandboxExecKillParamsSignal `json:"signal,omitzero"`
	paramObj
}

func (r AISandboxExecKillParams) MarshalJSON() (data []byte, err error) {
	type shadow AISandboxExecKillParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AISandboxExecKillParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Default `SIGKILL`.
type AISandboxExecKillParamsSignal string

const (
	AISandboxExecKillParamsSignalSigterm AISandboxExecKillParamsSignal = "SIGTERM"
	AISandboxExecKillParamsSignalSigkill AISandboxExecKillParamsSignal = "SIGKILL"
	AISandboxExecKillParamsSignalSigint  AISandboxExecKillParamsSignal = "SIGINT"
	AISandboxExecKillParamsSignalSighup  AISandboxExecKillParamsSignal = "SIGHUP"
	AISandboxExecKillParamsSignalSigquit AISandboxExecKillParamsSignal = "SIGQUIT"
	AISandboxExecKillParamsSignalSigusr1 AISandboxExecKillParamsSignal = "SIGUSR1"
	AISandboxExecKillParamsSignalSigusr2 AISandboxExecKillParamsSignal = "SIGUSR2"
)
