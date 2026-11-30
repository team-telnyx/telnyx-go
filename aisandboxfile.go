// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package telnyx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/team-telnyx/telnyx-go/v4/internal/apiform"
	"github.com/team-telnyx/telnyx-go/v4/internal/apijson"
	"github.com/team-telnyx/telnyx-go/v4/internal/apiquery"
	"github.com/team-telnyx/telnyx-go/v4/internal/requestconfig"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/team-telnyx/telnyx-go/v4/packages/pagination"
	"github.com/team-telnyx/telnyx-go/v4/packages/param"
	"github.com/team-telnyx/telnyx-go/v4/packages/respjson"
)

// Read, write, list and delete files inside a running sandbox.
//
// AISandboxFileService contains methods and other services that help with
// interacting with the telnyx API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAISandboxFileService] method instead.
type AISandboxFileService struct {
	Options []option.RequestOption
}

// NewAISandboxFileService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAISandboxFileService(opts ...option.RequestOption) (r AISandboxFileService) {
	r = AISandboxFileService{}
	r.Options = opts
	return
}

// Writes the raw request body to the file at `path`, whatever its `Content-Type`:
// `201` with the file's entry when it was created, `200` when it replaced one.
// **The file is replaced in one step:** readers see the whole old content or the
// whole new content, and a write that fails or is cut off (the client leaves, the
// body is too large, the time runs out) leaves the file exactly as it was. Missing
// parent directories are created (`0755`) once the whole body has arrived. A new
// file gets `0644`; a replaced one keeps its permission bits. A write through a
// symlink writes the file it points to and keeps the link, even when that file
// doesn't exist yet.
//
// **Permissions:** a write needs permission to write both the file and its
// directory (`permission_denied` otherwise: a file you own in a directory you
// can't write can still be changed with an exec), and a non-root writer becomes
// the replaced file's owner; root keeps the old owner. **Costs:** an overwrite
// needs room for both copies until the new one replaces the old; hard links to the
// old file keep the old content, and processes holding it open keep reading it.
// Files the sandbox mounts itself (`/etc/hosts`, `/etc/resolv.conf`,
// `/etc/hostname`) can't be replaced this way (`file_operation_failed`; use an
// exec).
//
// A directory at `path`, or something that's neither a file nor a directory (a
// device, FIFO or socket, which is kept), is `path_type_mismatch`; so is a `path`
// ending in `/`, or a parent that's a file. A `path` ending in `.` or `..`, or
// under the reserved `/.telnyx` directory, is `invalid_path`.
//
// **Size and time:** up to 64 MiB. A declared `Content-Length` over it is
// `file_too_large` before anything is sent to the sandbox; a body without one is
// refused as soon as it passes it. The body must be complete 2 s before the call's
// time budget ends: a body still arriving then is `408` (code 10008), and the file
// is unchanged. **A `503` after the whole body was sent may have written the
// file**; retrying writes the same content again, which is harmless.
//
// **With `directory=true`** and an empty body (else `400`): creates the directory
// at `path` with any missing parents, `201`, or `200` if a directory was already
// there; trailing slashes are ignored, and a file in the way is
// `path_type_mismatch`.
//
// Send an `Idempotency-Key`: a retry with the same key, path, flags and body gets
// the stored answer, and nothing is written again; a different request with it is
// `idempotency_key_reused`.
//
// `path` is absolute, at most 4096 bytes in UTF-8, and must be valid UTF-8 once
// percent-decoded; it's taken as the sandbox's kernel resolves it (`.`, `..` and
// `//` included). A path holding a NUL byte is `invalid_path`.
//
// The sandbox must be running (else `sandbox_not_running`); file calls keep
// working during the stop's grace period, so you can fetch results from a sandbox
// that's ending. They run as the sandbox's own user, with its permissions: what
// that user may not do, or a read-only file system, is `permission_denied`.
// Another refusal by the sandbox's file system (no space, a name too long, a busy
// file or mount point, a symlink loop, an I/O error) is `file_operation_failed`,
// with a fixed text naming the reason. File calls don't count as activity for
// `idle_timeout`.
//
// Each call has a 64 MiB limit and a time budget of about 12 s for its whole
// transfer, so a full-size file needs about 5.3 MiB/s between you and the API to
// read, and about 6.4 MiB/s to write (a write's body must arrive 2 s before the
// budget ends). Move larger data through Cloud Storage from an exec.
func (r *AISandboxFileService) New(ctx context.Context, sandboxID string, body io.Reader, params AISandboxFileNewParams, opts ...option.RequestOption) (res *AISandboxFileNewResponse, err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithRequestBody("application/octet-stream", body)}, opts...)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/files", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, nil, &res, opts...)
	return res, err
}

// **Without `list`:** downloads the file at `path` as raw bytes
// (`application/octet-stream`), following a symlink. Its length is declared in
// `Content-Length` before the content: **a response shorter than its
// `Content-Length` was cut** (the sandbox stopped answering, the file shrank while
// it was read, or the time budget ran out); retry. A file over 64 MiB is
// `file_too_large`, sent before any content. A directory is `path_type_mismatch`
// (list it with `list=true`), and so is anything that's neither a file nor a
// directory (a device, FIFO or socket). Files of at most 1 MiB, pseudo-files
// included (`/proc`, `/sys`), are read whole inside the sandbox first, so their
// real length is declared; reading a pseudo-file can use up to 64 MiB of the
// sandbox's own memory.
//
// **With `list=true`:** lists the directory at `path` (a symlink there is
// followed) as JSON, sorted by name in byte order and paged with `page[number]`
// and `page[size]`. `.` and `..` aren't listed; hidden entries are. Symlinks
// inside are listed as `symlink`, with their own size and time, never followed;
// devices, FIFOs and sockets are `other`. A directory with more than 100000
// entries is `directory_too_large`. Each page is a fresh listing, so entries can
// move between pages while the directory changes. Names that aren't valid UTF-8
// are shown with each invalid byte replaced by U+FFFD, so they can't be addressed
// through these endpoints (use an exec). Listing a file is `path_type_mismatch`.
//
// `path` is absolute, at most 4096 bytes in UTF-8, and must be valid UTF-8 once
// percent-decoded; it's taken as the sandbox's kernel resolves it (`.`, `..` and
// `//` included). A path holding a NUL byte is `invalid_path`.
//
// The sandbox must be running (else `sandbox_not_running`); file calls keep
// working during the stop's grace period, so you can fetch results from a sandbox
// that's ending. They run as the sandbox's own user, with its permissions: what
// that user may not do, or a read-only file system, is `permission_denied`.
// Another refusal by the sandbox's file system (no space, a name too long, a busy
// file or mount point, a symlink loop, an I/O error) is `file_operation_failed`,
// with a fixed text naming the reason. File calls don't count as activity for
// `idle_timeout`.
//
// Each call has a 64 MiB limit and a time budget of about 12 s for its whole
// transfer, so a full-size file needs about 5.3 MiB/s between you and the API to
// read, and about 6.4 MiB/s to write (a write's body must arrive 2 s before the
// budget ends). Move larger data through Cloud Storage from an exec.
func (r *AISandboxFileService) List(ctx context.Context, sandboxID string, query AISandboxFileListParams, opts ...option.RequestOption) (res *pagination.DefaultFlatPagination[FileEntry], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/files", url.PathEscape(sandboxID))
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

// **Without `list`:** downloads the file at `path` as raw bytes
// (`application/octet-stream`), following a symlink. Its length is declared in
// `Content-Length` before the content: **a response shorter than its
// `Content-Length` was cut** (the sandbox stopped answering, the file shrank while
// it was read, or the time budget ran out); retry. A file over 64 MiB is
// `file_too_large`, sent before any content. A directory is `path_type_mismatch`
// (list it with `list=true`), and so is anything that's neither a file nor a
// directory (a device, FIFO or socket). Files of at most 1 MiB, pseudo-files
// included (`/proc`, `/sys`), are read whole inside the sandbox first, so their
// real length is declared; reading a pseudo-file can use up to 64 MiB of the
// sandbox's own memory.
//
// **With `list=true`:** lists the directory at `path` (a symlink there is
// followed) as JSON, sorted by name in byte order and paged with `page[number]`
// and `page[size]`. `.` and `..` aren't listed; hidden entries are. Symlinks
// inside are listed as `symlink`, with their own size and time, never followed;
// devices, FIFOs and sockets are `other`. A directory with more than 100000
// entries is `directory_too_large`. Each page is a fresh listing, so entries can
// move between pages while the directory changes. Names that aren't valid UTF-8
// are shown with each invalid byte replaced by U+FFFD, so they can't be addressed
// through these endpoints (use an exec). Listing a file is `path_type_mismatch`.
//
// `path` is absolute, at most 4096 bytes in UTF-8, and must be valid UTF-8 once
// percent-decoded; it's taken as the sandbox's kernel resolves it (`.`, `..` and
// `//` included). A path holding a NUL byte is `invalid_path`.
//
// The sandbox must be running (else `sandbox_not_running`); file calls keep
// working during the stop's grace period, so you can fetch results from a sandbox
// that's ending. They run as the sandbox's own user, with its permissions: what
// that user may not do, or a read-only file system, is `permission_denied`.
// Another refusal by the sandbox's file system (no space, a name too long, a busy
// file or mount point, a symlink loop, an I/O error) is `file_operation_failed`,
// with a fixed text naming the reason. File calls don't count as activity for
// `idle_timeout`.
//
// Each call has a 64 MiB limit and a time budget of about 12 s for its whole
// transfer, so a full-size file needs about 5.3 MiB/s between you and the API to
// read, and about 6.4 MiB/s to write (a write's body must arrive 2 s before the
// budget ends). Move larger data through Cloud Storage from an exec.
func (r *AISandboxFileService) ListAutoPaging(ctx context.Context, sandboxID string, query AISandboxFileListParams, opts ...option.RequestOption) *pagination.DefaultFlatPaginationAutoPager[FileEntry] {
	return pagination.NewDefaultFlatPaginationAutoPager(r.List(ctx, sandboxID, query, opts...))
}

// Deletes the file, symlink or empty directory at `path`, `204`. A symlink is
// removed itself, never what it points to. A non-empty directory needs
// `recursive=true` (else `directory_not_empty`, and nothing is removed), which
// deletes it with everything under it without following symlinks. Trailing slashes
// are ignored. A missing path is `404`, a parent that's a file
// `path_type_mismatch`, and `/`, anything under the reserved `/.telnyx` directory,
// or a `path` ending in `.` or `..` is `invalid_path`.
//
// **A recursive delete that runs out of time** answers `503`, with part of the
// tree possibly removed; it goes on in the sandbox. A retry continues it, or, if
// it has finished meanwhile, answers `404`, even with the same `Idempotency-Key`:
// a `404` there means the delete is done.
//
// With an `Idempotency-Key`, a retry after the call completed gets the stored
// `204`, and nothing is deleted again. A retry that overlaps the first call may
// answer `404` for a path the first one deleted.
//
// `path` is absolute, at most 4096 bytes in UTF-8, and must be valid UTF-8 once
// percent-decoded; it's taken as the sandbox's kernel resolves it (`.`, `..` and
// `//` included). A path holding a NUL byte is `invalid_path`.
//
// The sandbox must be running (else `sandbox_not_running`); file calls keep
// working during the stop's grace period, so you can fetch results from a sandbox
// that's ending. They run as the sandbox's own user, with its permissions: what
// that user may not do, or a read-only file system, is `permission_denied`.
// Another refusal by the sandbox's file system (no space, a name too long, a busy
// file or mount point, a symlink loop, an I/O error) is `file_operation_failed`,
// with a fixed text naming the reason. File calls don't count as activity for
// `idle_timeout`.
//
// Each call has a 64 MiB limit and a time budget of about 12 s for its whole
// transfer, so a full-size file needs about 5.3 MiB/s between you and the API to
// read, and about 6.4 MiB/s to write (a write's body must arrive 2 s before the
// budget ends). Move larger data through Cloud Storage from an exec.
func (r *AISandboxFileService) DeleteAll(ctx context.Context, sandboxID string, params AISandboxFileDeleteAllParams, opts ...option.RequestOption) (err error) {
	if !param.IsOmitted(params.IdempotencyKey) {
		opts = append(opts, option.WithHeader("Idempotency-Key", fmt.Sprintf("%v", params.IdempotencyKey.Value)))
	}
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if sandboxID == "" {
		err = errors.New("missing required sandbox_id parameter")
		return err
	}
	path := fmt.Sprintf("ai/sandboxes/%s/files", url.PathEscape(sandboxID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, params, nil, opts...)
	return err
}

// A file or directory inside the sandbox.
type FileEntry struct {
	// Last modification time, by the sandbox's own clock, shown within years 1–9999.
	ModifiedAt time.Time `json:"modified_at" api:"required" format:"date-time"`
	// Base name, e.g. `out.txt`.
	Name string `json:"name" api:"required"`
	// Absolute path, e.g. `/app/out.txt`.
	Path string `json:"path" api:"required"`
	// The size the sandbox's file system reports for the entry itself, in bytes: a
	// file's length, a symlink's target string, a directory's own size (often 4096).
	SizeBytes int64 `json:"size_bytes" api:"required"`
	// What the path is: a regular `file`, a `directory`, a `symlink`, or `other` (a
	// device, FIFO or socket).
	//
	// Any of "file", "directory", "symlink", "other".
	Type FileEntryType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ModifiedAt  respjson.Field
		Name        respjson.Field
		Path        respjson.Field
		SizeBytes   respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileEntry) RawJSON() string { return r.JSON.raw }
func (r *FileEntry) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What the path is: a regular `file`, a `directory`, a `symlink`, or `other` (a
// device, FIFO or socket).
type FileEntryType string

const (
	FileEntryTypeFile      FileEntryType = "file"
	FileEntryTypeDirectory FileEntryType = "directory"
	FileEntryTypeSymlink   FileEntryType = "symlink"
	FileEntryTypeOther     FileEntryType = "other"
)

type AISandboxFileNewResponse struct {
	// A file or directory inside the sandbox.
	Data FileEntry `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AISandboxFileNewResponse) RawJSON() string { return r.JSON.raw }
func (r *AISandboxFileNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AISandboxFileNewParams struct {
	// Absolute path inside the sandbox, e.g. `/app/out.txt`, at most 4096 bytes in
	// UTF-8.
	Path string `query:"path" api:"required" json:"-"`
	// Create a directory at `path` (send an empty body).
	Directory      param.Opt[bool]   `query:"directory,omitzero" json:"-"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}

func (r AISandboxFileNewParams) MarshalMultipart() (data []byte, contentType string, err error) {
	buf := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(buf)
	err = apiform.MarshalRoot(r, writer)
	if err == nil {
		err = apiform.WriteExtras(writer, r.ExtraFields())
	}
	if err != nil {
		writer.Close()
		return nil, "", err
	}
	err = writer.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

// URLQuery serializes [AISandboxFileNewParams]'s query parameters as `url.Values`.
func (r AISandboxFileNewParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxFileListParams struct {
	// Absolute path inside the sandbox, e.g. `/app/out.txt`, at most 4096 bytes in
	// UTF-8.
	Path string `query:"path" api:"required" json:"-"`
	// List the directory at `path` instead.
	List param.Opt[bool] `query:"list,omitzero" json:"-"`
	// Page number (1-based).
	PageNumber param.Opt[int64] `query:"page[number],omitzero" json:"-"`
	// Number of items per page (max 100).
	PageSize param.Opt[int64] `query:"page[size],omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxFileListParams]'s query parameters as
// `url.Values`.
func (r AISandboxFileListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AISandboxFileDeleteAllParams struct {
	// Absolute path inside the sandbox, e.g. `/app/out.txt`, at most 4096 bytes in
	// UTF-8.
	Path string `query:"path" api:"required" json:"-"`
	// Also delete a non-empty directory's contents.
	Recursive      param.Opt[bool]   `query:"recursive,omitzero" json:"-"`
	IdempotencyKey param.Opt[string] `header:"Idempotency-Key,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AISandboxFileDeleteAllParams]'s query parameters as
// `url.Values`.
func (r AISandboxFileDeleteAllParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
