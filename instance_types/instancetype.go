// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package instance_types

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

// InstanceTypeService contains methods and other services that help with
// interacting with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewInstanceTypeService] method instead.
type InstanceTypeService struct {
	Options []option.RequestOption
}

// NewInstanceTypeService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewInstanceTypeService(opts ...option.RequestOption) (r InstanceTypeService) {
	r = InstanceTypeService{}
	r.Options = opts
	return
}

// List instance types
func (r *InstanceTypeService) List(ctx context.Context, query InstanceTypeListParams, opts ...option.RequestOption) (res *pagination.Cursor[InstanceType], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/instance_types"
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

// List instance types
func (r *InstanceTypeService) ListAutoPaging(ctx context.Context, query InstanceTypeListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[InstanceType] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Get an instance type by region and name
func (r *InstanceTypeService) Get(ctx context.Context, region InstanceTypeGetParamsRegion, name string, opts ...option.RequestOption) (res *InstanceType, err error) {
	opts = slices.Concat(r.Options, opts)
	if name == "" {
		err = errors.New("missing required name parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/instance_types/%v/%s", region, name)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Instance type.
type InstanceType struct {
	// Whether the region has room right now for a VM or NKS node of this Instance
	// Type. Capacity changes as resources are created and deleted, so this is a hint:
	// a create can still be refused for lack of resources.
	Available bool   `json:"available" api:"required"`
	Chipset   string `json:"chipset" api:"required"`
	// When the Instance Type was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	Family    string    `json:"family" api:"required"`
	MemoryGB  int64     `json:"memory_gb" api:"required"`
	Name      string    `json:"name" api:"required"`
	// Network bandwidth in Gbps.
	NetworkBandwidthGbps float64 `json:"network_bandwidth_gbps" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region" api:"required"`
	// Whether the organization has to add funds before it can create a VM, NKS node,
	// Agent Cluster node or Agent Sandbox of this Instance Type. Larger Instance Types
	// need it while the organization is held to the credit limits.
	RequiresPayment bool   `json:"requires_payment" api:"required"`
	Series          string `json:"series" api:"required"`
	// When the Instance Type was updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	Vcpu      int64     `json:"vcpu" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Available            respjson.Field
		Chipset              respjson.Field
		CreatedAt            respjson.Field
		Family               respjson.Field
		MemoryGB             respjson.Field
		Name                 respjson.Field
		NetworkBandwidthGbps respjson.Field
		Region               respjson.Field
		RequiresPayment      respjson.Field
		Series               respjson.Field
		UpdatedAt            respjson.Field
		Vcpu                 respjson.Field
		ExtraFields          map[string]respjson.Field
		raw                  string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r InstanceType) RawJSON() string { return r.JSON.raw }
func (r *InstanceType) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InstanceTypeList struct {
	Items []InstanceType `json:"items" api:"required"`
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
func (r InstanceTypeList) RawJSON() string { return r.JSON.raw }
func (r *InstanceTypeList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type InstanceTypeListParams struct {
	// Filter by chipset
	Chipset param.Opt[string] `query:"chipset,omitzero" json:"-"`
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Filter by family
	Family param.Opt[string] `query:"family,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Only Instance Types with at most this much memory, in GB
	MemoryGBMax param.Opt[int64] `query:"memory_gb_max,omitzero" json:"-"`
	// Only Instance Types with at least this much memory, in GB
	MemoryGBMin param.Opt[int64] `query:"memory_gb_min,omitzero" json:"-"`
	// Filter by a case-insensitive substring of the Instance Type name
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	// Only Instance Types with at most this much network bandwidth, in Gbps
	NetworkBandwidthGbpsMax param.Opt[float64] `query:"network_bandwidth_gbps_max,omitzero" json:"-"`
	// Only Instance Types with at least this much network bandwidth, in Gbps
	NetworkBandwidthGbpsMin param.Opt[float64] `query:"network_bandwidth_gbps_min,omitzero" json:"-"`
	// Filter by region
	Region param.Opt[string] `query:"region,omitzero" json:"-"`
	// Filter by series
	Series param.Opt[string] `query:"series,omitzero" json:"-"`
	// Comma-separated sort terms in precedence order, each field:asc or field:desc.
	// Fields: series, family, name, vcpu, memory_gb, network_bandwidth_gbps
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Only Instance Types with at most this many vCPUs
	VcpuMax param.Opt[int64] `query:"vcpu_max,omitzero" json:"-"`
	// Only Instance Types with at least this many vCPUs
	VcpuMin param.Opt[int64] `query:"vcpu_min,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [InstanceTypeListParams]'s query parameters as `url.Values`.
func (r InstanceTypeListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type InstanceTypeGetParamsRegion string

const (
	InstanceTypeGetParamsRegionUsSva2 InstanceTypeGetParamsRegion = "us-sva-2"
	InstanceTypeGetParamsRegionUsWdc1 InstanceTypeGetParamsRegion = "us-wdc-1"
)
