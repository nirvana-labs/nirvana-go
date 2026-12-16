// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package operations

import (
	"context"
	"encoding/json"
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

// OperationService contains methods and other services that help with interacting
// with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOperationService] method instead.
type OperationService struct {
	Options []option.RequestOption
}

// NewOperationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewOperationService(opts ...option.RequestOption) (r OperationService) {
	r = OperationService{}
	r.Options = opts
	return
}

// List all operations
func (r *OperationService) List(ctx context.Context, query OperationListParams, opts ...option.RequestOption) (res *pagination.Cursor[Operation], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/operations"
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

// List all operations
func (r *OperationService) ListAutoPaging(ctx context.Context, query OperationListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[Operation] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Get details about a specific operation
func (r *OperationService) Get(ctx context.Context, operationID string, opts ...option.RequestOption) (res *Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	if operationID == "" {
		err = errors.New("missing required operation_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/operations/%s", operationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Operation details.
type Operation struct {
	// Unique identifier for the Operation.
	ID string `json:"id" api:"required"`
	// When the Operation was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Structured details about what an operation is changing.
	Details OperationDetails `json:"details" api:"required"`
	// Why the Operation failed. Null unless its status is failed, and for some
	// Operations that failed without a recorded reason.
	Error OperationError `json:"error" api:"required"`
	// Kind of Operation.
	//
	// Any of "vm", "volume", "vpc", "firewall_rule", "nks_cluster", "nks_node_pool",
	// "sandbox_cluster", "sandbox_vm", "bucket", "volume_snapshot".
	Kind OperationKind `json:"kind" api:"required"`
	// Project ID the Operation belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// ID of the resource that the Operation is acting on.
	ResourceID string `json:"resource_id" api:"required"`
	// Status of the Operation.
	//
	// Any of "pending", "running", "done", "failed", "unknown".
	Status OperationStatus `json:"status" api:"required"`
	// Type of Operation.
	//
	// Any of "create", "update", "delete", "restart", "pause", "resume".
	Type OperationType `json:"type" api:"required"`
	// When the Operation was updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Details     respjson.Field
		Error       respjson.Field
		Kind        respjson.Field
		ProjectID   respjson.Field
		ResourceID  respjson.Field
		Status      respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Operation) RawJSON() string { return r.JSON.raw }
func (r *Operation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the Operation failed. Null unless its status is failed, and for some
// Operations that failed without a recorded reason.
type OperationError struct {
	// Human-readable description of the error, including when the Operation may have
	// left the resource in an error state.
	Message string `json:"message" api:"required"`
	// Type of the error: the type a request failing with the same error returns, such
	// as QUOTA_EXCEEDED_ERROR; CAPACITY_UNAVAILABLE when the region didn't have the
	// capacity for the Operation, which may succeed later or in another region; or
	// UNEXPECTED_ERROR when the Operation failed for a reason other than the request
	// itself.
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OperationError) RawJSON() string { return r.JSON.raw }
func (r *OperationError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OperationChanges map[string]OperationFieldDiff

// Structured details about what an operation is changing.
type OperationDetails struct {
	// Map of changed field names to their from/to diffs. Keys depend on the parent
	// operation's kind+type.
	Changes OperationChanges `json:"changes" api:"required"`
	// Map of parameter names to the values that shape how the operation carries out
	// its changes. Keys depend on the parent operation's kind+type. Values are scalars
	// (string, number, boolean) or string arrays.
	Parameters map[string]OperationDetailsParameterUnion `json:"parameters"`
	// Map of result names to what the operation brought about, recorded as it runs.
	// Keys depend on the parent operation's kind+type. Values are scalars (string,
	// number, boolean) or string arrays.
	Results map[string]OperationDetailsResultUnion `json:"results"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Changes     respjson.Field
		Parameters  respjson.Field
		Results     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OperationDetails) RawJSON() string { return r.JSON.raw }
func (r *OperationDetails) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OperationDetailsParameterUnion contains all possible properties and values from
// [string], [float64], [bool], [[]string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OperationDetailsParameterUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		raw           string
	} `json:"-"`
}

func (u OperationDetailsParameterUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationDetailsParameterUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationDetailsParameterUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationDetailsParameterUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OperationDetailsParameterUnion) RawJSON() string { return u.JSON.raw }

func (r *OperationDetailsParameterUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OperationDetailsResultUnion contains all possible properties and values from
// [string], [float64], [bool], [[]string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OperationDetailsResultUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		raw           string
	} `json:"-"`
}

func (u OperationDetailsResultUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationDetailsResultUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationDetailsResultUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationDetailsResultUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OperationDetailsResultUnion) RawJSON() string { return u.JSON.raw }

func (r *OperationDetailsResultUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// A single field's before/after pair on an operation. Values are scalars (string,
// number, boolean) or string arrays.
type OperationFieldDiff struct {
	// Previous value.
	From OperationFieldDiffFromUnion `json:"from" api:"required"`
	// New value.
	To OperationFieldDiffToUnion `json:"to" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		From        respjson.Field
		To          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OperationFieldDiff) RawJSON() string { return r.JSON.raw }
func (r *OperationFieldDiff) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OperationFieldDiffFromUnion contains all possible properties and values from
// [string], [float64], [bool], [[]string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OperationFieldDiffFromUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		raw           string
	} `json:"-"`
}

func (u OperationFieldDiffFromUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationFieldDiffFromUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationFieldDiffFromUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationFieldDiffFromUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OperationFieldDiffFromUnion) RawJSON() string { return u.JSON.raw }

func (r *OperationFieldDiffFromUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// OperationFieldDiffToUnion contains all possible properties and values from
// [string], [float64], [bool], [[]string].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfString OfFloat OfBool OfStringArray]
type OperationFieldDiffToUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfString string `json:",inline"`
	// This field will be present if the value is a [float64] instead of an object.
	OfFloat float64 `json:",inline"`
	// This field will be present if the value is a [bool] instead of an object.
	OfBool bool `json:",inline"`
	// This field will be present if the value is a [[]string] instead of an object.
	OfStringArray []string `json:",inline"`
	JSON          struct {
		OfString      respjson.Field
		OfFloat       respjson.Field
		OfBool        respjson.Field
		OfStringArray respjson.Field
		raw           string
	} `json:"-"`
}

func (u OperationFieldDiffToUnion) AsString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationFieldDiffToUnion) AsFloat() (v float64) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationFieldDiffToUnion) AsBool() (v bool) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u OperationFieldDiffToUnion) AsStringArray() (v []string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u OperationFieldDiffToUnion) RawJSON() string { return u.JSON.raw }

func (r *OperationFieldDiffToUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Kind of Operation.
type OperationKind string

const (
	OperationKindVM             OperationKind = "vm"
	OperationKindVolume         OperationKind = "volume"
	OperationKindVPC            OperationKind = "vpc"
	OperationKindFirewallRule   OperationKind = "firewall_rule"
	OperationKindNKSCluster     OperationKind = "nks_cluster"
	OperationKindNKSNodePool    OperationKind = "nks_node_pool"
	OperationKindSandboxCluster OperationKind = "sandbox_cluster"
	OperationKindSandboxVM      OperationKind = "sandbox_vm"
	OperationKindBucket         OperationKind = "bucket"
	OperationKindVolumeSnapshot OperationKind = "volume_snapshot"
)

type OperationList struct {
	Items []Operation `json:"items" api:"required"`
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
func (r OperationList) RawJSON() string { return r.JSON.raw }
func (r *OperationList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the Operation.
type OperationStatus string

const (
	OperationStatusPending OperationStatus = "pending"
	OperationStatusRunning OperationStatus = "running"
	OperationStatusDone    OperationStatus = "done"
	OperationStatusFailed  OperationStatus = "failed"
	OperationStatusUnknown OperationStatus = "unknown"
)

// Type of Operation.
type OperationType string

const (
	OperationTypeCreate  OperationType = "create"
	OperationTypeUpdate  OperationType = "update"
	OperationTypeDelete  OperationType = "delete"
	OperationTypeRestart OperationType = "restart"
	OperationTypePause   OperationType = "pause"
	OperationTypeResume  OperationType = "resume"
)

type OperationListParams struct {
	// Project ID of resources to request
	ProjectID string `query:"project_id" api:"required" json:"-"`
	// Only operations started at or before this RFC 3339 instant
	CreatedAtMax param.Opt[time.Time] `query:"created_at_max,omitzero" format:"date-time" json:"-"`
	// Only operations started at or after this RFC 3339 instant
	CreatedAtMin param.Opt[time.Time] `query:"created_at_min,omitzero" format:"date-time" json:"-"`
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by the resource the operation acts on
	ResourceID param.Opt[string] `query:"resource_id,omitzero" json:"-"`
	// Comma-separated sort terms in precedence order, each field:asc or field:desc.
	// Fields: created_at, updated_at
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Filter by the kind of resource the operation acts on
	//
	// Any of "vm", "volume", "vpc", "firewall_rule", "connect_connection",
	// "nks_cluster", "nks_node_pool", "nks_load_balancer", "nks_node",
	// "sandbox_cluster", "sandbox_vm", "bucket".
	Kind OperationListParamsKind `query:"kind,omitzero" json:"-"`
	// Filter by operation status
	//
	// Any of "pending", "running", "done", "failed", "unknown".
	Status OperationListParamsStatus `query:"status,omitzero" json:"-"`
	// Filter by operation type
	//
	// Any of "create", "update", "delete", "restart", "pause", "resume".
	Type OperationListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OperationListParams]'s query parameters as `url.Values`.
func (r OperationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by the kind of resource the operation acts on
type OperationListParamsKind string

const (
	OperationListParamsKindVM                OperationListParamsKind = "vm"
	OperationListParamsKindVolume            OperationListParamsKind = "volume"
	OperationListParamsKindVPC               OperationListParamsKind = "vpc"
	OperationListParamsKindFirewallRule      OperationListParamsKind = "firewall_rule"
	OperationListParamsKindConnectConnection OperationListParamsKind = "connect_connection"
	OperationListParamsKindNKSCluster        OperationListParamsKind = "nks_cluster"
	OperationListParamsKindNKSNodePool       OperationListParamsKind = "nks_node_pool"
	OperationListParamsKindNKSLoadBalancer   OperationListParamsKind = "nks_load_balancer"
	OperationListParamsKindNKSNode           OperationListParamsKind = "nks_node"
	OperationListParamsKindSandboxCluster    OperationListParamsKind = "sandbox_cluster"
	OperationListParamsKindSandboxVM         OperationListParamsKind = "sandbox_vm"
	OperationListParamsKindBucket            OperationListParamsKind = "bucket"
)

// Filter by operation status
type OperationListParamsStatus string

const (
	OperationListParamsStatusPending OperationListParamsStatus = "pending"
	OperationListParamsStatusRunning OperationListParamsStatus = "running"
	OperationListParamsStatusDone    OperationListParamsStatus = "done"
	OperationListParamsStatusFailed  OperationListParamsStatus = "failed"
	OperationListParamsStatusUnknown OperationListParamsStatus = "unknown"
)

// Filter by operation type
type OperationListParamsType string

const (
	OperationListParamsTypeCreate  OperationListParamsType = "create"
	OperationListParamsTypeUpdate  OperationListParamsType = "update"
	OperationListParamsTypeDelete  OperationListParamsType = "delete"
	OperationListParamsTypeRestart OperationListParamsType = "restart"
	OperationListParamsTypePause   OperationListParamsType = "pause"
	OperationListParamsTypeResume  OperationListParamsType = "resume"
)
