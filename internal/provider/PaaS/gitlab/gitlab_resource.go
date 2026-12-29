// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package gitlab

import (
	"context"
	"fmt"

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
	_ resource.Resource                = &ResourceGitlab{}
	_ resource.ResourceWithConfigure   = &ResourceGitlab{}
	_ resource.ResourceWithImportState = &ResourceGitlab{}
)

const gitlabServiceType = "IKSGitlab"

// NewResourceGitlab constructs a Terraform plugin framework resource for managed GitLab.
//
// Purpose: Factory function registered with the provider to expose the gitlab resource.
// Description: Returns a new ResourceGitlab instance with no configured API client.
// Parameters: None.
// Returns: resource.Resource implementation for GitLab managed services.
func NewResourceGitlab() resource.Resource {
	return &ResourceGitlab{}
}

// ResourceGitlab implements the Terraform resource for VayuCloud managed GitLab (IKSGitlab).
//
// Purpose: CRUD lifecycle and schema for GitLab PaaS instances.
// Description: Holds the configured API client and implements resource.Resource.
type ResourceGitlab struct {
	client *client.Client
}

// ResourceGitlabModel is the Terraform state/plan model for vayucloud_gitlab.
//
// Purpose: Binds Terraform attribute names (tfsdk tags) to framework types for CRUD operations.
// Description: Represents user-configurable and computed fields for a GitLab instance.
type ResourceGitlabModel struct {
	ID              types.String      `tfsdk:"id"`
	Backup          types.String      `tfsdk:"gitlab_backup"`
	BusinessUnitID  types.Int64       `tfsdk:"business_unit_id"`
	EnvironmentID   types.Int64       `tfsdk:"environment_id"`
	Flavor          types.String      `tfsdk:"instance_flavor"`
	GitlabVersion   types.String      `tfsdk:"gitlab_version"`
	InstanceName    types.String      `tfsdk:"instance_name"`
	Password        types.String      `tfsdk:"password"`
	StorageCapacity types.Int64       `tfsdk:"storage_capacity"`
	PricingModel    types.String      `tfsdk:"pricing_model"`
	StorageFlavor   types.String      `tfsdk:"storage_flavor"`
	AuditId         types.String      `tfsdk:"audit_id"`
	IngressURL      types.String      `tfsdk:"ingress_url"`
	Tags            []common.TagModel `tfsdk:"tags"`
}

// ResourceGitlabAPIEntity mirrors a GitLab instance returned by the PaaS listManagedServices API.
//
// Purpose: JSON deserialization and state mapping from API responses.
// Description: Includes user-facing fields and internal cluster/namespace identifiers.
type ResourceGitlabAPIEntity struct {
	AuditId         string `json:"instanceAuditId"`
	Backup          string `json:"backup"`
	Flavor          string `json:"skuCode"`
	GitlabVersion   string `json:"version"`
	InstanceName    string `json:"name"`
	StorageCapacity string `json:"volumeSize"`
	Namespace       string `json:"namespace"`
	// internal
	ClusterID                     int64  `json:"clusterId"`
	InstanceNamespace             string `json:"instanceNamespace"`
	EndpointID                    int64  `json:"endpointId"`
	CpuLimit                      string `json:"maxCpuLimit"`
	MemoryLimit                   string `json:"maxMemLimit"`
	CiMasterID                    string `json:"ciMasterID"`
	CiMasterId                    string `json:"ciMasterId"`
	DepartmentName                string `json:"departmentName"`
	Environment                   string `json:"environmentName"`
	Cluster                       string `json:"clusterName"`
	IngressURL                    string `json:"ingressUrl"`
	PricingModel                  string `json:"pricingModel"`
	PersistentStoragePricingModel string `json:"persistentStoragePricingModel"`
	StorageSku                    string `json:"storageSku"`
}

func (e *ResourceGitlabAPIEntity) resolvedCIMasterID() string {
	if e.CiMasterID != "" {
		return e.CiMasterID
	}
	return e.CiMasterId
}

// Metadata sets the Terraform resource type name for this resource.
//
// Purpose: Satisfy resource.Resource.Metadata.
// Description: Sets TypeName to "<provider>_gitlab".
// Parameters: ctx — request context; req — metadata request with ProviderTypeName; resp — response to populate.
// Returns: None; TypeName is written to resp.
func (r *ResourceGitlab) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gitlab"
}

// Schema defines the Terraform schema for vayucloud_gitlab.
//
// Purpose: Satisfy resource.Resource.Schema.
// Description: Declares engagement scope, GitLab version, flavor, storage, backup, credentials, and tags.
// Parameters: ctx — request context; req — schema request; resp — response to populate with schema.
// Returns: None; schema is written to resp.Schema.
func (r *ResourceGitlab) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed GitLab service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed GitLab service (`IKSGitlab`) within a PaaS engagement scope. Supports storage resize, optional flavor, platform backup toggles, and tag association.\n\nChanging `engagement_id`, `business_unit_id`, `environment_id`, `instance_name`, or `gitlab_version` forces replacement.\n\n`password` is write-only and must remain in configuration after import. After read, `instance_flavor` in state may include CPU and memory limits appended by the API.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("GitLab instance")),
			"audit_id":         common.ResourceAuditID(),
			"ingress_url":      common.ResourceIngressURL(),
			"gitlab_backup":    common.ResourcePlatformBackup(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_flavor":  common.ResourceInstanceFlavorOptional(),
			"gitlab_version": schema.StringAttribute{
				Description:         common.AttrVersionDesc,
				MarkdownDescription: common.AttrVersionReplaceMD,
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"instance_name":    common.ResourceInstanceName(),
			"password":         common.ResourcePassword(true),
			"storage_capacity": common.ResourceStorageCapacityInt64(),
			"pricing_model": schema.StringAttribute{
				Description:         "Pricing model for compute and persistent storage (for example, reserved_1). Create-only; sent as pricingModel and persistent-storage-pricing-model. Cannot be changed in place.",
				MarkdownDescription: "Pricing model (for example, `reserved_1`). **Create-only** — maps to `pricingModel` and `persistent-storage-pricing-model` on POST. Updates do not send this field; changing it forces replacement.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"storage_flavor": schema.StringAttribute{
				Description:         "Storage SKU for GitLab persistent volume (for example, VGS.ST). Create-only (storageSku on POST). Cannot be changed in place.",
				MarkdownDescription: "Storage flavor / `storageSku` (for example, `VGS.ST`). **Create-only** — not sent on PATCH. Changing it forces replacement.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"tags": common.ResourceEngagementTags(),
		},
	}
}

// Configure injects the provider-configured API client into the resource.
func (r *ResourceGitlab) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

// ImportState accepts common.CIMasterImportIDFormat only. Read uses POST /resources/info with `id`.
// Scope and instance_name must be in config; password is write-only and must be set in config.
func (r *ResourceGitlab) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

// Create submits POST /services/IKSGitlab and waits for the audit workflow to complete.
func (r *ResourceGitlab) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceGitlabModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating GitLab resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, gitlabServiceType, "gitlab", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating GitLab", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, gitlabServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating GitLab", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditId = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "GitLab resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceGitlab) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceGitlabModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditId
	entity, err := common.ReadManagedServiceEntity[ResourceGitlabAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
	if err != nil {
		return err
	}
	tags, err := common.ReadServiceTags(ctx, r.client, entity.resolvedCIMasterID(), engagementID, data.Tags)
	if err != nil {
		return err
	}
	data.Tags = tags
	if err := applyFromAPI(data, &entity, includeComputedNetworking); err != nil {
		return err
	}
	data.AuditId = common.PreserveResourceAuditID(priorAudit)
	return nil
}

// Read refreshes state from listManagedServices and the associated tags.
func (r *ResourceGitlab) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceGitlabModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading GitLab")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update sends a single PATCH /services/IKSGitlab with every changed backup, tag, storage, and flavor field.
func (r *ResourceGitlab) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourceGitlabModel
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
	entity, err := common.FindManagedService[ResourceGitlabAPIEntity](ctx, r.client, ref)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading GitLab", err.Error())
		return
	}

	payload := common.PatchBase(ref.DeploymentName, ref.Namespace(), ref.BusinessUnitID)
	changed := false
	if common.ChangedToKnown(data.Backup, state.Backup) {
		payload["backupAction"] = common.CommvaultBackupAction(data.Backup.ValueString(), entity.InstanceNamespace, entity.ClusterID)
		changed = true
	} else {
		data.Backup = types.StringValue(entity.Backup)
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
			resp.Diagnostics.AddError("Error Reading GitLab", err.Error())
			return
		}
		data.StorageCapacity = types.Int64Value(storage)
	}
	if common.ManagedServiceFlavorChanged(data.Flavor, state.Flavor) {
		payload["resizeFlavor"] = data.Flavor.ValueString()
		changed = true
	}
	if changed {
		tflog.Debug(ctx, "Updating GitLab resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, gitlabServiceType, "gitlab", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating GitLab", err.Error())
			return
		}
	}
	data.ID = state.ID
	data.AuditId = state.AuditId
	if err := r.loadFromAPI(ctx, engagementID, &data, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "GitLab resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete sends DELETE /services/IKSGitlab with the Commvault cleanup fields of the live instance.
func (r *ResourceGitlab) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceGitlabModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting GitLab resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	entity, err := common.FindManagedService[ResourceGitlabAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading GitLab") {
		return
	}
	body := common.CommvaultDeleteBody(ref, entity.InstanceNamespace, entity.Backup, entity.ClusterID)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, gitlabServiceType, "gitlab", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting GitLab", err.Error())
		return
	}
	tflog.Info(ctx, "GitLab resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceGitlab) ref(data *ResourceGitlabModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(gitlabServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

// applyFromAPI copies API entity fields into the Terraform model (password is write-only and never read back).
func applyFromAPI(data *ResourceGitlabModel, entity *ResourceGitlabAPIEntity, includeComputedNetworking bool) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	data.ID = types.StringValue(entity.resolvedCIMasterID())
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.Backup = types.StringValue(entity.Backup)
	data.GitlabVersion = types.StringValue(entity.GitlabVersion)
	data.StorageCapacity = types.Int64Value(storage)
	if !common.InstanceFlavorFromAPI(data.Flavor, entity.Flavor).Equal(data.Flavor) {
		data.Flavor = types.StringValue(fmt.Sprintf("%s(%s-%s)", entity.Flavor, entity.CpuLimit, entity.MemoryLimit))
	}
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	if includeComputedNetworking {
		data.IngressURL = common.IngressURLFromAPI(entity.IngressURL)
	}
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
	return nil
}

// buildCreateBody validates the engagement scope and assembles the POST /services/IKSGitlab body.
// It also resolves computed defaults (backup, storage_capacity) on data so they are persisted to state.
func (r *ResourceGitlab) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceGitlabModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	payload := common.CreateBase(ref)
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}

	data.Backup = common.BackupFlagOrDefault(data.Backup)
	payload["backup"] = data.Backup.ValueString()
	payload["selectFlavour"] = data.Flavor.ValueString()
	payload["version"] = data.GitlabVersion.ValueString()
	payload["password"] = data.Password.ValueString()
	payload["replicas"] = 1
	payload["pvcSize"] = data.StorageCapacity.ValueInt64()
	payload["serviceType"] = gitlabServiceType
	pricingModel := data.PricingModel.ValueString()
	payload["pricingModel"] = pricingModel
	payload["persistent-storage-pricing-model"] = pricingModel
	payload["storageSku"] = data.StorageFlavor.ValueString()
	return payload, nil
}
