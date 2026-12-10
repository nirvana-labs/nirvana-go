// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package compute

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/nirvana-labs/nirvana-go/v3/internal/apijson"
	"github.com/nirvana-labs/nirvana-go/v3/internal/requestconfig"
	"github.com/nirvana-labs/nirvana-go/v3/operations"
	"github.com/nirvana-labs/nirvana-go/v3/option"
	"github.com/nirvana-labs/nirvana-go/v3/packages/param"
	"github.com/nirvana-labs/nirvana-go/v3/packages/respjson"
	"github.com/nirvana-labs/nirvana-go/v3/shared"
)

// VolumeSnapshotService contains methods and other services that help with
// interacting with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVolumeSnapshotService] method instead.
type VolumeSnapshotService struct {
	Options []option.RequestOption
}

// NewVolumeSnapshotService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVolumeSnapshotService(opts ...option.RequestOption) (r VolumeSnapshotService) {
	r = VolumeSnapshotService{}
	r.Options = opts
	return
}

// Take a snapshot of a Volume. The Volume must be ready. A Volume can have up to
// 10 snapshots.
func (r *VolumeSnapshotService) New(ctx context.Context, volumeID string, body VolumeSnapshotNewParams, opts ...option.RequestOption) (res *operations.Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s/snapshots", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// List the snapshots of a Volume, newest first.
func (r *VolumeSnapshotService) List(ctx context.Context, volumeID string, opts ...option.RequestOption) (res *VolumeSnapshotList, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s/snapshots", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Delete a snapshot of a Volume. A snapshot can be deleted once it is ready or has
// failed, and not while a Volume is being restored from it.
func (r *VolumeSnapshotService) Delete(ctx context.Context, volumeID string, snapshotID string, opts ...option.RequestOption) (res *operations.Operation, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	if snapshotID == "" {
		err = errors.New("missing required snapshot_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s/snapshots/%s", volumeID, snapshotID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Get a snapshot of a Volume.
func (r *VolumeSnapshotService) Get(ctx context.Context, volumeID string, snapshotID string, opts ...option.RequestOption) (res *VolumeSnapshot, err error) {
	opts = slices.Concat(r.Options, opts)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return nil, err
	}
	if snapshotID == "" {
		err = errors.New("missing required snapshot_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s/snapshots/%s", volumeID, snapshotID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Volume snapshot details.
type VolumeSnapshot struct {
	// Unique identifier for the snapshot.
	ID string `json:"id" api:"required"`
	// When the snapshot was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Name of the snapshot.
	Name string `json:"name" api:"required"`
	// Project ID the snapshot belongs to.
	ProjectID string `json:"project_id" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region" api:"required"`
	// Size of the volume when the snapshot was taken, in GB.
	Size int64 `json:"size" api:"required"`
	// Status of the snapshot. A snapshot can be restored from once it is ready.
	//
	// Any of "creating", "ready", "error", "deleting".
	Status VolumeSnapshotStatus `json:"status" api:"required"`
	// When the snapshot was updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// ID of the volume the snapshot was taken of.
	VolumeID string `json:"volume_id" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CreatedAt   respjson.Field
		Name        respjson.Field
		ProjectID   respjson.Field
		Region      respjson.Field
		Size        respjson.Field
		Status      respjson.Field
		UpdatedAt   respjson.Field
		VolumeID    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r VolumeSnapshot) RawJSON() string { return r.JSON.raw }
func (r *VolumeSnapshot) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VolumeSnapshotList struct {
	Items []VolumeSnapshot `json:"items" api:"required"`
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
func (r VolumeSnapshotList) RawJSON() string { return r.JSON.raw }
func (r *VolumeSnapshotList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the snapshot. A snapshot can be restored from once it is ready.
type VolumeSnapshotStatus string

const (
	VolumeSnapshotStatusCreating VolumeSnapshotStatus = "creating"
	VolumeSnapshotStatusReady    VolumeSnapshotStatus = "ready"
	VolumeSnapshotStatusError    VolumeSnapshotStatus = "error"
	VolumeSnapshotStatusDeleting VolumeSnapshotStatus = "deleting"
)

type VolumeSnapshotNewParams struct {
	// Name of the snapshot. It must be unique among the volume's snapshots.
	Name string `json:"name" api:"required"`
	paramObj
}

func (r VolumeSnapshotNewParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeSnapshotNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeSnapshotNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
