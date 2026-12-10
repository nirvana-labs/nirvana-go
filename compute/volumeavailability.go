// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package compute

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/nirvana-labs/nirvana-go/v3/internal/apijson"
	"github.com/nirvana-labs/nirvana-go/v3/internal/requestconfig"
	"github.com/nirvana-labs/nirvana-go/v3/option"
	"github.com/nirvana-labs/nirvana-go/v3/packages/param"
	"github.com/nirvana-labs/nirvana-go/v3/shared"
)

// VolumeAvailabilityService contains methods and other services that help with
// interacting with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVolumeAvailabilityService] method instead.
type VolumeAvailabilityService struct {
	Options []option.RequestOption
}

// NewVolumeAvailabilityService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewVolumeAvailabilityService(opts ...option.RequestOption) (r VolumeAvailabilityService) {
	r = VolumeAvailabilityService{}
	r.Options = opts
	return
}

// Check Volume Create Availability
func (r *VolumeAvailabilityService) New(ctx context.Context, body VolumeAvailabilityNewParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "v1/compute/volumes/availability"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Check Volume Update Availability
func (r *VolumeAvailabilityService) Update(ctx context.Context, volumeID string, body VolumeAvailabilityUpdateParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if volumeID == "" {
		err = errors.New("missing required volume_id parameter")
		return err
	}
	path := fmt.Sprintf("v1/compute/volumes/%s/availability", volumeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, nil, opts...)
	return err
}

type VolumeAvailabilityNewParams struct {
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

func (r VolumeAvailabilityNewParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeAvailabilityNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeAvailabilityNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VolumeAvailabilityUpdateParams struct {
	// Name of the Volume.
	Name param.Opt[string] `json:"name,omitzero"`
	// Size of the Volume in GB.
	Size param.Opt[int64] `json:"size,omitzero"`
	// Tags to attach to the Volume.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r VolumeAvailabilityUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow VolumeAvailabilityUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VolumeAvailabilityUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
