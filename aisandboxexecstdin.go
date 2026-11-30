// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
)

// Run commands in a running sandbox.
//
// AISandboxExecStdinService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAISandboxExecStdinService] method instead.
type AISandboxExecStdinService struct {
	Options []option.RequestOption
}

// NewAISandboxExecStdinService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAISandboxExecStdinService(opts ...option.RequestOption) (r AISandboxExecStdinService) {
	r = AISandboxExecStdinService{}
	r.Options = opts
	return
}

// Sends EOF to the exec's stdin, as the exec attach WebSocket's `stdin_eof`
// message does: the process sees it once the input already accepted has been
// written. Disconnecting never sends EOF; a process reading stdin keeps waiting
// until you call this. Closing it twice, or on an exec that ended, changes
// nothing.
//
// An exec still `starting` is started first. While your organization's sandboxes
// are disabled, that's refused with `sandboxes_disabled`.
func (r *AISandboxExecStdinService) Close(ctx context.Context, execID string, params AISandboxExecStdinCloseParams, opts ...option.RequestOption) (res *ExecRespData, err error) {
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
	path := fmt.Sprintf("ai/sandboxes/%s/execs/%s/stdin/close", url.PathEscape(params.SandboxID), url.PathEscape(execID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type AISandboxExecStdinCloseParams struct {
	SandboxID      string            `path:"sandbox_id" api:"required" json:"-"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}
