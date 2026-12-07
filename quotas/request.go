// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package quotas

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"time"

	"github.com/nirvana-labs/nirvana-go/v3/internal/apijson"
	"github.com/nirvana-labs/nirvana-go/v3/internal/requestconfig"
	"github.com/nirvana-labs/nirvana-go/v3/option"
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

// Request for higher quota limits in one region, filed for Nirvana Labs to review.
type QuotaRequest struct {
	// Unique identifier for the quota request.
	ID string `json:"id" api:"required"`
	// When the request was filed.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Limits asked for.
	Limits []QuotaRequestLimit `json:"limits" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Limits      respjson.Field
		Region      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r QuotaRequest) RawJSON() string { return r.JSON.raw }
func (r *QuotaRequest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Limit asked for one quota dimension.
type QuotaRequestLimit struct {
	// Quota dimension, named after the quota response's field: compute_vcpu is
	// compute.vcpu, storage_object_gb is storage.object_storage, sandbox_vms is
	// sandboxes.vms.
	//
	// Any of "compute_vcpu", "compute_memory_gb", "networking_public_ips",
	// "networking_vpcs", "nks_node_pool_vcpu", "nks_node_pool_memory_gb",
	// "nks_public_ips", "nks_clusters", "storage_abs_gb", "storage_object_gb",
	// "sandbox_clusters", "sandbox_vcpu", "sandbox_memory_gb", "sandbox_vms".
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
// sandboxes.vms.
type QuotaRequestLimitDimension string

const (
	QuotaRequestLimitDimensionComputeVcpu         QuotaRequestLimitDimension = "compute_vcpu"
	QuotaRequestLimitDimensionComputeMemoryGB     QuotaRequestLimitDimension = "compute_memory_gb"
	QuotaRequestLimitDimensionNetworkingPublicIPs QuotaRequestLimitDimension = "networking_public_ips"
	QuotaRequestLimitDimensionNetworkingVPCs      QuotaRequestLimitDimension = "networking_vpcs"
	QuotaRequestLimitDimensionNKSNodePoolVcpu     QuotaRequestLimitDimension = "nks_node_pool_vcpu"
	QuotaRequestLimitDimensionNKSNodePoolMemoryGB QuotaRequestLimitDimension = "nks_node_pool_memory_gb"
	QuotaRequestLimitDimensionNKSPublicIPs        QuotaRequestLimitDimension = "nks_public_ips"
	QuotaRequestLimitDimensionNKSClusters         QuotaRequestLimitDimension = "nks_clusters"
	QuotaRequestLimitDimensionStorageABSGB        QuotaRequestLimitDimension = "storage_abs_gb"
	QuotaRequestLimitDimensionStorageObjectGB     QuotaRequestLimitDimension = "storage_object_gb"
	QuotaRequestLimitDimensionSandboxClusters     QuotaRequestLimitDimension = "sandbox_clusters"
	QuotaRequestLimitDimensionSandboxVcpu         QuotaRequestLimitDimension = "sandbox_vcpu"
	QuotaRequestLimitDimensionSandboxMemoryGB     QuotaRequestLimitDimension = "sandbox_memory_gb"
	QuotaRequestLimitDimensionSandboxVMs          QuotaRequestLimitDimension = "sandbox_vms"
)

// Limit asked for one quota dimension.
//
// The properties Dimension, Limit are required.
type QuotaRequestLimitParam struct {
	// Quota dimension, named after the quota response's field: compute_vcpu is
	// compute.vcpu, storage_object_gb is storage.object_storage, sandbox_vms is
	// sandboxes.vms.
	//
	// Any of "compute_vcpu", "compute_memory_gb", "networking_public_ips",
	// "networking_vpcs", "nks_node_pool_vcpu", "nks_node_pool_memory_gb",
	// "nks_public_ips", "nks_clusters", "storage_abs_gb", "storage_object_gb",
	// "sandbox_clusters", "sandbox_vcpu", "sandbox_memory_gb", "sandbox_vms".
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
