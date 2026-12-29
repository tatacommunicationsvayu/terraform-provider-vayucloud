// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package opensearch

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

var (
	_ resource.Resource                = &ResourceOpenSearch{}
	_ resource.ResourceWithConfigure   = &ResourceOpenSearch{}
	_ resource.ResourceWithImportState = &ResourceOpenSearch{}
)

const opensearchServiceType = "IKSOpenSearch"

func NewResourceOpenSearch() resource.Resource {
	return &ResourceOpenSearch{}
}

type ResourceOpenSearch struct {
	client *client.Client
}

type ResourceOpenSearchModel struct {
	ID                types.String      `tfsdk:"id"`
	AuditID           types.String      `tfsdk:"audit_id"`
	BusinessUnitID    types.Int64       `tfsdk:"business_unit_id"`
	EnvironmentID     types.Int64       `tfsdk:"environment_id"`
	InstanceName      types.String      `tfsdk:"instance_name"`
	OpenSearchVersion types.String      `tfsdk:"opensearch_version"`
	InstanceFlavor    types.String      `tfsdk:"instance_flavor"`
	StorageCapacity   types.Int64       `tfsdk:"storage_capacity"`
	Replicas          types.Int64       `tfsdk:"replicas"`
	Password          types.String      `tfsdk:"password"`
	IngressURL        types.String      `tfsdk:"ingress_url"`
	Ports             types.List        `tfsdk:"ports"`
	Tags              []common.TagModel `tfsdk:"tags"`
}

type ResourceOpenSearchAPIEntity struct {
	AuditID           string                        `json:"instanceAuditId"`
	InstanceName      string                        `json:"name"`
	OpenSearchFlavor  string                        `json:"skuCode"`
	OpenSearchVersion string                        `json:"version"`
	OpenSearchReplica string                        `json:"replicas"`
	StorageCapacity   string                        `json:"volumeSize"`
	OpenSearchBackup  string                        `json:"backup"`
	CiMasterID        string                        `json:"ciMasterId"`
	Namespace         string                        `json:"namespace"`
	IngressURL        string                        `json:"ingressUrl"`
	Ports             common.FlexibleAPIStringSlice `json:"ports"`
}

func (r *ResourceOpenSearch) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_opensearch"
}

func (r *ResourceOpenSearch) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages IKSOpenSearch on VayuCloud PaaS (VKS v2 managed services API).",
		MarkdownDescription: "Manages **IKSOpenSearch** via `POST/PATCH/DELETE /services/IKSOpenSearch`. Supports flavor, replica count, and disk resize on update. Create always sends `backup: \"false\"`.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("OpenSearch instance")),
			"audit_id":         common.ResourceAuditID(),
			"ingress_url":      common.ResourceIngressURL(),
			"ports":            common.ResourceServicePorts(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_name":    common.ResourceInstanceName(),
			"opensearch_version": schema.StringAttribute{
				Description:         common.AttrVersionDesc,
				MarkdownDescription: common.AttrVersionReplaceMD,
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"instance_flavor":  common.ResourceInstanceFlavorRequired(),
			"storage_capacity": common.ResourceStorageCapacityInt64Required(),
			"replicas":         common.ResourceReplicasInt64(),
			"password":         common.ResourcePassword(true),
			"tags":             common.ResourceEngagementTags(),
		},
	}
}

func (r *ResourceOpenSearch) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

func (r *ResourceOpenSearch) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

func (r *ResourceOpenSearch) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceOpenSearchModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	tflog.Debug(ctx, "Creating OpenSearch resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})
	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, opensearchServiceType, "opensearch", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating OpenSearch", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, opensearchServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating OpenSearch", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditID = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "OpenSearch resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceOpenSearch) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceOpenSearchModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditID
	entity, err := common.ReadManagedServiceEntity[ResourceOpenSearchAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
	if err != nil {
		return err
	}
	tags, err := common.ReadServiceTags(ctx, r.client, entity.CiMasterID, engagementID, data.Tags)
	if err != nil {
		return err
	}
	data.Tags = tags
	if err := applyFromAPI(data, &entity, includeComputedNetworking); err != nil {
		return err
	}
	data.AuditID = common.PreserveResourceAuditID(priorAudit)
	return nil
}

func (r *ResourceOpenSearch) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceOpenSearchModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading OpenSearch")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceOpenSearch) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ResourceOpenSearchModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	ref := r.ref(&plan, engagementID)
	payload := common.PatchBase(ref.DeploymentName, ref.Namespace(), ref.BusinessUnitID)
	changed := false
	if common.ManagedServiceFlavorChanged(plan.InstanceFlavor, state.InstanceFlavor) {
		payload["resizeFlavor"] = plan.InstanceFlavor.ValueString()
		changed = true
	}
	if common.ChangedToKnown(plan.Replicas, state.Replicas) {
		payload["replicaCount"] = plan.Replicas.ValueInt64()
		changed = true
	}
	if common.ChangedToKnown(plan.StorageCapacity, state.StorageCapacity) {
		payload["resizeDisk"] = plan.StorageCapacity.ValueInt64()
		changed = true
	}
	tagsChanged, err := common.AddTagsPatch(ctx, r.client, engagementID, payload, plan.Tags, state.Tags)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Tags", err.Error())
		return
	}
	changed = changed || tagsChanged
	if changed {
		tflog.Debug(ctx, "Updating OpenSearch resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, opensearchServiceType, "opensearch", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating OpenSearch", err.Error())
			return
		}
	}
	plan.ID = state.ID
	plan.AuditID = state.AuditID
	if err := r.loadFromAPI(ctx, engagementID, &plan, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "OpenSearch resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  plan.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ResourceOpenSearch) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceOpenSearchModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting OpenSearch resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	body := common.ManagedServiceMinimalDeleteBody(ref)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, opensearchServiceType, "opensearch", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting OpenSearch", err.Error())
		return
	}
	tflog.Info(ctx, "OpenSearch resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceOpenSearch) ref(data *ResourceOpenSearchModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(opensearchServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

func (r *ResourceOpenSearch) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceOpenSearchModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	replicas := data.Replicas.ValueInt64()
	if replicas <= 0 {
		replicas = 1
		data.Replicas = types.Int64Value(replicas)
	}
	payload := common.CreateBase(ref)
	payload["version"] = data.OpenSearchVersion.ValueString()
	payload["selectFlavour"] = data.InstanceFlavor.ValueString()
	payload["pvcSize"] = data.StorageCapacity.ValueInt64()
	payload["replicas"] = replicas
	payload["password"] = data.Password.ValueString()
	payload["backup"] = "false"
	payload["serviceType"] = opensearchServiceType
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}
	return payload, nil
}

func applyFromAPI(data *ResourceOpenSearchModel, entity *ResourceOpenSearchAPIEntity, includeComputedNetworking bool) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	replicas, err := common.ParseAPIInt64("replicas", entity.OpenSearchReplica)
	if err != nil {
		return err
	}
	password := data.Password
	data.ID = types.StringValue(entity.CiMasterID)
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.OpenSearchVersion = types.StringValue(entity.OpenSearchVersion)
	data.InstanceFlavor = common.InstanceFlavorFromAPI(data.InstanceFlavor, entity.OpenSearchFlavor)
	data.StorageCapacity = types.Int64Value(storage)
	data.Replicas = types.Int64Value(replicas)
	data.Password = password
	if includeComputedNetworking {
		data.IngressURL = common.IngressURLFromAPI(entity.IngressURL)
		ports, err := common.PortsListFromAPI(entity.Ports)
		if err != nil {
			return err
		}
		data.Ports = ports
	}
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	return nil
}
