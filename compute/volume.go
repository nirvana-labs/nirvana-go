// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package compute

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
	"github.com/nirvana-labs/nirvana-go/v3/operations"
	"github.com/nirvana-labs/nirvana-go/v3/option"
	"github.com/nirvana-labs/nirvana-go/v3/packages/pagination"
	"github.com/nirvana-labs/nirvana-go/v3/packages/param"
	"github.com/nirvana-labs/nirvana-go/v3/packages/respjson"
	"github.com/nirvana-labs/nirvana-go/v3/shared"
)

// VolumeService contains methods and other services that help with interacting
// with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVolumeService] method instead.
type VolumeService struct {
	Options      []option.RequestOption
	Availability VolumeAvailabilityService
	Cost         VolumeCostService
	Snapshots    VolumeSnapshotService
}

// NewVolumeService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewVolumeService(opts ...option.RequestOption) (r VolumeService) {
	r = VolumeService{}
	r.Options = opts
	r.Availability = NewVolumeAvailabilityService(opts...)
	r.Cost = NewVolumeCostService(opts...)
	r.Snapshots = NewVolumeSnapshotService(opts...)
	return
}

// Create a Volume. Only data volumes can be created.
func (r *VolumeService) New(ctx context.Context, body VolumeNewParams, opts ...option.RequestOption) (res *operations.Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/compute/volumes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Update a Volume. Boot or data volumes can be updated.
func (r *VolumeService) Update(ctx context.Context, volumeID string, body VolumeUpdateParams, opts ...option.RequestOption) (res *operations.Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List all volumes
func (r *VolumeService) List(ctx context.Context, query VolumeListParams, opts ...option.RequestOption) (res *pagination.Cursor[Volume], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/compute/volumes"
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

// List all volumes
func (r *VolumeService) ListAutoPaging(ctx context.Context, query VolumeListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[Volume] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Delete a boot or data volume. Its snapshots are deleted before the volume.
func (r *VolumeService) Delete(ctx context.Context, volumeID string, opts ...option.RequestOption) (res *operations.Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Attach a volume to a VM
func (r *VolumeService) Attach(ctx context.Context, volumeID string, body VolumeAttachParams, opts ...option.RequestOption) (res *operations.Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s/attach", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Detach a volume from a VM
func (r *VolumeService) Detach(ctx context.Context, volumeID string, opts ...option.RequestOption) (res *operations.Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s/detach", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Get a Volume.
func (r *VolumeService) Get(ctx context.Context, volumeID string, opts ...option.RequestOption) (res *Volume, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Volume details.
type Volume struct {
	// Unique identifier for the Volume.
	ID string `json:"id" api:"required"`
	// When the Volume was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Volume kind.
	//
	// Any of "boot", "data".
	Kind VolumeKind `json:"kind" api:"required"`
	// Name of the Volume.
	Name string `json:"name" api:"required"`
	// Project ID the Volume belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region" api:"required"`
	// Size of the Volume in GB.
	Size int64 `json:"size" api:"required"`
	// Status of the resource.
	//
	// Any of "pending", "creating", "updating", "ready", "deleting", "deleted",
	// "error", "suspended".
	Status shared.ResourceStatus `json:"status" api:"required"`
	// Tags to attach to the Volume.
	Tags []string `json:"tags" api:"required"`
	// Type of the Volume.
	//
	// Any of "abs".
	Type VolumeType `json:"type" api:"required"`
	// When the Volume was updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// ID of the VM the Volume is attached to.
	VMID string `json:"vm_id" api:"required"`
	// Name of the VM the Volume is attached to.
	VMName string `json:"vm_name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Kind        respjson.Field
		Name        respjson.Field
		ProjectID   respjson.Field
		Region      respjson.Field
		Size        respjson.Field
		Status      respjson.Field
		Tags        respjson.Field
		Type        respjson.Field
		UpdatedAt   respjson.Field
		VMID        respjson.Field
		VMName      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Volume) RawJSON() string { return r.JSON.raw }
func (r *Volume) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Volume kind.
type VolumeKind string

const (
	VolumeKindBoot VolumeKind = "boot"
	VolumeKindData VolumeKind = "data"
)

type VolumeList struct {
	Items []Volume `json:"items" api:"required"`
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
func (r VolumeList) RawJSON() string { return r.JSON.raw }
func (r *VolumeList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Type of the Volume.
type VolumeType string

const (
	VolumeTypeABS VolumeType = "abs"
)

type VolumeNewParams struct {
	// Name of the Volume.
	Name string `json:"name" api:"required"`
	// Project ID the Volume belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region,omitzero" api:"required"`
	// Size of the Volume in GB.
	Size int64 `json:"size" api:"required"`
	// Type of the Volume.
	//
	// Any of "abs".
	Type VolumeType `json:"type,omitzero" api:"required"`
	// ID of a ready snapshot in the same region. Omit vm_id when restoring a snapshot.
	// The requested size must be at least the snapshot's size.
	SourceSnapshotID param.Opt[string] `json:"source_snapshot_id,omitzero" format:"uuid"`
	// ID of the VM the Volume is attached to.
	VMID param.Opt[string] `json:"vm_id,omitzero"`
	// Tags to attach to the Volume.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r VolumeNewParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VolumeUpdateParams struct {
	// Name of the Volume.
	Name param.Opt[string] `json:"name,omitzero"`
	// Size of the Volume in GB.
	Size param.Opt[int64] `json:"size,omitzero"`
	// Tags to attach to the Volume.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r VolumeUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VolumeListParams struct {
	// Project ID of resources to request
	ProjectID string `query:"project_id" api:"required" json:"-"`
	// Filter by whether the Volume is attached to a VM. Combine with vm_id and both
	// must hold.
	Attached param.Opt[bool] `query:"attached,omitzero" json:"-"`
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by a case-insensitive substring of the Volume name
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	// Filter by region
	Region param.Opt[string] `query:"region,omitzero" json:"-"`
	// Comma-separated sort terms in precedence order, each field:asc or field:desc.
	// Fields: created_at, updated_at, name, status, size
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Filter by the VM the Volume is attached to
	VMID param.Opt[string] `query:"vm_id,omitzero" json:"-"`
	// Filter by Volume kind
	//
	// Any of "boot", "data".
	Kind VolumeListParamsKind `query:"kind,omitzero" json:"-"`
	// Filter by Volume status
	//
	// Any of "pending", "creating", "updating", "ready", "deleting", "error".
	Status VolumeListParamsStatus `query:"status,omitzero" json:"-"`
	// Filter by tags. Repeat the parameter to require several tags; a Volume must
	// carry all of them.
	Tags []string `query:"tags,omitzero" json:"-"`
	// Filter by storage type
	//
	// Any of "abs".
	Type VolumeListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [VolumeListParams]'s query parameters as `url.Values`.
func (r VolumeListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by Volume kind
type VolumeListParamsKind string

const (
	VolumeListParamsKindBoot VolumeListParamsKind = "boot"
	VolumeListParamsKindData VolumeListParamsKind = "data"
)

// Filter by Volume status
type VolumeListParamsStatus string

const (
	VolumeListParamsStatusPending  VolumeListParamsStatus = "pending"
	VolumeListParamsStatusCreating VolumeListParamsStatus = "creating"
	VolumeListParamsStatusUpdating VolumeListParamsStatus = "updating"
	VolumeListParamsStatusReady    VolumeListParamsStatus = "ready"
	VolumeListParamsStatusDeleting VolumeListParamsStatus = "deleting"
	VolumeListParamsStatusError    VolumeListParamsStatus = "error"
)

// Filter by storage type
type VolumeListParamsType string

const (
	VolumeListParamsTypeABS VolumeListParamsType = "abs"
)

type VolumeAttachParams struct {
	// ID of the VM to attach the Volume to.
	VMID string `json:"vm_id" api:"required"`
	paramObj
}

func (r VolumeAttachParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeAttachParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeAttachParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
