// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package usage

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

// UsageService contains methods and other services that help with interacting with
// the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewUsageService] method instead.
type UsageService struct {
	Options []option.RequestOption
}

// NewUsageService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewUsageService(opts ...option.RequestOption) (r UsageService) {
	r = UsageService{}
	r.Options = opts
	return
}

// List per-resource usage records for the current organization. Each item is one
// resource with its nested dimension history (active and closed segments).
func (r *UsageService) List(ctx context.Context, query UsageListParams, opts ...option.RequestOption) (res *pagination.Cursor[Usage], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/usage"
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

// List per-resource usage records for the current organization. Each item is one
// resource with its nested dimension history (active and closed segments).
func (r *UsageService) ListAutoPaging(ctx context.Context, query UsageListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[Usage] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Get the usage record for a single resource (metadata plus dimension history) for
// the current organization.
func (r *UsageService) Get(ctx context.Context, resourceID string, opts ...option.RequestOption) (res *Usage, err error) {
	opts = slices.Concat(r.Options, opts)
	if resourceID == "" {
		err = errors.New("missing required resource_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/usage/%s", resourceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Usage record for a single metered resource.
type Usage struct {
	Dimensions []UsageDimension `json:"dimensions" api:"required"`
	EndedAt    string           `json:"ended_at" api:"required"`
	ProjectID  string           `json:"project_id" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region     shared.RegionName `json:"region" api:"required"`
	ResourceID string            `json:"resource_id" api:"required"`
	// Kind of metered resource a ledger row belongs to.
	//
	// Any of "vm", "volume", "vpc", "nks_cluster", "nks_node_pool",
	// "nks_load_balancer", "object_storage_user", "sandbox_cluster", "sandbox_vm",
	// "sandbox", "volume_snapshot".
	ResourceType UsageResourceType `json:"resource_type" api:"required"`
	StartedAt    string            `json:"started_at" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Dimensions   respjson.Field
		EndedAt      respjson.Field
		ProjectID    respjson.Field
		Region       respjson.Field
		ResourceID   respjson.Field
		ResourceType respjson.Field
		StartedAt    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Usage) RawJSON() string { return r.JSON.raw }
func (r *Usage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Top-level dimension entry; bundle heads expand via children.
type UsageDimension struct {
	ID        string               `json:"id" api:"required"`
	Dimension string               `json:"dimension" api:"required"`
	EndedAt   string               `json:"ended_at" api:"required"`
	Quantity  int64                `json:"quantity" api:"required"`
	StartedAt string               `json:"started_at" api:"required"`
	Children  []UsageDimensionLeaf `json:"children"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Dimension   respjson.Field
		EndedAt     respjson.Field
		Quantity    respjson.Field
		StartedAt   respjson.Field
		Children    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageDimension) RawJSON() string { return r.JSON.raw }
func (r *UsageDimension) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// One ledger segment for a (resource, dimension) pair.
type UsageDimensionLeaf struct {
	ID        string `json:"id" api:"required"`
	Dimension string `json:"dimension" api:"required"`
	EndedAt   string `json:"ended_at" api:"required"`
	Quantity  int64  `json:"quantity" api:"required"`
	StartedAt string `json:"started_at" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Dimension   respjson.Field
		EndedAt     respjson.Field
		Quantity    respjson.Field
		StartedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r UsageDimensionLeaf) RawJSON() string { return r.JSON.raw }
func (r *UsageDimensionLeaf) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type UsageList struct {
	Items []Usage `json:"items" api:"required"`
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
func (r UsageList) RawJSON() string { return r.JSON.raw }
func (r *UsageList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Kind of metered resource a ledger row belongs to.
type UsageResourceType string

const (
	UsageResourceTypeVM                UsageResourceType = "vm"
	UsageResourceTypeVolume            UsageResourceType = "volume"
	UsageResourceTypeVPC               UsageResourceType = "vpc"
	UsageResourceTypeNKSCluster        UsageResourceType = "nks_cluster"
	UsageResourceTypeNKSNodePool       UsageResourceType = "nks_node_pool"
	UsageResourceTypeNKSLoadBalancer   UsageResourceType = "nks_load_balancer"
	UsageResourceTypeObjectStorageUser UsageResourceType = "object_storage_user"
	UsageResourceTypeSandboxCluster    UsageResourceType = "sandbox_cluster"
	UsageResourceTypeSandboxVM         UsageResourceType = "sandbox_vm"
	UsageResourceTypeSandbox           UsageResourceType = "sandbox"
	UsageResourceTypeVolumeSnapshot    UsageResourceType = "volume_snapshot"
)

type UsageListParams struct {
	// Only resources metered at or before this RFC 3339 instant
	ActiveAtMax param.Opt[time.Time] `query:"active_at_max,omitzero" format:"date-time" json:"-"`
	// Only resources metered at or after this RFC 3339 instant; a window a usage row
	// must overlap
	ActiveAtMin param.Opt[time.Time] `query:"active_at_min,omitzero" format:"date-time" json:"-"`
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Only resources with usage in this dimension
	Dimension param.Opt[string] `query:"dimension,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by region
	Region param.Opt[string] `query:"region,omitzero" json:"-"`
	// Filter by a single resource
	ResourceID param.Opt[string] `query:"resource_id,omitzero" json:"-"`
	// Sort term as field:asc or field:desc. Field: created_at, the resource's earliest
	// usage row matching the filters
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Filter by metered resource kind
	//
	// Any of "vm", "volume", "vpc", "nks_cluster", "nks_node_pool",
	// "nks_load_balancer", "object_storage_user", "sandbox_cluster", "sandbox_vm",
	// "sandbox".
	ResourceType UsageListParamsResourceType `query:"resource_type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [UsageListParams]'s query parameters as `url.Values`.
func (r UsageListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by metered resource kind
type UsageListParamsResourceType string

const (
	UsageListParamsResourceTypeVM                UsageListParamsResourceType = "vm"
	UsageListParamsResourceTypeVolume            UsageListParamsResourceType = "volume"
	UsageListParamsResourceTypeVPC               UsageListParamsResourceType = "vpc"
	UsageListParamsResourceTypeNKSCluster        UsageListParamsResourceType = "nks_cluster"
	UsageListParamsResourceTypeNKSNodePool       UsageListParamsResourceType = "nks_node_pool"
	UsageListParamsResourceTypeNKSLoadBalancer   UsageListParamsResourceType = "nks_load_balancer"
	UsageListParamsResourceTypeObjectStorageUser UsageListParamsResourceType = "object_storage_user"
	UsageListParamsResourceTypeSandboxCluster    UsageListParamsResourceType = "sandbox_cluster"
	UsageListParamsResourceTypeSandboxVM         UsageListParamsResourceType = "sandbox_vm"
	UsageListParamsResourceTypeSandbox           UsageListParamsResourceType = "sandbox"
)
