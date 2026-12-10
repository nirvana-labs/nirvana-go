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

// VMAvailabilityService contains methods and other services that help with
// interacting with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewVMAvailabilityService] method instead.
type VMAvailabilityService struct {
	Options []option.RequestOption
}

// NewVMAvailabilityService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewVMAvailabilityService(opts ...option.RequestOption) (r VMAvailabilityService) {
	r = VMAvailabilityService{}
	r.Options = opts
	return
}

// Check VM Create Availability
func (r *VMAvailabilityService) New(ctx context.Context, body VMAvailabilityNewParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	path := "v1/compute/vms/availability"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, nil, opts...)
	return err
}

// Check VM Update Availability
func (r *VMAvailabilityService) Update(ctx context.Context, vmID string, body VMAvailabilityUpdateParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if vmID == "" {
		err = errors.New("missing required vm_id parameter")
		return err
	}
	path := fmt.Sprintf("v1/compute/vms/%s/availability", vmID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, nil, opts...)
	return err
}

type VMAvailabilityNewParams struct {
	// Boot volume for the VM.
	BootVolume VMAvailabilityNewParamsBootVolume `json:"boot_volume,omitzero" api:"required"`
	// Instance type name.
	InstanceType string `json:"instance_type" api:"required"`
	// Name of the VM.
	Name string `json:"name" api:"required"`
	// Project ID to create the VM in.
	ProjectID string `json:"project_id" api:"required"`
	// Whether to enable public IP for the VM.
	PublicIPEnabled bool `json:"public_ip_enabled" api:"required"`
	// Region the resource is in.
	//
	// Any of "us-sva-2", "us-wdc-1".
	Region shared.RegionName `json:"region,omitzero" api:"required"`
	// Public SSH key configuration for the VM.
	SSHKey SSHKeyRequestParam `json:"ssh_key,omitzero" api:"required"`
	// ID of the subnet to use for the VM.
	SubnetID string `json:"subnet_id" api:"required"`
	// Name of the OS Image to use for the VM. Required unless
	// boot_volume.source_snapshot_id is set.
	OSImageName param.Opt[string] `json:"os_image_name,omitzero"`
	// Data volumes for the VM.
	DataVolumes []VMAvailabilityNewParamsDataVolume `json:"data_volumes,omitzero"`
	// Tags to attach to the VM.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r VMAvailabilityNewParams) MarshalJSON() (data []byte, err error) {
	type shadow VMAvailabilityNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VMAvailabilityNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Boot volume for the VM.
//
// The properties Size, Type are required.
type VMAvailabilityNewParamsBootVolume struct {
	// Size of the Volume in GB.
	Size int64 `json:"size" api:"required"`
	// Type of the Volume.
	//
	// Any of "abs".
	Type VolumeType `json:"type,omitzero" api:"required"`
	// ID of a ready snapshot in the VM's region to restore the boot volume from,
	// instead of the OS image. Omit os_image_name when it is set. The size must be at
	// least the snapshot's size.
	SourceSnapshotID param.Opt[string] `json:"source_snapshot_id,omitzero" format:"uuid"`
	// Tags to attach to the Volume.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r VMAvailabilityNewParamsBootVolume) MarshalJSON() (data []byte, err error) {
	type shadow VMAvailabilityNewParamsBootVolume
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VMAvailabilityNewParamsBootVolume) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// VM data volume create request.
//
// The properties Name, Size, Type are required.
type VMAvailabilityNewParamsDataVolume struct {
	// Name of the Volume.
	Name string `json:"name" api:"required"`
	// Size of the Volume in GB.
	Size int64 `json:"size" api:"required"`
	// Type of the Volume.
	//
	// Any of "abs".
	Type VolumeType `json:"type,omitzero" api:"required"`
	// Tags to attach to the Volume.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r VMAvailabilityNewParamsDataVolume) MarshalJSON() (data []byte, err error) {
	type shadow VMAvailabilityNewParamsDataVolume
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VMAvailabilityNewParamsDataVolume) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type VMAvailabilityUpdateParams struct {
	// Instance type name.
	InstanceType param.Opt[string] `json:"instance_type,omitzero"`
	// Name of the VM.
	Name param.Opt[string] `json:"name,omitzero"`
	// Whether to enable public IP for the VM.
	PublicIPEnabled param.Opt[bool] `json:"public_ip_enabled,omitzero"`
	// Tags to attach to the VM.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r VMAvailabilityUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow VMAvailabilityUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *VMAvailabilityUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
