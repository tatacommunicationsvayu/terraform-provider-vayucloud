// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package redis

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
	_ resource.Resource                = &ResourceRedis{}
	_ resource.ResourceWithConfigure   = &ResourceRedis{}
	_ resource.ResourceWithImportState = &ResourceRedis{}
)

// redisServiceType is the PaaS managed-service type identifier for Redis.
const redisServiceType = "IKSRedis"

// NewResourceRedis constructs a Terraform plugin framework resource for managed Redis.
//
// Purpose: Factory function registered with the provider to expose the redis resource.
// Description: Returns a new ResourceRedis instance with no configured API client.
// Parameters: None.
// Returns: resource.Resource implementation for Redis managed services.
func NewResourceRedis() resource.Resource {
	return &ResourceRedis{}
}

// ResourceRedis implements the Terraform resource for VayuCloud managed Redis (IKSRedis).
//
// Purpose: CRUD lifecycle and schema for Redis PaaS instances.
// Description: Holds the configured API client and implements resource.Resource.
type ResourceRedis struct {
	client *client.Client
}

// ResourceRedisConfigurationAndStorageCapacityModel holds sizing and credential settings in Terraform state.
//
// Purpose: Maps the configuration_and_storage_capacity nested block in the resource schema.
// Description: Stores storage capacity, flavor, replica count, and administrator password.
type ResourceRedisConfigurationAndStorageCapacityModel struct {
	StorageCapacity types.Int64  `tfsdk:"storage_capacity"`
	RedisFlavor     types.String `tfsdk:"redis_flavor"`
	RedisReplica    types.Int64  `tfsdk:"redis_replica"`
	Password        types.String `tfsdk:"password"`
}

// ResourceRedisModel is the Terraform state/plan model for vayucloud_redis.
//
// Purpose: Binds Terraform attribute names (tfsdk tags) to framework types for CRUD operations.
// Description: Represents user-configurable and computed fields for a Redis instance.
type ResourceRedisModel struct {
	ID                              types.String                                       `tfsdk:"id"`
	AuditId                         types.String                                       `tfsdk:"audit_id"`
	ConfigurationAndStorageCapacity *ResourceRedisConfigurationAndStorageCapacityModel `tfsdk:"configuration_and_storage_capacity"`
	BusinessUnitID                  types.Int64                                        `tfsdk:"business_unit_id"`
	EnvironmentID                   types.Int64                                        `tfsdk:"environment_id"`
	InstanceName                    types.String                                       `tfsdk:"instance_name"`
	RedisBackup                     types.String                                       `tfsdk:"redis_backup"`
	RedisType                       types.String                                       `tfsdk:"redis_type"`
	RedisVersion                    types.String                                       `tfsdk:"redis_version"`
	AccessUrl                       types.String                                       `tfsdk:"access_url"`
	Ports                           types.List                                         `tfsdk:"ports"`
	Tags                            []common.TagModel                                  `tfsdk:"tags"`
}

// ResourceRedisAPIEntity mirrors a Redis instance returned by the PaaS listManagedServices API.
//
// Purpose: JSON deserialization and state mapping from API responses.
// Description: Includes both user-facing fields and internal identifiers used for lookups.
type ResourceRedisAPIEntity struct {
	AuditId           string                        `json:"instanceAuditId"`
	BusinessUnit      string                        `json:"departmentName"`
	DataCenter        string                        `json:"dataCenter"`
	Environment       string                        `json:"environmentName"`
	InstanceName      string                        `json:"name"`
	Cluster           string                        `json:"clusterName"`
	RedisBackup       string                        `json:"backup"`
	RedisFlavor       string                        `json:"skuCode"`
	RedisReplica      string                        `json:"replicas"`
	RedisType         string                        `json:"mode"`
	RedisVersion      string                        `json:"version"`
	StorageCapacity   string                        `json:"volumeSize"`
	ClusterID         int64                         `json:"clusterId"`
	InstanceNamespace string                        `json:"instanceNamespace"`
	EndpointID        int64                         `json:"endpointId"`
	CiMasterID        string                        `json:"ciMasterId"`
	Namespace         string                        `json:"namespace"`
	AccessUrl         string                        `json:"ingressUrl"`
	Ports             common.FlexibleAPIStringSlice `json:"ports"`
}

// Metadata sets the Terraform resource type name for this resource.
//
// Purpose: Satisfy resource.Resource.Metadata.
// Description: Sets TypeName to "<provider>_redis".
// Parameters: ctx — request context; req — metadata request with ProviderTypeName; resp — response to populate.
// Returns: None; TypeName is written to resp.
func (r *ResourceRedis) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_redis"
}

// Schema defines the Terraform schema for vayucloud_redis.
//
// Purpose: Satisfy resource.Resource.Schema.
// Description: Declares engagement scope, Redis type/version, sizing block, backup, and tags.
// Parameters: ctx — request context; req — schema request; resp — response to populate with schema.
// Returns: None; schema is written to resp.Schema.
func (r *ResourceRedis) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed Redis service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed Redis service (`IKSRedis`) within a PaaS engagement scope. Supports flavor, replica count, storage resize, platform backup toggles, and tag association on update.\n\nChanging `engagement_id`, `business_unit_id`, `environment_id`, `instance_name`, `redis_type`, or `redis_version` forces replacement.\n\n`password` inside `configuration_and_storage_capacity` is write-only and must remain in configuration after import. When `redis_replica` or `storage_capacity` are omitted at create, the provider defaults replicas to `1` and storage to `1` GB in the API request.",
		Attributes: map[string]schema.Attribute{
			"id":         common.ResourceComputedID(common.AttrResourceIDDesc("Redis instance")),
			"audit_id":   common.ResourceAuditID(),
			"access_url": common.ResourceRedisAccessURL(),
			"ports":      common.ResourceServicePorts(),
			"configuration_and_storage_capacity": schema.SingleNestedAttribute{
				Description:         "Redis sizing, flavor, replica count, and administrator password.",
				MarkdownDescription: "Redis sizing, flavor, replica count, and administrator password. When set, nested attributes apply as documented: `redis_flavor` and `password` are required; `redis_replica` and `storage_capacity` are optional and computed (default `1` at create when unset or zero).",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"storage_capacity": common.ResourceStorageCapacityInt64(),
					"redis_flavor": schema.StringAttribute{
						Description:         common.AttrInstanceFlavorDesc,
						MarkdownDescription: common.AttrInstanceFlavorMD,
						Required:            true,
					},
					"redis_replica": common.ResourceReplicasInt64(),
					"password":      common.ResourcePassword(true),
				},
			},
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_name":    common.ResourceInstanceName(),
			"redis_backup":     common.ResourcePlatformBackup(),
			"redis_type": schema.StringAttribute{
				Description:         "Redis deployment type (for example, standalone or cluster mode).",
				MarkdownDescription: "Redis deployment type (for example, standalone or cluster mode). Changing forces replacement.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"redis_version": schema.StringAttribute{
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
func (r *ResourceRedis) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

// ImportState accepts common.CIMasterImportIDFormat only. Read uses POST /resources/info with `id`.
// Scope and instance_name must be in config; password is write-only and must be set in config.
func (r *ResourceRedis) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

// Create submits POST /services/IKSRedis and waits for the audit workflow to complete.
func (r *ResourceRedis) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceRedisModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating Redis resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, redisServiceType, "redis", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Redis", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, redisServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Redis", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditId = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "Redis resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceRedis) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceRedisModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditId
	entity, err := common.ReadManagedServiceEntity[ResourceRedisAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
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
func (r *ResourceRedis) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceRedisModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Redis")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update sends a single PATCH /services/IKSRedis with every changed flavor, replica, storage, backup, and tag field.
// Engagement scope, type, and version force replacement and never reach Update.
func (r *ResourceRedis) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourceRedisModel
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
	entity, err := common.FindManagedService[ResourceRedisAPIEntity](ctx, r.client, ref)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Redis", err.Error())
		return
	}

	planCfg := redisConfigurationBlock(&data)
	stateCfg := redisConfigurationBlockOrEmpty(state.ConfigurationAndStorageCapacity)
	payload := common.PatchBase(ref.DeploymentName, ref.Namespace(), ref.BusinessUnitID)
	changed := false
	if common.ManagedServiceFlavorChanged(planCfg.RedisFlavor, stateCfg.RedisFlavor) {
		payload["resizeFlavor"] = planCfg.RedisFlavor.ValueString()
		changed = true
	}
	if common.ChangedToKnown(planCfg.RedisReplica, stateCfg.RedisReplica) {
		payload["replicaCount"] = planCfg.RedisReplica.ValueInt64()
		changed = true
	} else {
		replicas, err := common.ParseAPIInt64("replicas", entity.RedisReplica)
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Redis", err.Error())
			return
		}
		planCfg.RedisReplica = types.Int64Value(replicas)
	}
	if common.ChangedToKnown(planCfg.StorageCapacity, stateCfg.StorageCapacity) {
		payload["resizeDisk"] = planCfg.StorageCapacity.ValueInt64()
		changed = true
	} else {
		storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Redis", err.Error())
			return
		}
		planCfg.StorageCapacity = types.Int64Value(storage)
	}
	if common.ChangedToKnown(data.RedisBackup, state.RedisBackup) {
		payload["backupAction"] = common.CommvaultBackupAction(data.RedisBackup.ValueString(), entity.InstanceNamespace, entity.ClusterID)
		changed = true
	} else {
		data.RedisBackup = types.StringValue(entity.RedisBackup)
	}
	tagsChanged, err := common.AddTagsPatch(ctx, r.client, engagementID, payload, data.Tags, state.Tags)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Tags", err.Error())
		return
	}
	changed = changed || tagsChanged
	if changed {
		tflog.Debug(ctx, "Updating Redis resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, redisServiceType, "redis", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating Redis", err.Error())
			return
		}
	}
	data.ID = state.ID
	data.AuditId = state.AuditId
	if err := r.loadFromAPI(ctx, engagementID, &data, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "Redis resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete sends DELETE /services/IKSRedis with the Commvault cleanup fields of the live instance.
func (r *ResourceRedis) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceRedisModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting Redis resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	entity, err := common.FindManagedService[ResourceRedisAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Redis") {
		return
	}
	body := common.CommvaultDeleteBody(ref, entity.InstanceNamespace, entity.RedisBackup, entity.ClusterID)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, redisServiceType, "redis", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting Redis", err.Error())
		return
	}
	tflog.Info(ctx, "Redis resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceRedis) ref(data *ResourceRedisModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(redisServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

// applyFromAPI copies API entity fields into the Terraform model. The write-only password is preserved from prior state.
func applyFromAPI(data *ResourceRedisModel, entity *ResourceRedisAPIEntity, includeComputedNetworking bool) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	replicas, err := common.ParseAPIInt64("replicas", entity.RedisReplica)
	if err != nil {
		return err
	}
	data.ID = types.StringValue(entity.CiMasterID)
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.RedisBackup = types.StringValue(entity.RedisBackup)
	data.RedisType = types.StringValue(entity.RedisType)
	data.RedisVersion = types.StringValue(entity.RedisVersion)
	cfg := redisConfigurationBlock(data)
	password := cfg.Password
	cfg.StorageCapacity = types.Int64Value(storage)
	cfg.RedisFlavor = common.InstanceFlavorFromAPI(cfg.RedisFlavor, entity.RedisFlavor)
	cfg.RedisReplica = types.Int64Value(replicas)
	cfg.Password = password
	if includeComputedNetworking {
		data.AccessUrl = common.IngressURLFromAPI(entity.AccessUrl)
		ports, err := common.PortsListFromAPI(entity.Ports)
		if err != nil {
			return err
		}
		data.Ports = ports
	}
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	return nil
}

// buildCreateBody validates the engagement scope and assembles the POST /services/IKSRedis body.
// It also resolves computed defaults (backup, replicas, storage_capacity) on data so they are persisted to state.
func (r *ResourceRedis) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceRedisModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	payload := common.CreateBase(ref)
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}

	cfg := data.ConfigurationAndStorageCapacity
	if cfg == nil {
		return nil, fmt.Errorf("configuration_and_storage_capacity is required")
	}
	if cfg.RedisReplica.ValueInt64() <= 0 {
		cfg.RedisReplica = types.Int64Value(1)
	}
	if cfg.StorageCapacity.ValueInt64() <= 0 {
		cfg.StorageCapacity = types.Int64Value(1)
	}
	data.RedisBackup = common.BackupFlagOrDefault(data.RedisBackup)

	payload["Type"] = data.RedisType.ValueString()
	payload["replicas"] = cfg.RedisReplica.ValueInt64()
	payload["version"] = data.RedisVersion.ValueString()
	payload["selectFlavour"] = cfg.RedisFlavor.ValueString()
	payload["pvcSize"] = cfg.StorageCapacity.ValueInt64()
	payload["serviceType"] = redisServiceType
	payload["password"] = cfg.Password.ValueString()
	payload["backup"] = data.RedisBackup.ValueString()
	return payload, nil
}

func redisConfigurationBlock(data *ResourceRedisModel) *ResourceRedisConfigurationAndStorageCapacityModel {
	if data.ConfigurationAndStorageCapacity == nil {
		data.ConfigurationAndStorageCapacity = &ResourceRedisConfigurationAndStorageCapacityModel{}
	}
	return data.ConfigurationAndStorageCapacity
}

func redisConfigurationBlockOrEmpty(cfg *ResourceRedisConfigurationAndStorageCapacityModel) *ResourceRedisConfigurationAndStorageCapacityModel {
	if cfg != nil {
		return cfg
	}
	return &ResourceRedisConfigurationAndStorageCapacityModel{}
}
