// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kafka

import (
	"context"
	"errors"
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
	_ resource.Resource                = &ResourceKafka{}
	_ resource.ResourceWithConfigure   = &ResourceKafka{}
	_ resource.ResourceWithImportState = &ResourceKafka{}
)

// kafkaServiceType is the PaaS managed-service type identifier for Kafka.
const kafkaServiceType = "IKSKafka"

const (
	kafkaTypeHA         = "HA"
	kafkaTypeStandalone = "standalone"
)

// NewResourceKafka constructs a Terraform plugin framework resource for managed Kafka.
//
// Purpose: Factory function registered with the provider to expose the kafka resource.
// Description: Returns a new ResourceKafka instance with no configured API client.
// Parameters: None.
// Returns: resource.Resource implementation for Kafka managed services.
func NewResourceKafka() resource.Resource {
	return &ResourceKafka{}
}

// ResourceKafka implements the Terraform resource for VayuCloud managed Kafka (IKSKafka).
//
// Purpose: CRUD lifecycle and schema for Kafka PaaS instances.
// Description: Holds the configured API client and implements resource.Resource.
type ResourceKafka struct {
	client *client.Client
}

// ResourceKafkaModel is the Terraform state/plan model for vayucloud_kafka.
//
// Purpose: Binds Terraform attribute names (tfsdk tags) to framework types for CRUD operations.
// Description: Represents user-configurable and computed fields for a Kafka instance.
type ResourceKafkaModel struct {
	AuditId                         types.String                                       `tfsdk:"audit_id"`
	Id                              types.String                                       `tfsdk:"id"`
	BusinessUnitID                  types.Int64                                        `tfsdk:"business_unit_id"`
	EnableKafkaBackup               types.String                                       `tfsdk:"enable_kafka_backup"`
	ConfigurationAndStorageCapacity *ResourceKafkaConfigurationAndStorageCapacityModel `tfsdk:"configuration_and_storage_capacity"`
	EnvironmentID                   types.Int64                                        `tfsdk:"environment_id"`
	InstanceName                    types.String                                       `tfsdk:"instance_name"`
	KafkaVersion                    types.String                                       `tfsdk:"kafka_version"`
	IngressURL                      types.String                                       `tfsdk:"ingress_url"`
	Ports                           types.List                                         `tfsdk:"ports"`
	Tags                            []common.TagModel                                  `tfsdk:"tags"`
}

// ResourceKafkaConfigurationAndStorageCapacityModel maps the configuration_and_storage_capacity block.
type ResourceKafkaConfigurationAndStorageCapacityModel struct {
	KafkaType       types.String `tfsdk:"kafka_type"`
	KafkaFlavor     types.String `tfsdk:"kafka_flavor"`
	Password        types.String `tfsdk:"password"`
	Replicas        types.Int64  `tfsdk:"replicas"`
	StorageCapacity types.Int64  `tfsdk:"storage_capacity"`
}

// ResourceKafkaAPIEntity mirrors a Kafka instance returned by the PaaS API.
//
// Purpose: JSON deserialization and state mapping from API responses.
// Description: Includes user-facing fields and internal cluster/namespace identifiers.
type ResourceKafkaAPIEntity struct {
	BusinessUnit      string `json:"departmentName"`
	DataCenter        string `json:"data_center"`
	EnableKafkaBackup string `json:"backup"`
	Environment       string `json:"environmentName"`
	InstanceName      string `json:"name"`
	Cluster           string `json:"clusterName"`
	KafkaFlavor       string `json:"skuCode"`
	KafkaType         string `json:"mode"`
	KafkaVersion      string `json:"version"`
	Replica           string `json:"replicas"`
	AuditId           string `json:"instanceAuditId"`
	Storage           string `json:"volumeSize"`
	// internal purpose
	ClusterID         int64                         `json:"clusterId"`
	InstanceNamespace string                        `json:"instanceNamespace"`
	EndpointID        int64                         `json:"endpointId"`
	CpuLimit          string                        `json:"maxCpuLimit"`
	MemoryLimit       string                        `json:"maxMemLimit"`
	CiMasterID        string                        `json:"ciMasterId"`
	Namespace         string                        `json:"namespace"`
	IngressURL        string                        `json:"ingressUrl"`
	Ports             common.FlexibleAPIStringSlice `json:"ports"`
}

// Metadata sets the Terraform resource type name for this resource.
//
// Purpose: Satisfy resource.Resource.Metadata.
// Description: Sets TypeName to "<provider>_kafka".
// Parameters: ctx — request context; req — metadata request with ProviderTypeName; resp — response to populate.
// Returns: None; TypeName is written to resp.
func (r *ResourceKafka) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kafka"
}

// Schema defines the Terraform schema for vayucloud_kafka.
//
// Purpose: Satisfy resource.Resource.Schema.
// Description: Declares engagement scope, Kafka type/version, flavor, replicas, storage, backup, and tags.
// Parameters: ctx — request context; req — schema request; resp — response to populate with schema.
// Returns: None; schema is written to resp.Schema.
func (r *ResourceKafka) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed Apache Kafka service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed Apache Kafka service (`IKSKafka`) within a PaaS engagement scope. Supports standalone and HA deployment modes with flavor, replica, storage, backup, and tag updates.\n\nChanging `engagement_id`, `business_unit_id`, `environment_id`, `instance_name`, or `kafka_version` forces replacement.\n\n`password` inside `configuration_and_storage_capacity` is write-only. When `kafka_type` is `HA`, `replicas` must be `3` or `5` if set at create. Downgrading from HA mode is rejected on update.",
		Attributes: map[string]schema.Attribute{
			"id":                  common.ResourceComputedID(common.AttrResourceIDDesc("Kafka instance")),
			"audit_id":            common.ResourceAuditID(),
			"ingress_url":         common.ResourceIngressURL(),
			"ports":               common.ResourceServicePorts(),
			"business_unit_id":    common.ResourceBusinessUnitID(),
			"environment_id":      common.ResourceEnvironmentID(),
			"enable_kafka_backup": common.ResourcePlatformBackup(),
			"configuration_and_storage_capacity": schema.SingleNestedAttribute{
				Description:         "Kafka configuration and storage capacity.",
				MarkdownDescription: "Kafka configuration and storage capacity. When set: `kafka_type` and `kafka_flavor` and `password` are required; `replicas` and `storage_capacity` are optional and computed. For HA mode at create, `replicas` must be `3` or `5` when set.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"kafka_type": schema.StringAttribute{
						Description:         "Kafka deployment mode (for example, `HA` or `standalone`).",
						MarkdownDescription: "Kafka deployment mode (for example, `HA` or `standalone`).",
						Required:            true,
					},
					"kafka_flavor": schema.StringAttribute{
						Description:         common.AttrInstanceFlavorDesc,
						MarkdownDescription: common.AttrInstanceFlavorMD,
						Required:            true,
					},
					"password":         common.ResourcePassword(true),
					"replicas":         common.ResourceReplicasInt64(),
					"storage_capacity": common.ResourceStorageCapacityInt64(),
				},
			},
			"instance_name": common.ResourceInstanceName(),
			"kafka_version": schema.StringAttribute{
				Description:         common.AttrVersionDesc,
				MarkdownDescription: common.AttrVersionReplaceMD,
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
func (r *ResourceKafka) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

// ImportState accepts common.CIMasterImportIDFormat only. Read uses POST /resources/info with `id`.
// Scope and instance_name must be in config; password is write-only and must be set in config.
func (r *ResourceKafka) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

// Create submits POST /services/IKSKafka and waits for the audit workflow to complete.
func (r *ResourceKafka) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceKafkaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating Kafka resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, kafkaServiceType, "kafka", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Kafka", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, kafkaServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Kafka", err.Error())
		return
	}
	data.Id = types.StringValue(ciMasterID)
	data.AuditId = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "Kafka resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceKafka) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceKafkaModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditId
	entity, err := common.ReadManagedServiceEntity[ResourceKafkaAPIEntity](ctx, r.client, r.ref(data, engagementID), data.Id)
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
	data.AuditId = common.PreserveResourceAuditID(priorAudit)
	return nil
}

// Read refreshes state from listManagedServices and the associated tags.
func (r *ResourceKafka) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceKafkaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Kafka")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update sends a single PATCH /services/IKSKafka with every changed flavor, replica, type, storage, backup, and tag field.
func (r *ResourceKafka) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourceKafkaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	planCfg := kafkaConfigurationBlock(&data)
	stateCfg := kafkaConfigurationBlockOrEmpty(state.ConfigurationAndStorageCapacity)
	replicas, err := kafkaReplicas(*planCfg)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Kafka", err.Error())
		return
	}
	planCfg.Replicas = types.Int64Value(replicas)
	if !planCfg.KafkaType.Equal(stateCfg.KafkaType) &&
		stateCfg.KafkaType.ValueString() == kafkaTypeHA && planCfg.KafkaType.ValueString() != kafkaTypeHA {
		resp.Diagnostics.AddError("Error Updating Kafka", "Downgrade not allowed from High Availability")
		return
	}

	ref := r.ref(&data, engagementID)
	entity, err := common.FindManagedService[ResourceKafkaAPIEntity](ctx, r.client, ref)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Kafka", err.Error())
		return
	}

	payload := common.PatchBase(ref.DeploymentName, ref.Namespace(), ref.BusinessUnitID)
	changed := false
	if common.ManagedServiceFlavorChanged(planCfg.KafkaFlavor, stateCfg.KafkaFlavor) {
		payload["resizeFlavor"] = planCfg.KafkaFlavor.ValueString()
		changed = true
	}
	if common.ChangedToKnown(planCfg.Replicas, stateCfg.Replicas) {
		payload["replicaCount"] = planCfg.Replicas.ValueInt64()
		changed = true
	} else {
		replicas, err := common.ParseAPIInt64("replicas", entity.Replica)
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Kafka", err.Error())
			return
		}
		planCfg.Replicas = types.Int64Value(replicas)
	}
	if !planCfg.KafkaType.Equal(stateCfg.KafkaType) {
		payload["Type"] = planCfg.KafkaType.ValueString()
		changed = true
	}
	if common.ChangedToKnown(planCfg.StorageCapacity, stateCfg.StorageCapacity) {
		payload["resizeDisk"] = planCfg.StorageCapacity.ValueInt64()
		changed = true
	} else {
		storage, err := common.ParseAPIInt64("volumeSize", entity.Storage)
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Kafka", err.Error())
			return
		}
		planCfg.StorageCapacity = types.Int64Value(storage)
	}
	if common.ChangedToKnown(data.EnableKafkaBackup, state.EnableKafkaBackup) {
		payload["backupAction"] = common.CommvaultBackupAction(data.EnableKafkaBackup.ValueString(), entity.InstanceNamespace, entity.ClusterID)
		changed = true
	} else {
		data.EnableKafkaBackup = types.StringValue(entity.EnableKafkaBackup)
	}
	tagsChanged, err := common.AddTagsPatch(ctx, r.client, engagementID, payload, data.Tags, state.Tags)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Tags", err.Error())
		return
	}
	changed = changed || tagsChanged
	if changed {
		tflog.Debug(ctx, "Updating Kafka resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.Id.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, kafkaServiceType, "kafka", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating Kafka", err.Error())
			return
		}
	}
	data.Id = state.Id
	data.AuditId = state.AuditId
	if err := r.loadFromAPI(ctx, engagementID, &data, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "Kafka resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.Id.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete sends DELETE /services/IKSKafka with the Commvault cleanup fields of the live instance.
func (r *ResourceKafka) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceKafkaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting Kafka resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.Id.ValueString(),
	})
	entity, err := common.FindManagedService[ResourceKafkaAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Kafka") {
		return
	}
	body := common.CommvaultDeleteBody(ref, entity.InstanceNamespace, entity.EnableKafkaBackup, entity.ClusterID)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, kafkaServiceType, "kafka", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting Kafka", err.Error())
		return
	}
	tflog.Info(ctx, "Kafka resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.Id.ValueString(),
	})
}

func (r *ResourceKafka) ref(data *ResourceKafkaModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(kafkaServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

// applyFromAPI copies API entity fields into the Terraform model (password is write-only and never read back).
func applyFromAPI(data *ResourceKafkaModel, entity *ResourceKafkaAPIEntity, includeComputedNetworking bool) error {
	replicas, err := common.ParseAPIInt64("replicas", entity.Replica)
	if err != nil {
		return err
	}
	storage, err := common.ParseAPIInt64("volumeSize", entity.Storage)
	if err != nil {
		return err
	}
	data.Id = types.StringValue(entity.CiMasterID)
	data.EnableKafkaBackup = types.StringValue(entity.EnableKafkaBackup)
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.KafkaVersion = types.StringValue(entity.KafkaVersion)
	cfg := kafkaConfigurationBlock(data)
	password := cfg.Password
	if !common.InstanceFlavorFromAPI(cfg.KafkaFlavor, entity.KafkaFlavor).Equal(cfg.KafkaFlavor) {
		cfg.KafkaFlavor = types.StringValue(fmt.Sprintf("%s(%s-%s)", entity.KafkaFlavor, entity.CpuLimit, entity.MemoryLimit))
	}
	cfg.KafkaType = types.StringValue(entity.KafkaType)
	cfg.Replicas = types.Int64Value(replicas)
	cfg.StorageCapacity = types.Int64Value(storage)
	cfg.Password = password
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	if includeComputedNetworking {
		data.IngressURL = common.IngressURLFromAPI(entity.IngressURL)
		ports, err := common.PortsListFromAPI(entity.Ports)
		if err != nil {
			return err
		}
		data.Ports = ports
	}
	return nil
}

// kafkaReplicas validates replica count for the deployment mode and returns the value to send to the API.
func kafkaReplicas(cfg ResourceKafkaConfigurationAndStorageCapacityModel) (int64, error) {
	mode := cfg.KafkaType.ValueString()
	if mode == kafkaTypeStandalone {
		if cfg.Replicas.IsNull() || cfg.Replicas.IsUnknown() {
			return 1, nil
		}
		if cfg.Replicas.ValueInt64() != 1 {
			return 0, errors.New("replicas must be 1 for standalone mode")
		}
		return 1, nil
	}
	if cfg.Replicas.IsNull() || cfg.Replicas.IsUnknown() {
		return 1, nil
	}
	if mode != kafkaTypeHA {
		return 0, fmt.Errorf("unsupported kafka_type %q", mode)
	}
	if n := cfg.Replicas.ValueInt64(); n != 3 && n != 5 {
		return 0, errors.New("replicas must be 3 or 5 for HA mode")
	}
	return cfg.Replicas.ValueInt64(), nil
}

// buildCreateBody validates the engagement scope and assembles the POST /services/IKSKafka body.
// It also resolves computed defaults (backup, replicas, storage_capacity) on data so they are persisted to state.
func (r *ResourceKafka) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceKafkaModel) (map[string]any, error) {
	cfg := data.ConfigurationAndStorageCapacity
	if cfg == nil {
		return nil, fmt.Errorf("configuration_and_storage_capacity is required")
	}
	replicas, err := kafkaReplicas(*cfg)
	if err != nil {
		return nil, err
	}
	ref := r.ref(data, engagementID)
	payload := common.CreateBase(ref)
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}

	data.EnableKafkaBackup = common.BackupFlagOrDefault(data.EnableKafkaBackup)
	payload["backup"] = data.EnableKafkaBackup.ValueString()
	payload["selectFlavour"] = cfg.KafkaFlavor.ValueString()
	payload["Type"] = cfg.KafkaType.ValueString()
	payload["version"] = data.KafkaVersion.ValueString()
	payload["password"] = cfg.Password.ValueString()

	cfg.Replicas = types.Int64Value(replicas)
	payload["replicas"] = replicas

	if cfg.StorageCapacity.ValueInt64() == 0 {
		cfg.StorageCapacity = types.Int64Value(1)
	}
	payload["pvcSize"] = cfg.StorageCapacity.ValueInt64()
	return payload, nil
}

func kafkaConfigurationBlock(data *ResourceKafkaModel) *ResourceKafkaConfigurationAndStorageCapacityModel {
	if data.ConfigurationAndStorageCapacity == nil {
		data.ConfigurationAndStorageCapacity = &ResourceKafkaConfigurationAndStorageCapacityModel{}
	}
	return data.ConfigurationAndStorageCapacity
}

func kafkaConfigurationBlockOrEmpty(cfg *ResourceKafkaConfigurationAndStorageCapacityModel) *ResourceKafkaConfigurationAndStorageCapacityModel {
	if cfg != nil {
		return cfg
	}
	return &ResourceKafkaConfigurationAndStorageCapacityModel{}
}
