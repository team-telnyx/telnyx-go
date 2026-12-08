// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"github.com/team-telnyx/telnyx-go/v4/option"
)

// ReportService contains methods and other services that help with interacting
// with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewReportService] method instead.
type ReportService struct {
	Options []option.RequestOption
	// Voice usage reports
	CdrUsageReports ReportCdrUsageReportService
	// Messaging usage reports
	MdrUsageReports ReportMdrUsageReportService
}

// NewReportService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewReportService(opts ...option.RequestOption) (r ReportService) {
	r = ReportService{}
	r.Options = opts
	r.CdrUsageReports = NewReportCdrUsageReportService(opts...)
	r.MdrUsageReports = NewReportMdrUsageReportService(opts...)
	return
}
