// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package api_keys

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

// APIKeyService contains methods and other services that help with interacting
// with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAPIKeyService] method instead.
type APIKeyService struct {
	Options []option.RequestOption
}

// NewAPIKeyService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewAPIKeyService(opts ...option.RequestOption) (r APIKeyService) {
	r = APIKeyService{}
	r.Options = opts
	return
}

// Create a new API key
func (r *APIKeyService) New(ctx context.Context, body APIKeyNewParams, opts ...option.RequestOption) (res *APIKey, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/api_keys"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Update an existing API key
func (r *APIKeyService) Update(ctx context.Context, apiKeyID string, body APIKeyUpdateParams, opts ...option.RequestOption) (res *APIKey, err error) {
	opts = slices.Concat(r.Options, opts)
	if apiKeyID == "" {
		err = errors.New("missing required api_key_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/api_keys/%s", apiKeyID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List all API keys
func (r *APIKeyService) List(ctx context.Context, query APIKeyListParams, opts ...option.RequestOption) (res *pagination.Cursor[APIKey], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/api_keys"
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

// List all API keys
func (r *APIKeyService) ListAutoPaging(ctx context.Context, query APIKeyListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[APIKey] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Delete an API key
func (r *APIKeyService) Delete(ctx context.Context, apiKeyID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if apiKeyID == "" {
		err = errors.New("missing required api_key_id parameter")
		return err
	}
	path := fmt.Sprintf("v1/api_keys/%s", apiKeyID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Get details about an API key
func (r *APIKeyService) Get(ctx context.Context, apiKeyID string, opts ...option.RequestOption) (res *APIKey, err error) {
	opts = slices.Concat(r.Options, opts)
	if apiKeyID == "" {
		err = errors.New("missing required api_key_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/api_keys/%s", apiKeyID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// API Key response.
type APIKey struct {
	// API Key ID.
	ID string `json:"id" api:"required"`
	// When the API Key was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// When the API Key expires and is no longer valid.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// First characters of the API Key, to tell it apart from others.
	KeyPrefix string `json:"key_prefix" api:"required"`
	// Whether this API key is system-managed.
	Managed bool `json:"managed" api:"required"`
	// API Key name.
	Name string `json:"name" api:"required"`
	// Scoped permissions for this API key.
	Permissions []APIKeyPermission `json:"permissions" api:"required"`
	// Project IDs this API key is scoped to.
	ProjectIDs []string `json:"project_ids" api:"required"`
	// IP filter rules.
	SourceIPRule shared.SourceIPRuleResponse `json:"source_ip_rule" api:"required"`
	// Status of the API Key.
	//
	// Any of "active", "inactive", "expired".
	Status APIKeyStatus `json:"status" api:"required"`
	// Tags to attach to the API Key.
	Tags []string `json:"tags" api:"required"`
	// When the API Key was updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// API Key. Only returned on creation.
	Key string `json:"key"`
	// When the API Key starts to be valid.
	StartsAt time.Time `json:"starts_at" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		CreatedAt    respjson.Field
		ExpiresAt    respjson.Field
		KeyPrefix    respjson.Field
		Managed      respjson.Field
		Name         respjson.Field
		Permissions  respjson.Field
		ProjectIDs   respjson.Field
		SourceIPRule respjson.Field
		Status       respjson.Field
		Tags         respjson.Field
		UpdatedAt    respjson.Field
		Key          respjson.Field
		StartsAt     respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIKey) RawJSON() string { return r.JSON.raw }
func (r *APIKey) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Status of the API Key.
type APIKeyStatus string

const (
	APIKeyStatusActive   APIKeyStatus = "active"
	APIKeyStatusInactive APIKeyStatus = "inactive"
	APIKeyStatusExpired  APIKeyStatus = "expired"
)

type APIKeyList struct {
	Items []APIKey `json:"items" api:"required"`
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
func (r APIKeyList) RawJSON() string { return r.JSON.raw }
func (r *APIKeyList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API Key permission.
type APIKeyPermission struct {
	// Permission level: "read" or "edit".
	//
	// Any of "read", "edit".
	Permission APIPermissionLevel `json:"permission" api:"required"`
	// Resource type this permission applies to.
	//
	// Any of "vm", "vpc", "volume", "bucket", "object_storage_key",
	// "rpc_node_dedicated", "rpc_node_flex", "nks_cluster", "nks_node_pool",
	// "project", "api_key", "organization", "audit_log", "usage", "billing",
	// "billing_x402", "sandbox_cluster", "sandbox_vm", "sandbox".
	ResourceType APIPermissionResourceType `json:"resource_type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Permission   respjson.Field
		ResourceType respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r APIKeyPermission) RawJSON() string { return r.JSON.raw }
func (r *APIKeyPermission) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Permission level: "read" or "edit".
type APIPermissionLevel string

const (
	APIPermissionLevelRead APIPermissionLevel = "read"
	APIPermissionLevelEdit APIPermissionLevel = "edit"
)

// Resource type this permission applies to.
type APIPermissionResourceType string

const (
	APIPermissionResourceTypeVM               APIPermissionResourceType = "vm"
	APIPermissionResourceTypeVPC              APIPermissionResourceType = "vpc"
	APIPermissionResourceTypeVolume           APIPermissionResourceType = "volume"
	APIPermissionResourceTypeBucket           APIPermissionResourceType = "bucket"
	APIPermissionResourceTypeObjectStorageKey APIPermissionResourceType = "object_storage_key"
	APIPermissionResourceTypeRPCNodeDedicated APIPermissionResourceType = "rpc_node_dedicated"
	APIPermissionResourceTypeRPCNodeFlex      APIPermissionResourceType = "rpc_node_flex"
	APIPermissionResourceTypeNKSCluster       APIPermissionResourceType = "nks_cluster"
	APIPermissionResourceTypeNKSNodePool      APIPermissionResourceType = "nks_node_pool"
	APIPermissionResourceTypeProject          APIPermissionResourceType = "project"
	APIPermissionResourceTypeAPIKey           APIPermissionResourceType = "api_key"
	APIPermissionResourceTypeOrganization     APIPermissionResourceType = "organization"
	APIPermissionResourceTypeAuditLog         APIPermissionResourceType = "audit_log"
	APIPermissionResourceTypeUsage            APIPermissionResourceType = "usage"
	APIPermissionResourceTypeBilling          APIPermissionResourceType = "billing"
	APIPermissionResourceTypeBillingX402      APIPermissionResourceType = "billing_x402"
	APIPermissionResourceTypeSandboxCluster   APIPermissionResourceType = "sandbox_cluster"
	APIPermissionResourceTypeSandboxVM        APIPermissionResourceType = "sandbox_vm"
	APIPermissionResourceTypeSandbox          APIPermissionResourceType = "sandbox"
)

type APIKeyNewParams struct {
	// When the API Key expires and is no longer valid.
	ExpiresAt time.Time `json:"expires_at" api:"required" format:"date-time"`
	// API Key name.
	Name string `json:"name" api:"required"`
	// Scoped permissions for this API key. At least one is required.
	Permissions []APIKeyNewParamsPermission `json:"permissions,omitzero" api:"required"`
	// Project IDs this API key is scoped to. At least one is required.
	ProjectIDs []string `json:"project_ids,omitzero" api:"required"`
	// When the API Key starts to be valid.
	StartsAt param.Opt[time.Time] `json:"starts_at,omitzero" format:"date-time"`
	// IP filter rules.
	SourceIPRule shared.SourceIPRuleParam `json:"source_ip_rule,omitzero"`
	// Tags to attach to the API Key.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r APIKeyNewParams) MarshalJSON() (data []byte, err error) {
	type shadow APIKeyNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *APIKeyNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API Key permission request.
//
// The properties Permission, ResourceType are required.
type APIKeyNewParamsPermission struct {
	// Permission level: "read" or "edit".
	//
	// Any of "read", "edit".
	Permission APIPermissionLevel `json:"permission,omitzero" api:"required"`
	// Resource type this permission applies to.
	//
	// Any of "vm", "vpc", "volume", "bucket", "object_storage_key",
	// "rpc_node_dedicated", "rpc_node_flex", "nks_cluster", "nks_node_pool",
	// "project", "api_key", "organization", "audit_log", "usage", "billing",
	// "billing_x402", "sandbox_cluster", "sandbox_vm", "sandbox".
	ResourceType APIPermissionResourceType `json:"resource_type,omitzero" api:"required"`
	paramObj
}

func (r APIKeyNewParamsPermission) MarshalJSON() (data []byte, err error) {
	type shadow APIKeyNewParamsPermission
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *APIKeyNewParamsPermission) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type APIKeyUpdateParams struct {
	// API Key name.
	Name param.Opt[string] `json:"name,omitzero"`
	// Scoped permissions for this API key. When provided, replaces the entire set. At
	// least one is required.
	Permissions []APIKeyUpdateParamsPermission `json:"permissions,omitzero"`
	// Project IDs this API key is scoped to. When provided, replaces the entire set.
	// At least one is required.
	ProjectIDs []string `json:"project_ids,omitzero"`
	// IP filter rules.
	SourceIPRule shared.SourceIPRuleParam `json:"source_ip_rule,omitzero"`
	// Tags to attach to the API Key.
	Tags []string `json:"tags,omitzero"`
	paramObj
}

func (r APIKeyUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow APIKeyUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *APIKeyUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// API Key permission request.
//
// The properties Permission, ResourceType are required.
type APIKeyUpdateParamsPermission struct {
	// Permission level: "read" or "edit".
	//
	// Any of "read", "edit".
	Permission APIPermissionLevel `json:"permission,omitzero" api:"required"`
	// Resource type this permission applies to.
	//
	// Any of "vm", "vpc", "volume", "bucket", "object_storage_key",
	// "rpc_node_dedicated", "rpc_node_flex", "nks_cluster", "nks_node_pool",
	// "project", "api_key", "organization", "audit_log", "usage", "billing",
	// "billing_x402", "sandbox_cluster", "sandbox_vm", "sandbox".
	ResourceType APIPermissionResourceType `json:"resource_type,omitzero" api:"required"`
	paramObj
}

func (r APIKeyUpdateParamsPermission) MarshalJSON() (data []byte, err error) {
	type shadow APIKeyUpdateParamsPermission
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *APIKeyUpdateParamsPermission) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type APIKeyListParams struct {
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by a case-insensitive substring of the API key name
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	// Comma-separated sort terms in precedence order, each field:asc or field:desc.
	// Fields: created_at, updated_at, name, expires_at
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Filter by API key status, read against the current instant
	//
	// Any of "active", "inactive", "expired".
	Status APIKeyListParamsStatus `query:"status,omitzero" json:"-"`
	// Filter by tags. Repeat the parameter to require several tags; an API key must
	// carry all of them.
	Tags []string `query:"tags,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [APIKeyListParams]'s query parameters as `url.Values`.
func (r APIKeyListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by API key status, read against the current instant
type APIKeyListParamsStatus string

const (
	APIKeyListParamsStatusActive   APIKeyListParamsStatus = "active"
	APIKeyListParamsStatusInactive APIKeyListParamsStatus = "inactive"
	APIKeyListParamsStatusExpired  APIKeyListParamsStatus = "expired"
)
