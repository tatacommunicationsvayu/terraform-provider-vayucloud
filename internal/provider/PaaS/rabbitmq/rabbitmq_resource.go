// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package rabbitmq

import (
	"context"
	"fmt"
	"strings"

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
	_ resource.Resource                = &ResourceRabbitMQ{}
	_ resource.ResourceWithConfigure   = &ResourceRabbitMQ{}
	_ resource.ResourceWithImportState = &ResourceRabbitMQ{}
)

const rabbitmqServiceType = "IKSRabbitMQ"

const (
	rabbitmqTypeStandalone = "Standalone"
	rabbitmqTypeHA         = "HA"
)

func NewResourceRabbitMQ() resource.Resource {
	return &ResourceRabbitMQ{}
}

type ResourceRabbitMQ struct {
	client *client.Client
}

type ResourceRabbitMQModel struct {
	ID              types.String      `tfsdk:"id"`
	AuditID         types.String      `tfsdk:"audit_id"`
	BusinessUnitID  types.Int64       `tfsdk:"business_unit_id"`
	EnvironmentID   types.Int64       `tfsdk:"environment_id"`
	InstanceName    types.String      `tfsdk:"instance_name"`
	DeploymentType  types.String      `tfsdk:"deployment_type"`
	RabbitMQVersion types.String      `tfsdk:"rabbitmq_version"`
	InstanceFlavor  types.String      `tfsdk:"instance_flavor"`
	StorageCapacity types.Int64       `tfsdk:"storage_capacity"`
	Replicas        types.Int64       `tfsdk:"replicas"`
	Username        types.String      `tfsdk:"username"`
	Password        types.String      `tfsdk:"password"`
	IngressURL      types.String      `tfsdk:"ingress_url"`
	URL             types.String      `tfsdk:"url"`
	Ports           types.List        `tfsdk:"ports"`
	Tags            []common.TagModel `tfsdk:"tags"`
}

type ResourceRabbitMQAPIEntity struct {
	AuditID           string                        `json:"instanceAuditId"`
	InstanceName      string                        `json:"name"`
	BusinessUnit      string                        `json:"departmentName"`
	Environment       string                        `json:"environmentName"`
	Cluster           string                        `json:"clusterName"`
	RabbitMQFlavor    string                        `json:"skuCode"`
	RabbitMQVersion   string                        `json:"version"`
	RabbitMQType      string                        `json:"mode"`
	RabbitMQReplica   string                        `json:"replicas"`
	StorageCapacity   string                        `json:"volumeSize"`
	RabbitMQBackup    string                        `json:"backup"`
	ClusterID         int64                         `json:"clusterId"`
	InstanceNamespace string                        `json:"instanceNamespace"`
	CiMasterID        string                        `json:"ciMasterID"`
	CiMasterId        string                        `json:"ciMasterId"`
	Username          string                        `json:"userName"`
	Namespace         string                        `json:"namespace"`
	IngressURL        string                        `json:"ingressUrl"`
	URL               string                        `json:"url"`
	Ports             common.FlexibleAPIStringSlice `json:"ports"`
}

func (r *ResourceRabbitMQ) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rabbitmq"
}

func (r *ResourceRabbitMQ) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages IKSRabbitMQ on VayuCloud PaaS (VKS v2 managed services API).",
		MarkdownDescription: "Manages **IKSRabbitMQ** via `POST/PATCH/DELETE /services/IKSRabbitMQ`. Supports Standalone and HA modes, flavor and disk resize, replica changes, and tags. Commvault backup is not supported; create always sends `backup: \"false\"`.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("RabbitMQ instance")),
			"audit_id":         common.ResourceAuditID(),
			"ingress_url":      common.ResourceIngressURL(),
			"url":              common.ResourceRabbitMQDashboardURL(),
			"ports":            common.ResourceServicePorts(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_name":    common.ResourceInstanceName(),
			"deployment_type": schema.StringAttribute{
				Description: "Deployment topology sent as API `Type`: `Standalone` or `HA`.",
				Required:    true,
			},
			"rabbitmq_version": schema.StringAttribute{
				Description:         common.AttrVersionDesc,
				MarkdownDescription: common.AttrVersionReplaceMD,
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"instance_flavor":  common.ResourceInstanceFlavorRequired(),
			"storage_capacity": common.ResourceStorageCapacityInt64Required(),
			"replicas":         common.ResourceReplicasInt64(),
			"username": schema.StringAttribute{
				Description: "RabbitMQ administrator username.",
				Required:    true,
			},
			"password": common.ResourcePassword(true),
			"tags":     common.ResourceEngagementTags(),
		},
	}
}

func (r *ResourceRabbitMQ) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

func (r *ResourceRabbitMQ) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

func (r *ResourceRabbitMQ) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceRabbitMQModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	tflog.Debug(ctx, "Creating RabbitMQ resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})
	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, rabbitmqServiceType, "rabbitmq", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating RabbitMQ", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, rabbitmqServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating RabbitMQ", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditID = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "RabbitMQ resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceRabbitMQ) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceRabbitMQModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditID
	entity, err := common.ReadManagedServiceEntity[ResourceRabbitMQAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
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
	data.AuditID = common.PreserveResourceAuditID(priorAudit)
	return nil
}

func (r *ResourceRabbitMQ) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceRabbitMQModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading RabbitMQ")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceRabbitMQ) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ResourceRabbitMQModel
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
	if common.ChangedToKnown(plan.DeploymentType, state.DeploymentType) {
		payload["Type"] = plan.DeploymentType.ValueString()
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
	if common.ManagedServiceFlavorChanged(plan.InstanceFlavor, state.InstanceFlavor) {
		payload["resizeFlavor"] = plan.InstanceFlavor.ValueString()
		changed = true
	}
	tagsChanged, err := common.AddTagsPatch(ctx, r.client, engagementID, payload, plan.Tags, state.Tags)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Tags", err.Error())
		return
	}
	changed = changed || tagsChanged
	if changed {
		tflog.Debug(ctx, "Updating RabbitMQ resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, rabbitmqServiceType, "rabbitmq", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating RabbitMQ", err.Error())
			return
		}
	}
	plan.ID = state.ID
	plan.AuditID = state.AuditID
	if err := r.loadFromAPI(ctx, engagementID, &plan, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "RabbitMQ resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  plan.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ResourceRabbitMQ) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceRabbitMQModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}
	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting RabbitMQ resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	body := common.ManagedServiceMinimalDeleteBody(ref)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, rabbitmqServiceType, "rabbitmq", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting RabbitMQ", err.Error())
		return
	}
	tflog.Info(ctx, "RabbitMQ resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceRabbitMQ) ref(data *ResourceRabbitMQModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(rabbitmqServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

func (r *ResourceRabbitMQ) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceRabbitMQModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	deploymentType := data.DeploymentType.ValueString()
	replicas := data.Replicas.ValueInt64()
	if replicas <= 0 {
		if deploymentType == rabbitmqTypeHA {
			replicas = 3
		} else {
			replicas = 1
		}
		data.Replicas = types.Int64Value(replicas)
	}
	if deploymentType == rabbitmqTypeHA && replicas != 3 && replicas != 5 {
		return nil, fmt.Errorf("when deployment_type is HA, replicas must be 3 or 5")
	}
	if deploymentType == rabbitmqTypeStandalone && replicas != 1 {
		return nil, fmt.Errorf("when deployment_type is Standalone, replicas must be 1")
	}
	payload := common.CreateBase(ref)
	payload["version"] = data.RabbitMQVersion.ValueString()
	payload["selectFlavour"] = data.InstanceFlavor.ValueString()
	payload["pvcSize"] = data.StorageCapacity.ValueInt64()
	payload["replicas"] = replicas
	payload["username"] = data.Username.ValueString()
	payload["password"] = data.Password.ValueString()
	payload["backup"] = "false"
	payload["serviceType"] = rabbitmqServiceType
	if deploymentType == rabbitmqTypeHA {
		payload["Type"] = rabbitmqTypeHA
	}
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}
	return payload, nil
}

func applyFromAPI(data *ResourceRabbitMQModel, entity *ResourceRabbitMQAPIEntity, includeComputedNetworking bool) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	replicas, err := common.ParseAPIInt64("replicas", entity.RabbitMQReplica)
	if err != nil {
		return err
	}
	password := data.Password
	data.ID = types.StringValue(entity.resolvedCIMasterID())
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.DeploymentType = types.StringValue(rabbitmqDeploymentTypeFromAPI(entity.RabbitMQType, replicas))
	data.RabbitMQVersion = types.StringValue(entity.RabbitMQVersion)
	data.InstanceFlavor = common.InstanceFlavorFromAPI(data.InstanceFlavor, entity.RabbitMQFlavor)
	data.StorageCapacity = types.Int64Value(storage)
	data.Replicas = types.Int64Value(replicas)
	data.Password = password
	if apiStringMeaningful(entity.Username) {
		data.Username = types.StringValue(strings.TrimSpace(entity.Username))
	}
	if includeComputedNetworking {
		data.IngressURL = terraformStringFromAPI(entity.IngressURL)
		data.URL = terraformStringFromAPI(entity.URL)
		ports, err := common.PortsListFromAPI(entity.Ports)
		if err != nil {
			return err
		}
		data.Ports = ports
	}
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	return nil
}
