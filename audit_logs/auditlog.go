// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package audit_logs

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/nirvana-labs/nirvana-go/v3/internal/apijson"
	"github.com/nirvana-labs/nirvana-go/v3/internal/apiquery"
	"github.com/nirvana-labs/nirvana-go/v3/internal/requestconfig"
	"github.com/nirvana-labs/nirvana-go/v3/option"
	"github.com/nirvana-labs/nirvana-go/v3/packages/pagination"
	"github.com/nirvana-labs/nirvana-go/v3/packages/param"
	"github.com/nirvana-labs/nirvana-go/v3/packages/respjson"
	"github.com/nirvana-labs/nirvana-go/v3/shared"
)

// AuditLogService contains methods and other services that help with interacting
// with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAuditLogService] method instead.
type AuditLogService struct {
	Options []option.RequestOption
}

// NewAuditLogService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAuditLogService(opts ...option.RequestOption) (r AuditLogService) {
	r = AuditLogService{}
	r.Options = opts
	return
}

// List Audit Log entries for an organization. The total count is exact up to
// 10,000; a total of 10,001 means more than 10,000 entries match.
func (r *AuditLogService) List(ctx context.Context, query AuditLogListParams, opts ...option.RequestOption) (res *pagination.Cursor[AuditLog], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/audit_logs"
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

// List Audit Log entries for an organization. The total count is exact up to
// 10,000; a total of 10,001 means more than 10,000 entries match.
func (r *AuditLogService) ListAutoPaging(ctx context.Context, query AuditLogListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[AuditLog] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Get an Audit Log entry
func (r *AuditLogService) Get(ctx context.Context, auditLogID string, opts ...option.RequestOption) (res *AuditLog, err error) {
	opts = slices.Concat(r.Options, opts)
	if auditLogID == "" {
		err = errors.New("missing required audit_log_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/audit_logs/%s", auditLogID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Audit log entry.
type AuditLog struct {
	// Unique identifier for the audit log entry.
	ID string `json:"id" api:"required"`
	// The action that was performed.
	Action string `json:"action" api:"required"`
	// The entity that performed the action.
	Actor AuditLogActor `json:"actor" api:"required"`
	// Client IP address.
	ClientIP string `json:"client_ip" api:"required"`
	// When the action occurred.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// HTTP method of the request.
	Method string `json:"method" api:"required"`
	// Request path.
	Path string `json:"path" api:"required"`
	// HTTP status code of the response.
	StatusCode int64 `json:"status_code" api:"required"`
	// User agent string.
	UserAgent string `json:"user_agent" api:"required"`
	// The target resource of the action.
	Target AuditLogTarget `json:"target" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Action      respjson.Field
		Actor       respjson.Field
		ClientIP    respjson.Field
		CreatedAt   respjson.Field
		Method      respjson.Field
		Path        respjson.Field
		StatusCode  respjson.Field
		UserAgent   respjson.Field
		Target      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AuditLog) RawJSON() string { return r.JSON.raw }
func (r *AuditLog) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The entity that performed the action.
type AuditLogActor struct {
	// Unique identifier for the actor.
	ID string `json:"id" api:"required"`
	// Display name of the actor.
	Name string `json:"name" api:"required"`
	// Type of actor.
	//
	// Any of "user", "api_key".
	Type AuditLogType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Name        respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AuditLogActor) RawJSON() string { return r.JSON.raw }
func (r *AuditLogActor) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AuditLogList struct {
	Items []AuditLog `json:"items" api:"required"`
	// Pagination response details.
	Pagination shared.Pagination `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AuditLogList) RawJSON() string { return r.JSON.raw }
func (r *AuditLogList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The target resource of the action.
type AuditLogTarget struct {
	// Unique identifier for the target resource.
	ID string `json:"id" api:"required"`
	// Type of the target resource.
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AuditLogTarget) RawJSON() string { return r.JSON.raw }
func (r *AuditLogTarget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type of actor.
type AuditLogType string

const (
	AuditLogTypeUser   AuditLogType = "user"
	AuditLogTypeAPIKey AuditLogType = "api_key"
)

type AuditLogListParams struct {
	// Filter by recorded action
	Action param.Opt[string] `query:"action,omitzero" json:"-"`
	// Filter by the acting user or API key
	ActorID param.Opt[string] `query:"actor_id,omitzero" json:"-"`
	// Filter by client IP address, matched exactly
	ClientIP param.Opt[string] `query:"client_ip,omitzero" json:"-"`
	// Only entries at or before this RFC 3339 instant
	CreatedAtMax param.Opt[time.Time] `query:"created_at_max,omitzero" format:"date-time" json:"-"`
	// Only entries at or after this RFC 3339 instant
	CreatedAtMin param.Opt[time.Time] `query:"created_at_min,omitzero" format:"date-time" json:"-"`
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by HTTP method
	Method param.Opt[string] `query:"method,omitzero" json:"-"`
	// Filter by a case-insensitive substring of the request path
	Path param.Opt[string] `query:"path,omitzero" json:"-"`
	// Comma-separated sort terms in precedence order, each field:asc or field:desc.
	// Fields: created_at, status_code
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Only entries with a status code at or below this
	StatusCodeMax param.Opt[int64] `query:"status_code_max,omitzero" json:"-"`
	// Only entries with a status code at or above this, e.g. 400 for failures only
	StatusCodeMin param.Opt[int64] `query:"status_code_min,omitzero" json:"-"`
	// Filter by the resource acted on
	TargetID param.Opt[string] `query:"target_id,omitzero" json:"-"`
	// Filter by the kind of resource acted on
	TargetType param.Opt[string] `query:"target_type,omitzero" json:"-"`
	// Filter by the kind of actor that acted
	//
	// Any of "user", "api_key".
	ActorType AuditLogListParamsActorType `query:"actor_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AuditLogListParams]'s query parameters as `url.Values`.
func (r AuditLogListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by the kind of actor that acted
type AuditLogListParamsActorType string

const (
	AuditLogListParamsActorTypeUser   AuditLogListParamsActorType = "user"
	AuditLogListParamsActorTypeAPIKey AuditLogListParamsActorType = "api_key"
)
