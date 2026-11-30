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

// Create, find, wait for, tag and terminate sandboxes, and close the main
// process's stdin.
//
// AISandboxStdinService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAISandboxStdinService] method instead.
type AISandboxStdinService struct {
	Options []option.RequestOption
}

// NewAISandboxStdinService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAISandboxStdinService(opts ...option.RequestOption) (r AISandboxStdinService) {
	r = AISandboxStdinService{}
	r.Options = opts
	return
}

// Sends EOF to the stdin of the sandbox's main process, as the attach WebSocket's
// `stdin_eof` message does: the process sees it once the input already accepted
// has been written. Disconnecting from the attach WebSocket never sends EOF.
// Closing it twice changes nothing.
func (r *AISandboxStdinService) Close(ctx context.Context, sandboxID string, body AISandboxStdinCloseParams, opts ...option.RequestOption) (res *SandboxRespData, err error) {
	if !param.IsOmitted(body.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", body.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/stdin/close", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type AISandboxStdinCloseParams struct {
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}
