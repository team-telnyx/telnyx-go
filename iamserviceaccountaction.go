// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
)

// Principals for workloads, such as servers, pipelines, and integrations.
//
// IamServiceAccountActionService contains methods and other services that help
// with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamServiceAccountActionService] method instead.
type IamServiceAccountActionService struct {
	Options []option.RequestOption
}

// NewIamServiceAccountActionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewIamServiceAccountActionService(opts ...option.RequestOption) (r IamServiceAccountActionService) {
	r = IamServiceAccountActionService{}
	r.Options = opts
	return
}

// Sets a service account to `inactive` and deactivates every active token it
// holds, so none of them authenticates until the service account is enabled and
// each token is activated again.
//
// Its action is `service_accounts.disable`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountActionService) Disable(ctx context.Context, id string, opts ...option.RequestOption) (res *IamServiceAccountResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/actions/disable", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Sets a service account back to `active`. Its tokens keep their status, so a
// token that was deactivated, including by
// `POST /v2/iam/service_accounts/{id}/actions/disable`, stays `inactive` until it
// is activated.
//
// Its action is `service_accounts.enable`. The organization owner can always call
// this endpoint. Once the organization has enabled IAM, so can a user whose roles
// allow the action. Service account tokens get `403`.
func (r *IamServiceAccountActionService) Enable(ctx context.Context, id string, opts ...option.RequestOption) (res *IamServiceAccountResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/actions/enable", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}
