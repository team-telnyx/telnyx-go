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

// The credentials a service account authenticates with.
//
// IamServiceAccountTokenActionService contains methods and other services that
// help with interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewIamServiceAccountTokenActionService] method instead.
type IamServiceAccountTokenActionService struct {
	Options []option.RequestOption
}

// NewIamServiceAccountTokenActionService generates a new service that applies the
// given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewIamServiceAccountTokenActionService(opts ...option.RequestOption) (r IamServiceAccountTokenActionService) {
	r = IamServiceAccountTokenActionService{}
	r.Options = opts
	return
}

// Sets a token to `active`. The service account must be active. A token
// authenticates while it is `active`, its service account is `active`, and it has
// not expired.
//
// Its action is `service_account_tokens.activate`. The organization owner can
// always call this endpoint. Once the organization has enabled IAM, so can a user
// whose roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenActionService) Activate(ctx context.Context, tokenID string, body IamServiceAccountTokenActionActivateParams, opts ...option.RequestOption) (res *IamServiceAccountTokenResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if tokenID == "" {
		err = errors.New("missing required token_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/tokens/%s/actions/activate", body.ID, url.PathEscape(tokenID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Sets a token to `inactive`, so it stops authenticating until it is activated
// again. The service account must be active. To stop every token of a service
// account at once, disable the service account.
//
// Its action is `service_account_tokens.deactivate`. The organization owner can
// always call this endpoint. Once the organization has enabled IAM, so can a user
// whose roles allow the action. Service account tokens get `403`.
func (r *IamServiceAccountTokenActionService) Deactivate(ctx context.Context, tokenID string, body IamServiceAccountTokenActionDeactivateParams, opts ...option.RequestOption) (res *IamServiceAccountTokenResponse, err error) {
	opts = slices.Concat(r.Options, opts)
	if body.ID == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	if tokenID == "" {
		err = errors.New("missing required token_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("iam/service_accounts/%s/tokens/%s/actions/deactivate", body.ID, url.PathEscape(tokenID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

type IamServiceAccountTokenActionActivateParams struct {
	ID string `path:"id" api:"required" format:"uuid" json:"-"`
	paramObj
}

type IamServiceAccountTokenActionDeactivateParams struct {
	ID string `path:"id" api:"required" format:"uuid" json:"-"`
	paramObj
}
