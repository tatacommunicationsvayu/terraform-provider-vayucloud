// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

// Package vayucontainerregistry implements the VKS v2 shared Vayu Container Registry API (/shared/vcr).
// This is separate from the cluster managed service IKSContainerRegistry in ../container_registry.
package vayucontainerregistry

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

const vcrSharedServiceType = "VayuContainerRegistryShared"

var (
	_ resource.Resource                   = &ResourceVayuContainerRegistry{}
	_ resource.ResourceWithConfigure      = &ResourceVayuContainerRegistry{}
	_ resource.ResourceWithImportState    = &ResourceVayuContainerRegistry{}
	_ resource.ResourceWithValidateConfig = &ResourceVayuContainerRegistry{}
	_ resource.ResourceWithModifyPlan     = &ResourceVayuContainerRegistry{}
)

func NewResourceVayuContainerRegistry() resource.Resource {
	return &ResourceVayuContainerRegistry{}
}

type ResourceVayuContainerRegistry struct {
	client *client.Client
}

type ResourceVayuContainerRegistryModel struct {
	ID              types.String            `tfsdk:"id"`
	AuditID         types.String            `tfsdk:"audit_id"`
	EndpointCode    types.String            `tfsdk:"endpoint_code"`
	DeploymentName  types.String            `tfsdk:"deployment_name"`
	StorageClass    types.String            `tfsdk:"storage_class"`
	StorageCapacity types.Int64             `tfsdk:"storage_capacity"`
	IngressIP       types.String            `tfsdk:"ingress_ip"`
	PublicIngressIP types.String            `tfsdk:"public_ingress_ip"`
	FirewallCI      types.String            `tfsdk:"firewall_ci"`
	Tags            []common.TagModel       `tfsdk:"tags"`
	InternetFacing  *VCRInternetFacingModel `tfsdk:"internet_facing"`
}

// ResourceVCRAPIEntity mirrors HarborProject rows returned by POST /resources/info.
type ResourceVCRAPIEntity struct {
	CiMasterID string      `json:"ciMasterID"`
	Cimasterid json.Number `json:"cimasterid"`
	Firewall   string      `json:"firewallci"`
	Metadata   struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Spec struct {
		StorageQuota string `json:"storageQuota"`
		IstioIngress struct {
			PrivateIP string `json:"privateIP"`
			PublicIP  string `json:"publicIP"`
		} `json:"istioIngress"`
	} `json:"spec"`
}

type VCRInternetFacingModel struct {
	Enable             types.String               `tfsdk:"enable"`
	IngressAccessRules *VCREgressAccessRulesModel `tfsdk:"ingress_access_rules"`
}

type VCREgressAccessRulesModel struct {
	SourceAddresses   types.List   `tfsdk:"source_addresses"`
	ScheduleStartDate types.String `tfsdk:"schedule_start_date"`
	ScheduleEndDate   types.String `tfsdk:"schedule_end_date"`
	ServiceRequestID  types.String `tfsdk:"service_request_id"`
}

func (r *ResourceVayuContainerRegistry) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vayu_container_registry"
}

func (r *ResourceVayuContainerRegistry) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a shared Vayu Container Registry (VCR) via POST/PATCH/DELETE /shared/vcr.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Platform ciMasterId for the registry (numeric). Set from the create audit resourceId.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"audit_id": common.ResourceAuditID(),
			"endpoint_code": schema.StringAttribute{
				Description: "Endpoint code on the engagement (for example EP_V2_BL). Sent as endpointName in API JSON.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"deployment_name": schema.StringAttribute{
				Description: "Unique registry name. Sent as deploymentName.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"storage_class": schema.StringAttribute{
				Description: "Storage class for registry volumes (for example IOPS 1). Create-only; preserved from state on read.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"storage_capacity": schema.Int64Attribute{
				Description: "Registry storage size in GB.",
				Required:    true,
			},
			"ingress_ip":        common.ResourceVCRIngressIP(),
			"public_ingress_ip": common.ResourceVCRPublicIngressIP(),
			"firewall_ci": schema.StringAttribute{
				Description:         "Platform firewall configuration id (firewallci from POST /resources/info).",
				MarkdownDescription: "Platform firewall configuration id (`firewallci` from `POST /resources/info`). Empty when internet-facing is not provisioned.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tags": common.ResourceEngagementTags(),
			"internet_facing": schema.SingleNestedAttribute{
				Description: "Internet-facing access settings. Omit on create; apply in a subsequent update (PATCH only). On refresh, enable is synced from computed public_ingress_ip and firewall_ci; enable is \"true\" only when both are set.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"enable": schema.StringAttribute{
						Description: "Enable or disable internet-facing access: \"true\" or \"false\".",
						Required:    true,
						Validators: []validator.String{
							stringvalidator.OneOf("true", "false"),
						},
					},
					"ingress_access_rules": schema.SingleNestedAttribute{
						Description: "Firewall rules when enabling internet-facing access.",
						Optional:    true,
						Attributes: map[string]schema.Attribute{
							"source_addresses": schema.ListAttribute{
								Description: "Source CIDRs (for example 0.0.0.0/0). Mutually exclusive with service_request_id.",
								Optional:    true,
								ElementType: types.StringType,
								Validators: []validator.List{
									listvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("service_request_id")),
								},
							},
							"schedule_start_date": schema.StringAttribute{
								Description: "RFC3339 start of the internet-facing window. Required when source_addresses is set.",
								Optional:    true,
							},
							"schedule_end_date": schema.StringAttribute{
								Description: "RFC3339 end of the internet-facing window. Required when source_addresses is set.",
								Optional:    true,
							},
							"service_request_id": schema.StringAttribute{
								Description: "Service request id when source_addresses is omitted.",
								Optional:    true,
								Validators: []validator.String{
									stringvalidator.ConflictsWith(path.MatchRelative().AtParent().AtName("source_addresses")),
								},
							},
						},
					},
				},
			},
		},
	}
}

func (r *ResourceVayuContainerRegistry) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

func (r *ResourceVayuContainerRegistry) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data ResourceVayuContainerRegistryModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	appendVCRInternetFacingValidateConfig(&data, resp)
}

func (r *ResourceVayuContainerRegistry) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

func (r *ResourceVayuContainerRegistry) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceVayuContainerRegistryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	if vcrInternetFacingConfigured(&data) {
		resp.Diagnostics.AddAttributeError(
			path.Root("internet_facing"),
			"internet_facing not supported on create",
			"Omit internet_facing from the initial configuration. Apply create first, then add internet_facing in a subsequent apply.",
		)
		return
	}
	tflog.Debug(ctx, "Creating Vayu Container Registry resource", map[string]any{
		"deployment_name": data.DeploymentName.ValueString(),
		"endpoint_code":   data.EndpointCode.ValueString(),
	})
	body, err := buildCreateBody(ctx, r.client, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	query := common.SharedServiceQuery(engagementID, 0, "", nil)
	auditLog, err := common.ProvisionSharedService(ctx, r.client, common.PathSharedVCR, "vayu_container_registry", body, query)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Vayu Container Registry", err.Error())
		return
	}
	ciMasterID := common.CreatedResourceID(auditLog)
	if ciMasterID == "" {
		resp.Diagnostics.AddError("Error Creating Vayu Container Registry", "audit completed but resourceId (ciMasterId) was not returned")
		return
	}
	data.ID = types.StringValue(ciMasterID)
	if auditLog != nil && auditLog.AuditID != "" {
		data.AuditID = types.StringValue(auditLog.AuditID)
	}
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "Vayu Container Registry resource created", map[string]any{
		"deployment_name": data.DeploymentName.ValueString(),
		"ci_master_id":    ciMasterID,
		"audit_id":        data.AuditID.ValueString(),
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceVayuContainerRegistry) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceVayuContainerRegistryModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditID
	priorStorageClass := data.StorageClass
	priorInternetFacing := data.InternetFacing

	entity, err := common.GetResourceInfo[ResourceVCRAPIEntity](ctx, r.client, vcrSharedServiceType, data.ID.ValueString())
	if err != nil {
		return err
	}
	if diag := applyVCRFromAPI(data, &entity, includeComputedNetworking); diag.HasError() {
		return fmt.Errorf("%s", diag.Errors()[0].Summary())
	}
	ciMasterID := entity.CiMasterID
	if ciMasterID == "" {
		ciMasterID = entity.Cimasterid.String()
	}
	tags, err := common.ReadServiceTags(ctx, r.client, ciMasterID, engagementID, data.Tags)
	if err != nil {
		return err
	}
	data.Tags = tags
	internetFacingFromAPI := false
	publicIP := strings.TrimSpace(entity.Spec.IstioIngress.PublicIP)
	if publicIP == "" && vcrPublicIngressKnown(data.PublicIngressIP) {
		publicIP = strings.TrimSpace(data.PublicIngressIP.ValueString())
	}
	if entity.Firewall != "" && publicIP != "" && vcrPublicIngressKnown(data.PublicIngressIP) {
		rules, err := r.client.GetFirewallConfigRules(ctx, entity.Firewall)
		if err != nil {
			return err
		}
		priorRules := priorIngressAccessRules(priorInternetFacing)
		for _, rule := range rules {
			if !strings.HasSuffix(rule.RuleName, publicIP) {
				continue
			}
			rulesBlock, err := vcrIngressRulesFromAPI(ctx, rule, priorRules)
			if err != nil {
				return err
			}
			data.InternetFacing = &VCRInternetFacingModel{
				Enable:             types.StringValue("false"),
				IngressAccessRules: rulesBlock,
			}
			internetFacingFromAPI = true
			break
		}
	}
	if !priorStorageClass.IsNull() && !priorStorageClass.IsUnknown() {
		data.StorageClass = priorStorageClass
	}
	if !internetFacingFromAPI && priorInternetFacing != nil {
		data.InternetFacing = vcrInternetFacingPreserveRules(priorInternetFacing)
	}
	syncVCRInternetFacingEnable(data)
	data.AuditID = common.PreserveResourceAuditID(priorAudit)
	return nil
}

func (r *ResourceVayuContainerRegistry) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceVayuContainerRegistryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Vayu Container Registry")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceVayuContainerRegistry) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ResourceVayuContainerRegistryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	payload := map[string]any{
		"deploymentName": plan.DeploymentName.ValueString(),
		"endpointName":   plan.EndpointCode.ValueString(),
	}
	changed := false
	if common.ChangedToKnown(plan.StorageCapacity, state.StorageCapacity) {
		payload["storageCapacity"] = strconv.FormatInt(plan.StorageCapacity.ValueInt64(), 10)
		changed = true
	}
	tagsChanged, err := common.AddTagsPatch(ctx, r.client, engagementID, payload, plan.Tags, state.Tags)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Tags", err.Error())
		return
	}
	changed = changed || tagsChanged
	if internetFacingChanged(plan.InternetFacing, state.InternetFacing) {
		block, err := internetFacingPayload(plan.InternetFacing, state.IngressIP.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error Building internet_facing", err.Error())
			return
		}
		payload["internetFacing"] = block
		changed = true
	}
	if !changed {
		plan.ID = state.ID
		plan.AuditID = state.AuditID
		plan.IngressIP = state.IngressIP
		plan.PublicIngressIP = state.PublicIngressIP
		plan.FirewallCI = state.FirewallCI
		syncVCRInternetFacingEnable(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}
	tflog.Debug(ctx, "Updating Vayu Container Registry resource", map[string]any{
		"deployment_name": plan.DeploymentName.ValueString(),
		"ci_master_id":    state.ID.ValueString(),
	})
	query := common.SharedServiceQuery(engagementID, 0, "", nil)
	raw, err := common.PatchSharedService(ctx, r.client, common.PathSharedVCR, payload, query)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Vayu Container Registry", err.Error())
		return
	}
	auditID, _ := client.ParseSharedServiceAuditID(raw, nil)
	if err := common.WaitSharedServiceAudit(ctx, r.client, auditID, "update", "vayu_container_registry", payload); err != nil {
		resp.Diagnostics.AddError("Error Updating Vayu Container Registry", err.Error())
		return
	}
	plan.AuditID = state.AuditID
	plan.ID = state.ID
	refreshNetworking := internetFacingChanged(plan.InternetFacing, state.InternetFacing)
	if err := r.loadFromAPI(ctx, engagementID, &plan, refreshNetworking); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "Vayu Container Registry resource updated", map[string]any{
		"deployment_name": plan.DeploymentName.ValueString(),
		"ci_master_id":    plan.ID.ValueString(),
		"audit_id":        auditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ResourceVayuContainerRegistry) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceVayuContainerRegistryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	tflog.Debug(ctx, "Deleting Vayu Container Registry resource", map[string]any{
		"deployment_name": data.DeploymentName.ValueString(),
		"ci_master_id":    data.ID.ValueString(),
	})
	body := map[string]any{
		"deploymentName": data.DeploymentName.ValueString(),
		"endpointName":   data.EndpointCode.ValueString(),
	}
	query := common.SharedServiceQuery(engagementID, 0, "", nil)
	auditID, err := common.DeleteSharedService(ctx, r.client, common.PathSharedVCR, body, query)
	if err != nil {
		resp.Diagnostics.AddError("Error Deleting Vayu Container Registry", err.Error())
		return
	}
	if err := common.WaitSharedServiceAudit(ctx, r.client, auditID, "delete", "vayu_container_registry", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting Vayu Container Registry", err.Error())
		return
	}
	tflog.Info(ctx, "Vayu Container Registry resource deleted", map[string]any{
		"deployment_name": data.DeploymentName.ValueString(),
		"ci_master_id":    data.ID.ValueString(),
		"audit_id":        auditID,
	})
}

func applyVCRFromAPI(data *ResourceVayuContainerRegistryModel, entity *ResourceVCRAPIEntity, includeComputedNetworking bool) diag.Diagnostics {
	var diags diag.Diagnostics
	if name := entity.Metadata.Name; name != "" {
		data.DeploymentName = types.StringValue(name)
	}
	storage, err := common.ParseStorageQuotaGB(entity.Spec.StorageQuota)
	if err != nil {
		diags.AddError("Error Reading Vayu Container Registry", err.Error())
		return diags
	}
	if storage > 0 {
		data.StorageCapacity = types.Int64Value(storage)
	}
	if fw := strings.TrimSpace(entity.Firewall); fw != "" {
		data.FirewallCI = types.StringValue(fw)
	} else {
		data.FirewallCI = types.StringNull()
	}
	if includeComputedNetworking {
		privateIP := entity.Spec.IstioIngress.PrivateIP
		if privateIP != "" {
			data.IngressIP = types.StringValue(privateIP)
		} else {
			data.IngressIP = types.StringNull()
		}
		publicIP := entity.Spec.IstioIngress.PublicIP
		if publicIP != "" {
			data.PublicIngressIP = types.StringValue(publicIP)
		} else {
			data.PublicIngressIP = types.StringNull()
		}
	}
	ciMasterID := entity.CiMasterID
	if ciMasterID == "" {
		ciMasterID = entity.Cimasterid.String()
	}
	if ciMasterID != "" {
		data.ID = types.StringValue(ciMasterID)
	}
	return diags
}

func buildCreateBody(ctx context.Context, c *client.Client, engagementID int64, data *ResourceVayuContainerRegistryModel) (map[string]any, error) {
	if data.StorageCapacity.ValueInt64() <= 0 {
		return nil, fmt.Errorf("storage_capacity must be greater than 0")
	}
	payload := map[string]any{
		"deploymentName":  data.DeploymentName.ValueString(),
		"endpointName":    data.EndpointCode.ValueString(),
		"storageClass":    data.StorageClass.ValueString(),
		"storageCapacity": strconv.FormatInt(data.StorageCapacity.ValueInt64(), 10),
		"serviceType":     "vcr",
	}
	if data.StorageClass.IsNull() || data.StorageClass.IsUnknown() {
		payload["storageClass"] = "IOPS 1"
	}

	if err := common.AppendTagsToMap(ctx, c, engagementID, payload, data.Tags); err != nil {
		return nil, err
	}
	return payload, nil
}

func internetFacingChanged(plan, state *VCRInternetFacingModel) bool {
	if plan == nil && state == nil {
		return false
	}
	if plan == nil || state == nil {
		return plan != nil
	}
	if !plan.Enable.Equal(state.Enable) {
		return true
	}
	return ingressAccessRulesChanged(plan.IngressAccessRules, state.IngressAccessRules)
}

func ingressAccessRulesChanged(a, b *VCREgressAccessRulesModel) bool {
	if a == nil && b == nil {
		return false
	}
	if a == nil || b == nil {
		return a != b
	}
	return !a.SourceAddresses.Equal(b.SourceAddresses) ||
		!a.ScheduleStartDate.Equal(b.ScheduleStartDate) ||
		!a.ScheduleEndDate.Equal(b.ScheduleEndDate) ||
		!a.ServiceRequestID.Equal(b.ServiceRequestID)
}

func internetFacingPayload(block *VCRInternetFacingModel, ingressIP string) (map[string]any, error) {
	if block == nil {
		return nil, fmt.Errorf("internet_facing block is required")
	}
	out := map[string]any{
		"enable": block.Enable.ValueString(),
	}
	if block.Enable.ValueString() != "true" {
		return out, nil
	}
	out["fipsubnet"] = ingressIP
	if block.IngressAccessRules == nil {
		return nil, fmt.Errorf("ingress_access_rules is required when internet_facing.enable is \"true\"")
	}
	rules, err := ingressAccessRulesPayload(block.IngressAccessRules)
	if err != nil {
		return nil, err
	}
	out["publicIpFwRules"] = rules
	return out, nil
}

func ingressAccessRulesPayload(rules *VCREgressAccessRulesModel) (map[string]any, error) {
	out := map[string]any{}
	if listHasElements(rules.SourceAddresses) {
		addrs, err := common.StringSliceFromList(rules.SourceAddresses)
		if err != nil {
			return nil, err
		}
		out["sourceAddresses"] = addrs
	} else if rules.ServiceRequestID.ValueString() != "" {
		out["serviceRequestId"] = rules.ServiceRequestID.ValueString()
	} else {
		return nil, fmt.Errorf("ingress_access_rules must set source_addresses or service_request_id")
	}
	hasStart := vcrScheduleDateSet(rules.ScheduleStartDate)
	hasEnd := vcrScheduleDateSet(rules.ScheduleEndDate)
	switch {
	case hasStart && hasEnd:
		start, err := common.CanonicalScheduleRFC3339(rules.ScheduleStartDate.ValueString())
		if err != nil {
			return nil, err
		}
		end, err := common.CanonicalScheduleRFC3339(rules.ScheduleEndDate.ValueString())
		if err != nil {
			return nil, err
		}
		daysLabel, err := vcrNumberOfDaysScheduled(start, end)
		if err != nil {
			return nil, err
		}
		out["scheduleStartDate"] = start
		out["scheduleEndDate"] = end
		out["numberOfDaysScheduled"] = daysLabel
		out["isScheduled"] = true
	case hasStart || hasEnd:
		return nil, fmt.Errorf("ingress_access_rules: schedule_start_date and schedule_end_date must both be set")
	default:
		out["isScheduled"] = false
	}
	out["Bandwidth_Size"] = "100Mbps"
	out["services"] = []string{"HTTPS"}
	return out, nil
}

func vcrScheduleDateSet(s types.String) bool {
	return !s.IsNull() && !s.IsUnknown() && s.ValueString() != ""
}

func vcrNumberOfDaysScheduled(startISO, endISO string) (string, error) {
	start, err := time.Parse(time.RFC3339Nano, startISO)
	if err != nil {
		start, err = time.Parse(time.RFC3339, startISO)
		if err != nil {
			return "", fmt.Errorf("ingress_access_rules: invalid schedule_start_date: %w", err)
		}
	}
	end, err := time.Parse(time.RFC3339Nano, endISO)
	if err != nil {
		end, err = time.Parse(time.RFC3339, endISO)
		if err != nil {
			return "", fmt.Errorf("ingress_access_rules: invalid schedule_end_date: %w", err)
		}
	}
	startDay := time.Date(start.UTC().Year(), start.UTC().Month(), start.UTC().Day(), 0, 0, 0, 0, time.UTC)
	endDay := time.Date(end.UTC().Year(), end.UTC().Month(), end.UTC().Day(), 0, 0, 0, 0, time.UTC)
	if endDay.Before(startDay) {
		return "", fmt.Errorf("ingress_access_rules: schedule_end_date must not be before schedule_start_date")
	}
	days := int(endDay.Sub(startDay).Hours()/24) + 1
	return fmt.Sprintf("%d days", days), nil
}

func listHasElements(list types.List) bool {
	if list.IsNull() || list.IsUnknown() {
		return false
	}
	return len(list.Elements()) > 0
}

func priorIngressAccessRules(prior *VCRInternetFacingModel) *VCREgressAccessRulesModel {
	if prior == nil || prior.IngressAccessRules == nil {
		return nil
	}
	return prior.IngressAccessRules
}

// vcrIngressRulesFromAPI maps a firewall rule into ingress_access_rules state.
// Concrete CIDRs from the API take priority; service_request_id is cleared. API ["all"] alone
// maps to service_request_id from prior state (null when unknown, e.g. import) with no source_addresses.
func vcrIngressRulesFromAPI(ctx context.Context, rule client.ResponseData, prior *VCREgressAccessRulesModel) (*VCREgressAccessRulesModel, error) {
	start, err := common.CanonicalScheduleRFC3339(rule.ScheduleStartDate)
	if err != nil {
		return nil, err
	}
	end, err := common.CanonicalScheduleRFC3339(rule.ScheduleEndDate)
	if err != nil {
		return nil, err
	}
	block := &VCREgressAccessRulesModel{}
	if start != "" {
		block.ScheduleStartDate = types.StringValue(start)
	}
	if end != "" {
		block.ScheduleEndDate = types.StringValue(end)
	}
	cidrs, err := vcrConcreteSourceAddrs(rule.SrcAddr)
	if err != nil {
		return nil, err
	}
	if len(cidrs) > 0 {
		srcList, diags := types.ListValueFrom(ctx, types.StringType, cidrs)
		if diags.HasError() {
			return nil, fmt.Errorf("%s", diags.Errors()[0].Summary())
		}
		block.SourceAddresses = srcList
		block.ServiceRequestID = types.StringNull()
		return block, nil
	}
	block.SourceAddresses = types.ListNull(types.StringType)
	if prior != nil && prior.ServiceRequestID.ValueString() != "" {
		block.ServiceRequestID = prior.ServiceRequestID
	} else {
		block.ServiceRequestID = types.StringNull()
	}
	return block, nil
}

// vcrConcreteSourceAddrs returns concrete CIDRs from firewall source_addresses.
// Empty or ["all"] only yields a nil slice. Mixing "all" with CIDRs is an error.
func vcrConcreteSourceAddrs(addrs []string) ([]string, error) {
	if len(addrs) == 0 {
		return nil, nil
	}
	var cidrs []string
	hasAll := false
	for _, a := range addrs {
		trimmed := strings.TrimSpace(a)
		if trimmed == "" {
			continue
		}
		if strings.EqualFold(trimmed, "all") {
			hasAll = true
			continue
		}
		cidrs = append(cidrs, trimmed)
	}
	if hasAll && len(cidrs) > 0 {
		return nil, fmt.Errorf("firewall ingress source_addresses cannot mix \"all\" with CIDRs: %v", addrs)
	}
	return cidrs, nil
}
