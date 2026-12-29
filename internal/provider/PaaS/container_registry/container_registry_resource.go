// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package container_registry

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

const containerRegistryServiceType = "IKSContainerRegistry"

var (
	_ resource.Resource                = &ResourceContainerRegistry{}
	_ resource.ResourceWithConfigure   = &ResourceContainerRegistry{}
	_ resource.ResourceWithImportState = &ResourceContainerRegistry{}
)

// NewResourceContainerRegistry constructs the vayucloud_container_registry managed-service resource.
func NewResourceContainerRegistry() resource.Resource {
	return &ResourceContainerRegistry{}
}

// ResourceContainerRegistry manages IKSContainerRegistry via POST/PATCH/DELETE /services/IKSContainerRegistry.
type ResourceContainerRegistry struct {
	client *client.Client
}

// ResourceContainerRegistryModel is Terraform state for vayucloud_container_registry.
type ResourceContainerRegistryModel struct {
	ID                      types.String      `tfsdk:"id"`
	AuditID                 types.String      `tfsdk:"audit_id"`
	BusinessUnitID          types.Int64       `tfsdk:"business_unit_id"`
	EnvironmentID           types.Int64       `tfsdk:"environment_id"`
	InstanceName            types.String      `tfsdk:"instance_name"`
	RegistryVersion         types.String      `tfsdk:"registry_version"`
	Password                types.String      `tfsdk:"password"`
	StorageCapacity         types.Int64       `tfsdk:"storage_capacity"`
	ContainerRegistryBackup types.String      `tfsdk:"container_registry_backup"`
	Tags                    []common.TagModel `tfsdk:"tags"`
}

// ResourceContainerRegistryAPIEntity mirrors listManagedServices rows for IKSContainerRegistry.
type ResourceContainerRegistryAPIEntity struct {
	AuditID           string `json:"instanceAuditId"`
	Backup            string `json:"backup"`
	Version           string `json:"version"`
	InstanceName      string `json:"name"`
	StorageCapacity   string `json:"volumeSize"`
	ClusterID         int64  `json:"clusterId"`
	InstanceNamespace string `json:"instanceNamespace"`
	EndpointID        int64  `json:"endpointId"`
	CpuLimit          string `json:"maxCpuLimit"`
	MemoryLimit       string `json:"maxMemLimit"`
	CiMasterID        string `json:"ciMasterId"`
	DepartmentName    string `json:"departmentName"`
	Environment       string `json:"environmentName"`
	Cluster           string `json:"clusterName"`
	Namespace         string `json:"namespace"`
}

func (r *ResourceContainerRegistry) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_container_registry"
}

func (r *ResourceContainerRegistry) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed container registry service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed container registry (`IKSContainerRegistry`) within a PaaS engagement scope. Supports storage resize, platform backup toggles, and tag association.\n\nChanging `engagement_id`, `business_unit_id`, `environment_id`, `instance_name`, or `registry_version` forces replacement.\n\n`password` is write-only and must remain in configuration after import.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("container registry instance")),
			"audit_id":         common.ResourceAuditID(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_name":    common.ResourceInstanceName(),
			"registry_version": schema.StringAttribute{
				Description:         common.AttrVersionDesc,
				MarkdownDescription: common.AttrVersionReplaceMD,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"password":                  common.ResourcePassword(true),
			"storage_capacity":          common.ResourceStorageCapacityInt64(),
			"container_registry_backup": common.ResourcePlatformBackup(),
			"tags":                      common.ResourceEngagementTags(),
		},
	}
}

func (r *ResourceContainerRegistry) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

func (r *ResourceContainerRegistry) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

func (r *ResourceContainerRegistry) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceContainerRegistryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating Container Registry resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, containerRegistryServiceType, "container_registry", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Container Registry", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, containerRegistryServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Container Registry", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditID = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "Container Registry resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceContainerRegistry) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceContainerRegistryModel) error {
	priorAudit := data.AuditID
	entity, err := common.ReadManagedServiceEntity[ResourceContainerRegistryAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
	if err != nil {
		return err
	}
	tags, err := common.ReadServiceTags(ctx, r.client, entity.CiMasterID, engagementID, data.Tags)
	if err != nil {
		return err
	}
	data.Tags = tags
	if err := applyFromAPI(data, &entity); err != nil {
		return err
	}
	data.AuditID = common.PreserveResourceAuditID(priorAudit)
	return nil
}

func (r *ResourceContainerRegistry) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceContainerRegistryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Container Registry")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceContainerRegistry) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourceContainerRegistryModel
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
	entity, err := common.FindManagedService[ResourceContainerRegistryAPIEntity](ctx, r.client, ref)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Container Registry", err.Error())
		return
	}

	payload := common.PatchBase(ref.DeploymentName, ref.Namespace(), ref.BusinessUnitID)
	changed := false
	if common.ChangedToKnown(data.ContainerRegistryBackup, state.ContainerRegistryBackup) {
		payload["backupAction"] = common.CommvaultBackupAction(data.ContainerRegistryBackup.ValueString(), entity.InstanceNamespace, entity.ClusterID)
		changed = true
	} else {
		data.ContainerRegistryBackup = types.StringValue(entity.Backup)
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
	} else {
		storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Container Registry", err.Error())
			return
		}
		data.StorageCapacity = types.Int64Value(storage)
	}
	if changed {
		tflog.Debug(ctx, "Updating Container Registry resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, containerRegistryServiceType, "container_registry", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating Container Registry", err.Error())
			return
		}
	}
	data.ID = state.ID
	data.AuditID = state.AuditID
	if err := r.loadFromAPI(ctx, engagementID, &data); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "Container Registry resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceContainerRegistry) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceContainerRegistryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting Container Registry resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	entity, err := common.FindManagedService[ResourceContainerRegistryAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Container Registry") {
		return
	}
	body := common.CommvaultDeleteBody(ref, entity.InstanceNamespace, entity.Backup, entity.ClusterID)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, containerRegistryServiceType, "container_registry", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting Container Registry", err.Error())
		return
	}
	tflog.Info(ctx, "Container Registry resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceContainerRegistry) ref(data *ResourceContainerRegistryModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(containerRegistryServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

func applyFromAPI(data *ResourceContainerRegistryModel, entity *ResourceContainerRegistryAPIEntity) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	data.ID = types.StringValue(entity.CiMasterID)
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.ContainerRegistryBackup = types.StringValue(entity.Backup)
	data.RegistryVersion = types.StringValue(entity.Version)
	data.StorageCapacity = types.Int64Value(storage)
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	return nil
}

func (r *ResourceContainerRegistry) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceContainerRegistryModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	payload := common.CreateBase(ref)
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}

	data.ContainerRegistryBackup = common.BackupFlagOrDefault(data.ContainerRegistryBackup)
	payload["backup"] = data.ContainerRegistryBackup.ValueString()
	payload["replicas"] = "1"
	payload["serviceType"] = containerRegistryServiceType
	payload["version"] = data.RegistryVersion.ValueString()
	payload["password"] = data.Password.ValueString()

	pvcSize := int64(1)
	if !data.StorageCapacity.IsNull() && !data.StorageCapacity.IsUnknown() && data.StorageCapacity.ValueInt64() != 0 {
		pvcSize = data.StorageCapacity.ValueInt64()
	} else {
		data.StorageCapacity = types.Int64Value(1)
	}
	payload["pvcSize"] = pvcSize
	return payload, nil
}
