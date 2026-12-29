// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package vayucontainerregistry

import (
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func vcrInternetFacingConfigured(data *ResourceVayuContainerRegistryModel) bool {
	return data != nil && data.InternetFacing != nil
}

func vcrPublicIngressKnown(s types.String) bool {
	return !s.IsNull() && !s.IsUnknown() && strings.TrimSpace(s.ValueString()) != ""
}

func vcrInternetFacingEnabledOnPlatform(publicIP, firewallCI types.String) bool {
	return vcrPublicIngressKnown(publicIP) && vcrPublicIngressKnown(firewallCI)
}

// syncVCRInternetFacingEnable sets internet_facing.enable from public_ingress_ip and firewall_ci.
func syncVCRInternetFacingEnable(data *ResourceVayuContainerRegistryModel) {
	if data == nil {
		return
	}
	enable := "false"
	if vcrInternetFacingEnabledOnPlatform(data.PublicIngressIP, data.FirewallCI) {
		enable = "true"
	}
	if data.InternetFacing == nil {
		if enable == "true" {
			data.InternetFacing = &VCRInternetFacingModel{
				Enable: types.StringValue("true"),
			}
		}
		return
	}
	data.InternetFacing.Enable = types.StringValue(enable)
}

func validateVCRInternetFacingForUpdate(block *VCRInternetFacingModel) error {
	if block == nil {
		return nil
	}
	if block.Enable.ValueString() != "true" {
		return nil
	}
	rules := block.IngressAccessRules
	if rules == nil {
		return fmt.Errorf("ingress_access_rules is required when internet_facing.enable is \"true\"")
	}
	hasAddrs := listHasElements(rules.SourceAddresses)
	hasSR := rules.ServiceRequestID.ValueString() != ""
	switch {
	case hasAddrs && hasSR:
		return fmt.Errorf("set either source_addresses or service_request_id, not both")
	case !hasAddrs && !hasSR:
		return fmt.Errorf("source_addresses or service_request_id is required when internet_facing.enable is \"true\"")
	}
	if hasAddrs {
		if !vcrScheduleDateSet(rules.ScheduleStartDate) {
			return fmt.Errorf("schedule_start_date is required when source_addresses is set")
		}
		if !vcrScheduleDateSet(rules.ScheduleEndDate) {
			return fmt.Errorf("schedule_end_date is required when source_addresses is set")
		}
	}
	return nil
}

// vcrInternetFacingPreserveRules copies config rules without preserving enable (sync sets enable from platform).
func vcrInternetFacingPreserveRules(prior *VCRInternetFacingModel) *VCRInternetFacingModel {
	if prior == nil {
		return nil
	}
	out := &VCRInternetFacingModel{
		Enable:             types.StringValue("false"),
		IngressAccessRules: prior.IngressAccessRules,
	}
	return out
}

func appendVCRInternetFacingValidateConfig(data *ResourceVayuContainerRegistryModel, resp *resource.ValidateConfigResponse) {
	if data.InternetFacing == nil {
		return
	}
	if err := validateVCRInternetFacingForUpdate(data.InternetFacing); err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("internet_facing"),
			"Invalid internet_facing",
			err.Error(),
		)
	}
}
