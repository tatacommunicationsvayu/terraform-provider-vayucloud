// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// ApiClusterTag is the OpenAPI tagSpec object.
type ApiClusterTag struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// TagModel is the Terraform representation of a tagSpec entry.
type TagModel struct {
	ID          types.Int64  `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

// BuildNamespace formats the PaaS tenant namespace as "{engagementID}-{businessUnitID}-{environmentID}".
func BuildNamespace(engagementID, businessUnitID, environmentID int64) string {
	return fmt.Sprintf("%d-%d-%d", engagementID, businessUnitID, environmentID)
}

// ConfigureResourceClient extracts *client.Client from provider data into dest.
// When ProviderData is nil (framework pre-configure), it returns without error.
func ConfigureResourceClient(req resource.ConfigureRequest, resp *resource.ConfigureResponse, dest **client.Client) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	*dest = c
}

// ConfigureDataSourceClient extracts *client.Client from provider data into dest.
func ConfigureDataSourceClient(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse, dest **client.Client) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	*dest = c
}

// RequireClient adds a diagnostic when the API client was not configured.
func RequireClient(c *client.Client, diagnostics *diag.Diagnostics) bool {
	if c == nil {
		diagnostics.AddError("Client not configured", "Expected configured API client")
		return false
	}
	return true
}

// ApplyBusinessUnitEnvironmentFromNamespace sets business_unit_id and environment_id from API namespace.
func ApplyBusinessUnitEnvironmentFromNamespace(namespace string, businessUnitID, environmentID *types.Int64) {
	if namespace == "" {
		return
	}
	_, b, env, err := client.ParseEngagementBusinessUnitEnvironment(namespace)
	if err != nil {
		return
	}
	*businessUnitID = types.Int64Value(b)
	*environmentID = types.Int64Value(env)
}

// DataSourceScopeFromNamespace parses API namespace into computed business unit and environment IDs.
func DataSourceScopeFromNamespace(namespace string) (businessUnitID, environmentID types.Int64) {
	businessUnitID = types.Int64Null()
	environmentID = types.Int64Null()
	ApplyBusinessUnitEnvironmentFromNamespace(namespace, &businessUnitID, &environmentID)
	return businessUnitID, environmentID
}

// HandleLookupError reports a FindManagedService failure and returns true when the caller must stop.
// A missing instance removes the resource from state with a warning; any other error is reported as summary.
func HandleLookupError(ctx context.Context, err error, state *tfsdk.State, diagnostics *diag.Diagnostics, summary string) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrManagedServiceNotFound) {
		diagnostics.AddWarning("Resource Not Found", err.Error())
		state.RemoveResource(ctx)
		return true
	}
	if errors.Is(err, ErrResourceIDRequired) || errors.Is(err, ErrInvalidCIMasterID) {
		diagnostics.AddError(summary, err.Error()+". Import using "+CIMasterImportIDFormat+" only (for example terraform import ... 442116).")
		return true
	}
	diagnostics.AddError(summary, err.Error())
	return true
}

// TagsFromState validates Terraform tag models and converts them to OpenAPI tagSpec objects.
func TagsFromState(tags []TagModel) ([]ApiClusterTag, error) {
	out := make([]ApiClusterTag, 0, len(tags))
	for i, tag := range tags {
		if tag.ID.IsNull() || tag.ID.IsUnknown() || tag.ID.ValueInt64() == 0 {
			return nil, fmt.Errorf("tags[%d]: id is required", i)
		}
		if tag.Name.IsNull() || tag.Name.IsUnknown() || tag.Name.ValueString() == "" {
			return nil, fmt.Errorf("tags[%d]: name is required", i)
		}
		if tag.Description.IsNull() || tag.Description.IsUnknown() || tag.Description.ValueString() == "" {
			return nil, fmt.Errorf("tags[%d]: description is required", i)
		}
		out = append(out, ApiClusterTag{
			ID:          tag.ID.ValueInt64(),
			Name:        tag.Name.ValueString(),
			Description: tag.Description.ValueString(),
		})
	}
	return out, nil
}

// StringSliceFromList decodes a Terraform string list into a Go slice.
func StringSliceFromList(list types.List) ([]string, error) {
	if list.IsNull() || list.IsUnknown() {
		return nil, nil
	}
	out := make([]string, 0, len(list.Elements()))
	for i, elem := range list.Elements() {
		s, ok := elem.(types.String)
		if !ok {
			return nil, fmt.Errorf("list element %d: expected string", i)
		}
		out = append(out, s.ValueString())
	}
	return out, nil
}

// MapStringFromTypesMap decodes a Terraform string map into a Go map[string]string.
// When required is true, null or unknown maps return an error; otherwise an empty map is returned.
func MapStringFromTypesMap(m types.Map, required bool) (map[string]string, error) {
	if m.IsNull() || m.IsUnknown() {
		if required {
			return nil, fmt.Errorf("data map is required")
		}
		return map[string]string{}, nil
	}
	out := make(map[string]string, len(m.Elements()))
	for k, v := range m.Elements() {
		s, ok := v.(types.String)
		if !ok {
			return nil, fmt.Errorf("data[%q]: expected string value", k)
		}
		out[k] = s.ValueString()
	}
	return out, nil
}

// PreserveResourceAuditID keeps audit_id from existing state/plan across read and refresh.
// Set audit_id only on create from the provision audit response.
func PreserveResourceAuditID(prior types.String) types.String {
	if prior.IsNull() || prior.IsUnknown() {
		return types.StringNull()
	}
	return prior
}
