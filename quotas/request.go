// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package quotas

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

// RequestService contains methods and other services that help with interacting
// with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRequestService] method instead.
type RequestService struct {
	Options []option.RequestOption
}

// NewRequestService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewRequestService(opts ...option.RequestOption) (r RequestService) {
	r = RequestService{}
	r.Options = opts
	return
}

// Ask Nirvana Labs for higher quota limits in one region. Each limit asked for
// must be above the current limit. An organization can have one request per region
// waiting for review.
func (r *RequestService) New(ctx context.Context, body RequestNewParams, opts ...option.RequestOption) (res *QuotaRequest, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/quotas/requests"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List the organization's requests for higher quota limits, newest first.
func (r *RequestService) List(ctx context.Context, query RequestListParams, opts ...option.RequestOption) (res *pagination.Cursor[QuotaRequest], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/quotas/requests"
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

// List the organization's requests for higher quota limits, newest first.
func (r *RequestService) ListAutoPaging(ctx context.Context, query RequestListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[QuotaRequest] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Withdraw a request for higher quota limits that is waiting for review. Canceling
// a canceled request returns it unchanged. A request Nirvana Labs already approved
// or rejected can't be canceled.
func (r *RequestService) Cancel(ctx context.Context, requestID string, opts ...option.RequestOption) (res *QuotaRequest, err error) {
	opts = slices.Concat(r.Options, opts)
	if requestID == "" {
		err = errors.New("missing required request_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/quotas/requests/%s/cancel", requestID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Get one of the organization's requests for higher quota limits.
func (r *RequestService) Get(ctx context.Context, requestID string, opts ...option.RequestOption) (res *QuotaRequest, err error) {
	opts = slices.Concat(r.Options, opts)
	if requestID == "" {
		err = errors.New("missing required request_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/quotas/requests/%s", requestID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Request for higher quota limits in one region, filed for Nirvana Labs to review.
type QuotaRequest struct {
	// Unique identifier for the quota request.
	ID string `json:"id" api:"required"`
	// Limits set when the request was approved. They can be lower than those asked
	// for, and a dimension left out was not raised. Null unless the status is
	// "applied".
	ApprovedLimits []QuotaRequestLimit `json:"approved_limits" api:"required"`
	// When the request was filed.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When Nirvana Labs approved or rejected the request. Null while it is pending, or
	// when it was canceled.
	DecidedAt time.Time `json:"decided_at" api:"required" format:"date-time"`
	// What Nirvana Labs said about the decision. Null when there is no note.
	DecisionNote string `json:"decision_note" api:"required"`
	// Limits asked for.
	Limits []QuotaRequestLimit `json:"limits" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region" api:"required"`
	// "pending" while Nirvana Labs reviews the request. "applied" once it was approved
	// and the new limits are in force, "rejected" when it was turned down, and
	// "canceled" when the organization withdrew it. Every status but "pending" is
	// final.
	//
	// Any of "pending", "applied", "rejected", "canceled".
	Status QuotaRequestStatus `json:"status" api:"required"`
	// When the request last changed.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		ApprovedLimits respjson.Field
		CreatedAt      respjson.Field
		DecidedAt      respjson.Field
		DecisionNote   respjson.Field
		Limits         respjson.Field
		Region         respjson.Field
		Status         respjson.Field
		UpdatedAt      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QuotaRequest) RawJSON() string { return r.JSON.raw }
func (r *QuotaRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// "pending" while Nirvana Labs reviews the request. "applied" once it was approved
// and the new limits are in force, "rejected" when it was turned down, and
// "canceled" when the organization withdrew it. Every status but "pending" is
// final.
type QuotaRequestStatus string

const (
	QuotaRequestStatusPending  QuotaRequestStatus = "pending"
	QuotaRequestStatusApplied  QuotaRequestStatus = "applied"
	QuotaRequestStatusRejected QuotaRequestStatus = "rejected"
	QuotaRequestStatusCanceled QuotaRequestStatus = "canceled"
)

// Limit asked for one quota dimension.
type QuotaRequestLimit struct {
	// Quota dimension, named after the quota response's field: compute_vcpu is
	// compute.vcpu, storage_object_gb is storage.object_storage, sandbox_vms is
	// sandboxes.vms, storage_volume_snapshots is storage.volume_snapshots.
	//
	// Any of "compute_vcpu", "compute_memory_gb", "networking_public_ips",
	// "networking_vpcs", "nks_node_pool_vcpu", "nks_node_pool_memory_gb",
	// "nks_public_ips", "nks_clusters", "storage_abs_gb", "storage_object_gb",
	// "sandbox_clusters", "sandbox_vcpu", "sandbox_memory_gb", "sandbox_vms",
	// "storage_volume_snapshots".
	Dimension QuotaRequestLimitDimension `json:"dimension" api:"required"`
	// Limit asked for.
	Limit int64 `json:"limit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Dimension   respjson.Field
		Limit       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QuotaRequestLimit) RawJSON() string { return r.JSON.raw }
func (r *QuotaRequestLimit) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this QuotaRequestLimit to a QuotaRequestLimitParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// QuotaRequestLimitParam.Overrides()
func (r QuotaRequestLimit) ToParam() QuotaRequestLimitParam {
	return param.Override[QuotaRequestLimitParam](json.RawMessage(r.RawJSON()))
}

// Quota dimension, named after the quota response's field: compute_vcpu is
// compute.vcpu, storage_object_gb is storage.object_storage, sandbox_vms is
// sandboxes.vms, storage_volume_snapshots is storage.volume_snapshots.
type QuotaRequestLimitDimension string

const (
	QuotaRequestLimitDimensionComputeVcpu            QuotaRequestLimitDimension = "compute_vcpu"
	QuotaRequestLimitDimensionComputeMemoryGB        QuotaRequestLimitDimension = "compute_memory_gb"
	QuotaRequestLimitDimensionNetworkingPublicIPs    QuotaRequestLimitDimension = "networking_public_ips"
	QuotaRequestLimitDimensionNetworkingVPCs         QuotaRequestLimitDimension = "networking_vpcs"
	QuotaRequestLimitDimensionNKSNodePoolVcpu        QuotaRequestLimitDimension = "nks_node_pool_vcpu"
	QuotaRequestLimitDimensionNKSNodePoolMemoryGB    QuotaRequestLimitDimension = "nks_node_pool_memory_gb"
	QuotaRequestLimitDimensionNKSPublicIPs           QuotaRequestLimitDimension = "nks_public_ips"
	QuotaRequestLimitDimensionNKSClusters            QuotaRequestLimitDimension = "nks_clusters"
	QuotaRequestLimitDimensionStorageABSGB           QuotaRequestLimitDimension = "storage_abs_gb"
	QuotaRequestLimitDimensionStorageObjectGB        QuotaRequestLimitDimension = "storage_object_gb"
	QuotaRequestLimitDimensionSandboxClusters        QuotaRequestLimitDimension = "sandbox_clusters"
	QuotaRequestLimitDimensionSandboxVcpu            QuotaRequestLimitDimension = "sandbox_vcpu"
	QuotaRequestLimitDimensionSandboxMemoryGB        QuotaRequestLimitDimension = "sandbox_memory_gb"
	QuotaRequestLimitDimensionSandboxVMs             QuotaRequestLimitDimension = "sandbox_vms"
	QuotaRequestLimitDimensionStorageVolumeSnapshots QuotaRequestLimitDimension = "storage_volume_snapshots"
)

// Limit asked for one quota dimension.
//
// The properties Dimension, Limit are required.
type QuotaRequestLimitParam struct {
	// Quota dimension, named after the quota response's field: compute_vcpu is
	// compute.vcpu, storage_object_gb is storage.object_storage, sandbox_vms is
	// sandboxes.vms, storage_volume_snapshots is storage.volume_snapshots.
	//
	// Any of "compute_vcpu", "compute_memory_gb", "networking_public_ips",
	// "networking_vpcs", "nks_node_pool_vcpu", "nks_node_pool_memory_gb",
	// "nks_public_ips", "nks_clusters", "storage_abs_gb", "storage_object_gb",
	// "sandbox_clusters", "sandbox_vcpu", "sandbox_memory_gb", "sandbox_vms",
	// "storage_volume_snapshots".
	Dimension QuotaRequestLimitDimension `json:"dimension,omitzero" api:"required"`
	// Limit asked for.
	Limit int64 `json:"limit" api:"required"`
	paramObj
}

func (r QuotaRequestLimitParam) MarshalJSON() (data []byte, err error) {
	type shadow QuotaRequestLimitParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *QuotaRequestLimitParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type QuotaRequestList struct {
	Items []QuotaRequest `json:"items" api:"required"`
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
func (r QuotaRequestList) RawJSON() string { return r.JSON.raw }
func (r *QuotaRequestList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RequestNewParams struct {
	// Limits asked for, at most one per dimension. Each must be above the current
	// limit.
	Limits []QuotaRequestLimitParam `json:"limits,omitzero" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region,omitzero" api:"required"`
	paramObj
}

func (r RequestNewParams) MarshalJSON() (data []byte, err error) {
	type shadow RequestNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RequestNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RequestListParams struct {
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by region
	Region param.Opt[string] `query:"region,omitzero" json:"-"`
	// Comma-separated sort terms in precedence order, each field:asc or field:desc.
	// Fields: created_at, updated_at
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Filter by status
	//
	// Any of "pending", "applied", "rejected", "canceled".
	Status RequestListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RequestListParams]'s query parameters as `url.Values`.
func (r RequestListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by status
type RequestListParamsStatus string

const (
	RequestListParamsStatusPending  RequestListParamsStatus = "pending"
	RequestListParamsStatusApplied  RequestListParamsStatus = "applied"
	RequestListParamsStatusRejected RequestListParamsStatus = "rejected"
	RequestListParamsStatusCanceled RequestListParamsStatus = "canceled"
)
