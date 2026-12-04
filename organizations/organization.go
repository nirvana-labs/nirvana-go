// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package organizations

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

// OrganizationService contains methods and other services that help with
// interacting with the Nirvana Labs API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewOrganizationService] method instead.
type OrganizationService struct {
	Options     []option.RequestOption
	Memberships MembershipService
	Address     AddressService
	Billing     BillingService
}

// NewOrganizationService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewOrganizationService(opts ...option.RequestOption) (r OrganizationService) {
	r = OrganizationService{}
	r.Options = opts
	r.Memberships = NewMembershipService(opts...)
	r.Address = NewAddressService(opts...)
	r.Billing = NewBillingService(opts...)
	return
}

// Create a new organization
func (r *OrganizationService) New(ctx context.Context, body OrganizationNewParams, opts ...option.RequestOption) (res *Organization, err error) {
	opts = slices.Concat(r.Options, opts)
	path := "v1/organizations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Update an existing organization
func (r *OrganizationService) Update(ctx context.Context, organizationID string, body OrganizationUpdateParams, opts ...option.RequestOption) (res *Organization, err error) {
	opts = slices.Concat(r.Options, opts)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/%s", organizationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List organizations
func (r *OrganizationService) List(ctx context.Context, query OrganizationListParams, opts ...option.RequestOption) (res *pagination.Cursor[Organization], err error) {
	var raw *http.Response
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "v1/organizations"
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

// List organizations
func (r *OrganizationService) ListAutoPaging(ctx context.Context, query OrganizationListParams, opts ...option.RequestOption) *pagination.CursorAutoPager[Organization] {
	return pagination.NewCursorAutoPager(r.List(ctx, query, opts...))
}

// Get details about an Organization
func (r *OrganizationService) Get(ctx context.Context, organizationID string, opts ...option.RequestOption) (res *Organization, err error) {
	opts = slices.Concat(r.Options, opts)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return nil, err
	}
	path := fmt.Sprintf("v1/organizations/%s", organizationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Leave an Organization
func (r *OrganizationService) Leave(ctx context.Context, organizationID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.Options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if organizationID == "" {
		err = errors.New("missing required organization_id parameter")
		return err
	}
	path := fmt.Sprintf("v1/organizations/%s/leave", organizationID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, nil, opts...)
	return err
}

// Organization response.
type Organization struct {
	// Organization ID.
	ID string `json:"id" api:"required"`
	// Billing email. Null when no custom billing email is set (reverts to the oldest
	// owner's email).
	BillingEmail string `json:"billing_email" api:"required"`
	// Organization billing lifecycle state.
	//
	// Any of "unfunded", "active", "requires_action", "suspended", "closed".
	BillingState OrganizationBillingState `json:"billing_state" api:"required"`
	// When the organization entered its current billing state.
	BillingStateSince time.Time `json:"billing_state_since" api:"required" format:"date-time"`
	// How the organization is charged for resource usage.
	//
	// Any of "manual", "prepaid".
	ChargingModel OrganizationChargingModel `json:"charging_model" api:"required"`
	// When the Organization was created.
	CreatedAt time.Time `json:"created_at" api:"required" format:"date-time"`
	// Domains associated with the organization.
	Domains []OrganizationDomain `json:"domains" api:"required"`
	// Organization name.
	Name string `json:"name" api:"required"`
	// Whether the organization is a personal Organization.
	Personal bool `json:"personal" api:"required"`
	// Services that the Organization has access to.
	Services OrganizationServices `json:"services" api:"required"`
	// Stripe customer ID.
	StripeCustomerID string `json:"stripe_customer_id" api:"required"`
	// Organization type.
	//
	// Any of "personal", "company".
	Type OrganizationType `json:"type" api:"required"`
	// When the Organization was updated.
	UpdatedAt time.Time `json:"updated_at" api:"required" format:"date-time"`
	// Authentication provider organization ID.
	AuthID string `json:"auth_id"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                respjson.Field
		BillingEmail      respjson.Field
		BillingState      respjson.Field
		BillingStateSince respjson.Field
		ChargingModel     respjson.Field
		CreatedAt         respjson.Field
		Domains           respjson.Field
		Name              respjson.Field
		Personal          respjson.Field
		Services          respjson.Field
		StripeCustomerID  respjson.Field
		Type              respjson.Field
		UpdatedAt         respjson.Field
		AuthID            respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Organization) RawJSON() string { return r.JSON.raw }
func (r *Organization) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Organization billing lifecycle state.
type OrganizationBillingState string

const (
	OrganizationBillingStateUnfunded       OrganizationBillingState = "unfunded"
	OrganizationBillingStateActive         OrganizationBillingState = "active"
	OrganizationBillingStateRequiresAction OrganizationBillingState = "requires_action"
	OrganizationBillingStateSuspended      OrganizationBillingState = "suspended"
	OrganizationBillingStateClosed         OrganizationBillingState = "closed"
)

// How the organization is charged for resource usage.
type OrganizationChargingModel string

const (
	OrganizationChargingModelManual  OrganizationChargingModel = "manual"
	OrganizationChargingModelPrepaid OrganizationChargingModel = "prepaid"
)

// Organization domain details.
type OrganizationDomain struct {
	// Domain ID.
	ID string `json:"id" api:"required"`
	// Domain name.
	Domain string `json:"domain" api:"required"`
	// Whether the domain has been verified.
	Verified bool `json:"verified" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Domain      respjson.Field
		Verified    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationDomain) RawJSON() string { return r.JSON.raw }
func (r *OrganizationDomain) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationList struct {
	Items []Organization `json:"items" api:"required"`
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
func (r OrganizationList) RawJSON() string { return r.JSON.raw }
func (r *OrganizationList) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Services that the Organization has access to.
type OrganizationServices struct {
	// Whether cloud services are enabled for the organization.
	Cloud bool `json:"cloud" api:"required"`
	// Whether just-in-time provisioning is enabled for the organization.
	JitProvisioning bool `json:"jit_provisioning" api:"required"`
	// Whether the organization can create Agent Sandboxes.
	SandboxVMs bool `json:"sandbox_vms" api:"required"`
	// Whether SCIM provisioning is enabled for the organization.
	SCIM bool `json:"scim" api:"required"`
	// Whether SIEM integration is enabled for the organization.
	SIEM bool `json:"siem" api:"required"`
	// Whether single sign-on is enabled for the organization.
	SSO bool `json:"sso" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cloud           respjson.Field
		JitProvisioning respjson.Field
		SandboxVMs      respjson.Field
		SCIM            respjson.Field
		SIEM            respjson.Field
		SSO             respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r OrganizationServices) RawJSON() string { return r.JSON.raw }
func (r *OrganizationServices) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Organization type.
type OrganizationType string

const (
	OrganizationTypePersonal OrganizationType = "personal"
	OrganizationTypeCompany  OrganizationType = "company"
)

type OrganizationNewParams struct {
	// Organization name.
	Name string `json:"name" api:"required"`
	// Optional billing email. When omitted, the oldest owner's email is used.
	BillingEmail param.Opt[string] `json:"billing_email,omitzero"`
	paramObj
}

func (r OrganizationNewParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationUpdateParams struct {
	// Billing email. Omit to leave unchanged, send null to clear (reverts to the
	// oldest owner's email), or send a value to set it.
	BillingEmail param.Opt[string] `json:"billing_email,omitzero"`
	// Organization name.
	Name param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r OrganizationUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow OrganizationUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *OrganizationUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type OrganizationListParams struct {
	// Pagination cursor returned by a previous request. Only valid for the same
	// filters and sort order.
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	// Maximum number of items to return
	Limit param.Opt[int64] `query:"limit,omitzero" json:"-"`
	// Filter by a case-insensitive substring of the organization name
	Name param.Opt[string] `query:"name,omitzero" json:"-"`
	// Comma-separated sort terms in precedence order, each field:asc or field:desc.
	// Fields: created_at, updated_at, name
	Sort param.Opt[string] `query:"sort,omitzero" json:"-"`
	// Filter by organization type
	//
	// Any of "personal", "company".
	Type OrganizationListParamsType `query:"type,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [OrganizationListParams]'s query parameters as `url.Values`.
func (r OrganizationListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Filter by organization type
type OrganizationListParamsType string

const (
	OrganizationListParamsTypePersonal OrganizationListParamsType = "personal"
	OrganizationListParamsTypeCompany  OrganizationListParamsType = "company"
)
