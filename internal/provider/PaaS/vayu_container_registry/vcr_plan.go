// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package vayucontainerregistry

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ModifyPlan blocks internet_facing on create (PATCH-only) and validates update plans.
func (r *ResourceVayuContainerRegistry) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}
	var plan ResourceVayuContainerRegistryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if req.State.Raw.IsNull() {
		if vcrInternetFacingConfigured(&plan) {
			resp.Diagnostics.AddAttributeError(
				path.Root("internet_facing"),
				"internet_facing not supported on create",
				"Omit internet_facing from the initial configuration. Apply create first, then add internet_facing in a subsequent apply to enable public access (PATCH).",
			)
		}
		return
	}
	var state ResourceVayuContainerRegistryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.InternetFacing == nil {
		return
	}
	if err := validateVCRInternetFacingForUpdate(plan.InternetFacing); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("internet_facing"), "Invalid internet_facing", err.Error())
		return
	}
	publicIP := plan.PublicIngressIP
	if publicIP.IsUnknown() {
		publicIP = state.PublicIngressIP
	}
	firewallCI := plan.FirewallCI
	if firewallCI.IsUnknown() {
		firewallCI = state.FirewallCI
	}
	if publicIP.IsUnknown() || firewallCI.IsUnknown() {
		return
	}
	enableTrueInThisApply := internetFacingChanged(plan.InternetFacing, state.InternetFacing) &&
		plan.InternetFacing.Enable.ValueString() == "true"
	if enableTrueInThisApply {
		return
	}
	if vcrInternetFacingEnabledOnPlatform(publicIP, firewallCI) {
		return
	}
	if plan.InternetFacing.Enable.ValueString() == "false" {
		return
	}
	normalized := *plan.InternetFacing
	normalized.Enable = types.StringValue("false")
	plan.InternetFacing = &normalized
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}
