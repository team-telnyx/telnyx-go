// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"net/http"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
)

// Statements on the whole organization that every request must pass while IAM is
// enabled, the owner's included.
//
// IamGuardrailService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamGuardrailService] method instead.
type IamGuardrailService struct {
	Options []option.RequestOption
	// Statements on the whole organization that every request must pass while IAM is
	// enabled, the owner's included.
	Statements IamGuardrailStatementService
}

// NewIamGuardrailService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamGuardrailService(opts ...option.RequestOption) (r IamGuardrailService) {
	r = IamGuardrailService{}
	r.Options = opts
	r.Statements = NewIamGuardrailStatementService(opts...)
	return
}

// Deletes every statement of the organization's guardrail, so the organization has
// no guardrail.
//
// Its action is `iam_guardrail.update`.
func (r *IamGuardrailService) DeleteAll(ctx context.Context, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "iam/guardrail"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}
