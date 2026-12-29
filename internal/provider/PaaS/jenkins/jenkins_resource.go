// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package jenkins

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var (
	_ resource.Resource                = &ResourceJenkins{}
	_ resource.ResourceWithConfigure   = &ResourceJenkins{}
	_ resource.ResourceWithImportState = &ResourceJenkins{}
)

const jenkinsServiceType = "IKSJenkins"

// NewResourceJenkins constructs a Terraform plugin framework resource for managed Jenkins.
//
// Purpose: Factory function registered with the provider to expose the jenkins resource.
// Description: Returns a new ResourceJenkins instance with no configured API client.
// Parameters: None.
// Returns: resource.Resource implementation for Jenkins managed services.
func NewResourceJenkins() resource.Resource {
	return &ResourceJenkins{}
}

// ResourceJenkins implements the Terraform resource for VayuCloud managed Jenkins (IKSJenkins).
//
// Purpose: CRUD lifecycle and schema for Jenkins PaaS instances.
// Description: Holds the configured API client and implements resource.Resource.
type ResourceJenkins struct {
	client *client.Client
}

// ResourceJenkinsModel is the Terraform state/plan model for vayucloud_jenkins.
//
// Purpose: Binds Terraform attribute names (tfsdk tags) to framework types for CRUD operations.
// Description: Represents user-configurable and computed fields for a Jenkins instance.
type ResourceJenkinsModel struct {
	ID                types.String      `tfsdk:"id"`
	BusinessUnitID    types.Int64       `tfsdk:"business_unit_id"`
	AuditId           types.String      `tfsdk:"audit_id"`
	EnvironmentID     types.Int64       `tfsdk:"environment_id"`
	InstanceFlavor    types.String      `tfsdk:"instance_flavor"`
	InstanceName      types.String      `tfsdk:"instance_name"`
	JenkinsBackup     types.String      `tfsdk:"jenkins_backup"`
	JenkinsVersion    types.String      `tfsdk:"jenkins_version"`
	PluginWithVersion types.List        `tfsdk:"plugin_with_version"`
	StorageCapacity   types.Int64       `tfsdk:"storage_capacity"`
	PricingModel      types.String      `tfsdk:"pricing_model"`
	StorageFlavor     types.String      `tfsdk:"storage_flavor"`
	IngressURL        types.String      `tfsdk:"ingress_url"`
	Tags              []common.TagModel `tfsdk:"tags"`
}

// ResourceJenkinsAPIEntity mirrors a Jenkins instance returned by the PaaS listManagedServices API.
//
// Purpose: JSON deserialization and state mapping from API responses.
// Description: Includes user-facing fields, plugin list, and internal cluster/namespace identifiers.
type ResourceJenkinsAPIEntity struct {
	AuditId           string `json:"instanceAuditId"`
	Cluster           string `json:"clusterName"`
	DataCenter        string `json:"dataCenter"`
	Environment       string `json:"environmentName"`
	InstanceFlavor    string `json:"skuCode"`
	InstanceName      string `json:"name"`
	JenkinsVersion    string `json:"version"`
	PluginWithVersion string `json:"plugins"`
	StorageCapacity   string `json:"volumeSize"`
	// internal purpose
	DepartmentName                string `json:"departmentName"`
	ClusterID                     int64  `json:"clusterId"`
	InstanceNamespace             string `json:"instanceNamespace"`
	Backup                        string `json:"backup"`
	EndpointID                    int64  `json:"endpointId"`
	CpuLimit                      string `json:"maxCpuLimit"`
	MemoryLimit                   string `json:"maxMemLimit"`
	CiMasterID                    string `json:"ciMasterID"`
	CiMasterId                    string `json:"ciMasterId"`
	Namespace                     string `json:"namespace"`
	IngressURL                    string `json:"ingressUrl"`
	PricingModel                  string `json:"pricingModel"`
	PersistentStoragePricingModel string `json:"persistentStoragePricingModel"`
	StorageSku                    string `json:"storageSku"`
}

func (e *ResourceJenkinsAPIEntity) resolvedCIMasterID() string {
	if e.CiMasterID != "" {
		return e.CiMasterID
	}
	return e.CiMasterId
}

// Metadata sets the Terraform resource type name for this resource.
//
// Purpose: Satisfy resource.Resource.Metadata.
// Description: Sets TypeName to "<provider>_jenkins".
// Parameters: ctx — request context; req — metadata request with ProviderTypeName; resp — response to populate.
// Returns: None; TypeName is written to resp.
func (r *ResourceJenkins) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jenkins"
}

// Schema defines the Terraform schema for vayucloud_jenkins.
//
// Purpose: Satisfy resource.Resource.Schema.
// Description: Declares engagement scope, Jenkins version, plugins, storage, backup, flavor, and tags.
// Parameters: ctx — request context; req — schema request; resp — response to populate with schema.
// Returns: None; schema is written to resp.Schema.
func (r *ResourceJenkins) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed Jenkins service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed Jenkins service (`IKSJenkins`) within a PaaS engagement scope. Supports plugin lists, storage resize, flavor changes, platform backup toggles, and tag association.\n\nChanging `engagement_id`, `business_unit_id`, `environment_id`, `instance_name`, or `jenkins_version` forces replacement.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("Jenkins instance")),
			"ingress_url":      common.ResourceIngressURL(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_flavor":  common.ResourceInstanceFlavorRequired(),
			"instance_name":    common.ResourceInstanceName(),
			"jenkins_backup":   common.ResourcePlatformBackup(),
			"jenkins_version": schema.StringAttribute{
				Description:         common.AttrVersionDesc,
				MarkdownDescription: common.AttrVersionReplaceMD,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"plugin_with_version": schema.ListAttribute{
				Description:         "Jenkins plugins to install, each entry in `plugin:version` format.",
				MarkdownDescription: "Jenkins plugins to install, each entry in `plugin:version` format.",
				Required:            true,
				ElementType:         types.StringType,
			},
			"storage_capacity": common.ResourceStorageCapacityInt64Required(),
			"pricing_model": schema.StringAttribute{
				Description:         "Pricing model for compute and persistent storage (for example, reserved_1). Create-only; sent as pricingModel and persistent-storage-pricing-model. Cannot be changed in place.",
				MarkdownDescription: "Pricing model (for example, `reserved_1`). **Create-only** — maps to `pricingModel` and `persistent-storage-pricing-model` on POST. Updates do not send this field; changing it forces replacement.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"storage_flavor": schema.StringAttribute{
				Description:         "Storage SKU for Jenkins persistent volume (for example, VJS.ST). Create-only (storageSku on POST). Cannot be changed in place.",
				MarkdownDescription: "Storage flavor / `storageSku` (for example, `VJS.ST`). **Create-only** — not sent on PATCH. Changing it forces replacement.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"audit_id": common.ResourceAuditID(),
			"tags":     common.ResourceEngagementTags(),
		},
	}
}

// Configure injects the provider-configured API client into the resource.
func (r *ResourceJenkins) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

// ImportState accepts common.CIMasterImportIDFormat only. Read uses POST /resources/info with `id`.
// Scope and instance_name must be in config.
func (r *ResourceJenkins) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

// Create submits POST /services/IKSJenkins and waits for the audit workflow to complete.
func (r *ResourceJenkins) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceJenkinsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating Jenkins resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, jenkinsServiceType, "jenkins", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Jenkins", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, jenkinsServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Jenkins", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditId = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "Jenkins resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceJenkins) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceJenkinsModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditId
	entity, err := common.ReadManagedServiceEntity[ResourceJenkinsAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
	if err != nil {
		return err
	}
	tags, err := common.ReadServiceTags(ctx, r.client, entity.resolvedCIMasterID(), engagementID, data.Tags)
	if err != nil {
		return err
	}
	data.Tags = tags
	diags := applyFromAPI(ctx, data, &entity, includeComputedNetworking)
	if diags.HasError() {
		return fmt.Errorf("%s", diags.Errors()[0].Summary())
	}
	data.AuditId = common.PreserveResourceAuditID(priorAudit)
	return nil
}

// Read refreshes state from listManagedServices and the associated tags.
func (r *ResourceJenkins) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceJenkinsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Jenkins")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update sends a single PATCH /services/IKSJenkins with every changed backup, tag, storage, flavor, and plugin field.
func (r *ResourceJenkins) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourceJenkinsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	entity, err := common.FindManagedService[ResourceJenkinsAPIEntity](ctx, r.client, ref)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Jenkins", err.Error())
		return
	}

	payload := common.PatchBase(ref.DeploymentName, ref.Namespace(), ref.BusinessUnitID)
	changed := false
	if common.ChangedToKnown(data.JenkinsBackup, state.JenkinsBackup) {
		payload["backupAction"] = common.CommvaultBackupAction(data.JenkinsBackup.ValueString(), entity.InstanceNamespace, entity.ClusterID)
		changed = true
	} else {
		data.JenkinsBackup = types.StringValue(entity.Backup)
	}
	tagsChanged, err := common.AddTagsPatch(ctx, r.client, engagementID, payload, data.Tags, state.Tags)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Tags", err.Error())
		return
	}
	changed = changed || tagsChanged
	if common.ChangedToKnown(data.StorageCapacity, state.StorageCapacity) {
		payload["resizeDisk"] = data.StorageCapacity.ValueInt64()
		changed = true
	}
	if common.ManagedServiceFlavorChanged(data.InstanceFlavor, state.InstanceFlavor) {
		payload["resizeFlavor"] = data.InstanceFlavor.ValueString()
		changed = true
	}
	if !data.PluginWithVersion.Equal(state.PluginWithVersion) {
		payload["resizePlugins"] = joinPlugins(data.PluginWithVersion)
		changed = true
	}
	if changed {
		tflog.Debug(ctx, "Updating Jenkins resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, jenkinsServiceType, "jenkins", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating Jenkins", err.Error())
			return
		}
	}
	data.ID = state.ID
	data.AuditId = state.AuditId
	if err := r.loadFromAPI(ctx, engagementID, &data, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "Jenkins resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete sends DELETE /services/IKSJenkins with the Commvault cleanup fields of the live instance.
func (r *ResourceJenkins) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceJenkinsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting Jenkins resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	entity, err := common.FindManagedService[ResourceJenkinsAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Jenkins") {
		return
	}
	body := common.CommvaultDeleteBody(ref, entity.InstanceNamespace, entity.Backup, entity.ClusterID)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, jenkinsServiceType, "jenkins", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting Jenkins", err.Error())
		return
	}
	tflog.Info(ctx, "Jenkins resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceJenkins) ref(data *ResourceJenkinsModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(jenkinsServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

// joinPlugins renders the plugin list in the comma-separated wire format; null and unknown entries are skipped.
func joinPlugins(list types.List) string {
	plugins, _ := client.FrameworkStringListToSliceAndLookup(list.Elements())
	return strings.Join(plugins, ",")
}

// splitPlugins parses the comma-separated plugin list returned by the API, dropping blank entries.
func splitPlugins(raw string) []string {
	out := make([]string, 0)
	for _, p := range strings.Split(raw, ",") {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// applyFromAPI copies API entity fields into the Terraform model.
func applyFromAPI(ctx context.Context, data *ResourceJenkinsModel, entity *ResourceJenkinsAPIEntity, includeComputedNetworking bool) diag.Diagnostics {
	plugins, diags := types.ListValueFrom(ctx, types.StringType, splitPlugins(entity.PluginWithVersion))
	if diags.HasError() {
		return diags
	}
	data.ID = types.StringValue(entity.resolvedCIMasterID())
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.JenkinsBackup = types.StringValue(entity.Backup)
	data.JenkinsVersion = types.StringValue(entity.JenkinsVersion)
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		diags.AddError("Error Reading Jenkins", err.Error())
		return diags
	}
	data.StorageCapacity = types.Int64Value(storage)
	data.PluginWithVersion = plugins
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	if includeComputedNetworking {
		data.IngressURL = common.IngressURLFromAPI(entity.IngressURL)
	}
	data.InstanceFlavor = common.InstanceFlavorFromAPI(data.InstanceFlavor, entity.InstanceFlavor)
	pricingModel := entity.PricingModel
	if pricingModel == "" {
		pricingModel = entity.PersistentStoragePricingModel
	}
	if pricingModel != "" {
		data.PricingModel = types.StringValue(pricingModel)
	}
	if entity.StorageSku != "" {
		data.StorageFlavor = types.StringValue(entity.StorageSku)
	}
	return diags
}

// buildCreateBody validates the engagement scope and assembles the POST /services/IKSJenkins body.
// It also resolves the computed backup default on data so it is persisted to state.
func (r *ResourceJenkins) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceJenkinsModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	payload := common.CreateBase(ref)
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}

	data.JenkinsBackup = common.BackupFlagOrDefault(data.JenkinsBackup)
	payload["backup"] = data.JenkinsBackup.ValueString()
	payload["replicas"] = "1"
	payload["serviceType"] = jenkinsServiceType
	payload["selectFlavour"] = data.InstanceFlavor.ValueString()
	payload["version"] = data.JenkinsVersion.ValueString()
	if !data.PluginWithVersion.IsUnknown() {
		payload["plugins"] = joinPlugins(data.PluginWithVersion)
	}
	payload["pvcSize"] = data.StorageCapacity.ValueInt64()
	pricingModel := data.PricingModel.ValueString()
	payload["pricingModel"] = pricingModel
	payload["persistent-storage-pricing-model"] = pricingModel
	payload["storageSku"] = data.StorageFlavor.ValueString()
	return payload, nil
}
