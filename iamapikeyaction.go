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
)

// The API keys of every user of the organization, the owner's included.
//
// IamAPIKeyActionService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamAPIKeyActionService] method instead.
type IamAPIKeyActionService struct {
	Options []option.RequestOption
}

// NewIamAPIKeyActionService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewIamAPIKeyActionService(opts ...option.RequestOption) (r IamAPIKeyActionService) {
	r = IamAPIKeyActionService{}
	r.Options = opts
	return
}

// Sets an API key of any user of the organization to `active`, so it authenticates
// again. An expired key cannot be activated and answers `422`.
//
// Its action is `organization_api_keys.activate`. The organization owner can
// always call this endpoint. Once the organization has enabled IAM, so can a user
// whose roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyActionService) Activate(ctx context.Context, id string, opts ...option.RequestOption) (res *IamAPIKeyResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/api_keys/%s/actions/activate", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Sets an API key of any user of the organization to `inactive`, so it stops
// authenticating until it is activated again. An expired key answers `422`.
//
// Its action is `organization_api_keys.deactivate`. The organization owner can
// always call this endpoint. Once the organization has enabled IAM, so can a user
// whose roles allow the action. Service account tokens get `403`.
func (r *IamAPIKeyActionService) Deactivate(ctx context.Context, id string, opts ...option.RequestOption) (res *IamAPIKeyResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/api_keys/%s/actions/deactivate", url.PathEscape(id))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}
