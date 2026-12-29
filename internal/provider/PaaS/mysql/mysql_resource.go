// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package mysql

import (
	"context"
	"strconv"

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
	_ resource.Resource                = &ResourceMySQL{}
	_ resource.ResourceWithConfigure   = &ResourceMySQL{}
	_ resource.ResourceWithImportState = &ResourceMySQL{}
)

const mysqlServiceType = "IKSMySql"

// NewResourceMySQL constructs a Terraform plugin framework resource for managed MySQL.
func NewResourceMySQL() resource.Resource {
	return &ResourceMySQL{}
}

// ResourceMySQL implements vayucloud_mysql (IKSMySql).
type ResourceMySQL struct {
	client *client.Client
}

// ResourceMySQLEnableMySQLBackupModel holds external object-store backup settings.
type ResourceMySQLEnableMySQLBackupModel struct {
	BackupAccessId        types.String `tfsdk:"backup_access_id"`
	BackupAccessSecretKey types.String `tfsdk:"backup_access_secret_key"`
	BackupUrl             types.String `tfsdk:"backup_url"`
	BucketName            types.String `tfsdk:"bucket_name"`
	RetentionDays         types.String `tfsdk:"retention_days"`
}

// ResourceMySQLModel is Terraform state/plan for vayucloud_mysql.
type ResourceMySQLModel struct {
	ID                types.String                         `tfsdk:"id"`
	AuditId           types.String                         `tfsdk:"audit_id"`
	BusinessUnitID    types.Int64                          `tfsdk:"business_unit_id"`
	EnvironmentID     types.Int64                          `tfsdk:"environment_id"`
	EnableMySQLBackup *ResourceMySQLEnableMySQLBackupModel `tfsdk:"enable_mysql_backup"`
	InstanceFlavor    types.String                         `tfsdk:"instance_flavor"`
	InstanceName      types.String                         `tfsdk:"instance_name"`
	Password          types.String                         `tfsdk:"password"`
	DisableS3Backup   types.Bool                           `tfsdk:"disable_s3_backup"`
	S3BackupStatus    types.String                         `tfsdk:"s3_backup_status"`
	Replicas          types.String                         `tfsdk:"replicas"`
	StorageCapacity   types.Int64                          `tfsdk:"storage_capacity"`
	Username          types.String                         `tfsdk:"username"`
	Version           types.String                         `tfsdk:"version"`
	IngressURL        types.String                         `tfsdk:"ingress_url"`
	ReadWritePort     types.String                         `tfsdk:"read_write_port"`
	Tags              []common.TagModel                    `tfsdk:"tags"`
}

// ResourceMySQLAPIEntity mirrors list / resource info API rows for IKSMySql.
type ResourceMySQLAPIEntity struct {
	AuditId               string                        `json:"instanceAuditId"`
	BackupAccessId        string                        `json:"backupAccessKeyId"`
	BackupAccessSecretKey string                        `json:"backupAccessSecretKey"`
	BackupUrl             string                        `json:"backupUrl"`
	BucketName            string                        `json:"bucketName"`
	RetentionDays         string                        `json:"retentionDays"`
	Environment           string                        `json:"environmentName"`
	InstanceName          string                        `json:"name"`
	Replicas              string                        `json:"replicas"`
	StorageCapacity       string                        `json:"volumeSize"`
	Username              string                        `json:"username"`
	UserName              string                        `json:"userName"`
	Version               string                        `json:"version"`
	Namespace             string                        `json:"namespace"`
	MySQLBackup           string                        `json:"mysqlBackup"`
	Cluster               string                        `json:"clusterName"`
	DepartmentName        string                        `json:"departmentName"`
	ClusterID             int64                         `json:"clusterId"`
	InstanceNamespace     string                        `json:"instanceNamespace"`
	Backup                string                        `json:"backup"`
	Flavor                string                        `json:"skuCode"`
	CpuLimit              string                        `json:"maxCpuLimit"`
	MemoryLimit           string                        `json:"maxMemLimit"`
	CiMasterID            string                        `json:"ciMasterId"`
	IngressURL            string                        `json:"ingressUrl"`
	Ports                 common.FlexibleAPIStringSlice `json:"ports"`
	ReadWritePort         common.FlexibleAPIString      `json:"readWritePort"`
}

func (r *ResourceMySQL) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mysql"
}

func (r *ResourceMySQL) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed MySQL service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed MySQL service (`IKSMySql`) within a PaaS engagement scope (`engagement_id`, `business_unit_id`, `environment_id`). Supports external object-store backup via `enable_mysql_backup`, storage resize, flavor changes, and tag association on update. Create sends `backup: \"false\"` for platform Commvault backup.\n\nChanging `engagement_id`, `business_unit_id`, `environment_id`, or `instance_name` forces replacement. Changing `version` forces replacement.\n\n`password` is write-only; it is sent at create and must remain in configuration after import.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("MySQL instance")),
			"audit_id":         common.ResourceAuditID(),
			"s3_backup_status": common.ResourceS3BackupStatus(),
			"ingress_url":      common.ResourceIngressURL(),
			"read_write_port":  common.ResourcePostgresReadWritePort(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_flavor":  common.ResourceInstanceFlavorRequired(),
			"instance_name":    common.ResourceInstanceName(),
			"password":         common.ResourcePassword(true),
			"replicas":         common.ResourceReplicasString(),
			"storage_capacity": common.ResourceStorageCapacityInt64Required(),
			"username":         common.ResourceUsername(),
			"enable_mysql_backup": schema.SingleNestedAttribute{
				Description:         "External object-store backup configuration for MySQL.",
				MarkdownDescription: "External object-store backup configuration for MySQL.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"backup_access_id": schema.StringAttribute{
						Description:         "Access key ID for the backup object store.",
						MarkdownDescription: "Access key ID for the backup object store.",
						Required:            true,
					},
					"backup_access_secret_key": schema.StringAttribute{
						Description:         "Secret access key for the backup object store.",
						MarkdownDescription: "Secret access key for the backup object store.",
						Required:            true,
						Sensitive:           true,
					},
					"backup_url": schema.StringAttribute{
						Description:         "Base URL of the backup object store (for example, an S3-compatible endpoint).",
						MarkdownDescription: "Base URL of the backup object store (for example, an S3-compatible endpoint).",
						Required:            true,
					},
					"bucket_name": schema.StringAttribute{
						Description:         "Name of the bucket used for MySQL backups.",
						MarkdownDescription: "Name of the bucket used for MySQL backups.",
						Required:            true,
					},
					"retention_days": schema.StringAttribute{
						Description:         "Number of days to retain backup objects.",
						MarkdownDescription: "Number of days to retain backup objects.",
						Required:            true,
					},
				},
			},
			"disable_s3_backup": common.ResourceDisableS3Backup(),
			"version": schema.StringAttribute{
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

func (r *ResourceMySQL) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

func (r *ResourceMySQL) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

func (r *ResourceMySQL) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceMySQLModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating MySQL resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, mysqlServiceType, "mysql", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating MySQL", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, mysqlServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating MySQL", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditId = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "MySQL resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceMySQL) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceMySQLModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditId
	entity, err := common.ReadManagedServiceEntity[ResourceMySQLAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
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

func (r *ResourceMySQL) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceMySQLModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading MySQL")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceMySQL) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourceMySQLModel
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
	payload := common.PatchBase(ref.DeploymentName, ref.Namespace(), ref.BusinessUnitID)
	changed := false
	if common.ApplyS3BackupResizePatch(
		payload,
		data.DisableS3Backup,
		state.DisableS3Backup,
		enableMySQLBackupChanged(data.EnableMySQLBackup, state.EnableMySQLBackup),
		enableMySQLBackupConfigured(data.EnableMySQLBackup),
		func() map[string]any { return resizeBackupPayload(data.EnableMySQLBackup) },
	) {
		changed = true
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
	if changed {
		tflog.Debug(ctx, "Updating MySQL resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, mysqlServiceType, "mysql", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating MySQL", err.Error())
			return
		}
	}
	data.ID = state.ID
	data.AuditId = state.AuditId
	if err := r.loadFromAPI(ctx, engagementID, &data, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "MySQL resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceMySQL) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceMySQLModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting MySQL resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	_, err := common.FindManagedService[ResourceMySQLAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading MySQL") {
		return
	}
	body := common.ManagedServiceMinimalDeleteBody(ref)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, mysqlServiceType, "mysql", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting MySQL", err.Error())
		return
	}
	tflog.Info(ctx, "MySQL resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceMySQL) ref(data *ResourceMySQLModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(mysqlServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

func (r *ResourceMySQL) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceMySQLModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	payload := common.CreateBase(ref)
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}

	payload["backup"] = "false"
	replicas, err := strconv.ParseInt(data.Replicas.ValueString(), 10, 64)
	if err != nil {
		return nil, err
	}
	payload["replicas"] = replicas
	payload["version"] = data.Version.ValueString()
	payload["selectFlavour"] = data.InstanceFlavor.ValueString()
	payload["pvcSize"] = data.StorageCapacity.ValueInt64()
	payload["serviceType"] = mysqlServiceType
	payload["username"] = data.Username.ValueString()
	payload["password"] = data.Password.ValueString()
	appendEnableMySQLBackupCreatePayload(payload, data.EnableMySQLBackup)
	return payload, nil
}

func enableMySQLBackupConfigured(backup *ResourceMySQLEnableMySQLBackupModel) bool {
	return backup != nil && !backup.BucketName.IsNull() && backup.BucketName.ValueString() != ""
}

func enableMySQLBackupChanged(plan, state *ResourceMySQLEnableMySQLBackupModel) bool {
	if plan == nil || state == nil {
		return plan != state
	}
	return !plan.BackupAccessId.Equal(state.BackupAccessId) ||
		!plan.BackupAccessSecretKey.Equal(state.BackupAccessSecretKey) ||
		!plan.BackupUrl.Equal(state.BackupUrl) ||
		!plan.BucketName.Equal(state.BucketName) ||
		!plan.RetentionDays.Equal(state.RetentionDays)
}

func resizeBackupPayload(backup *ResourceMySQLEnableMySQLBackupModel) map[string]any {
	if !enableMySQLBackupConfigured(backup) {
		return common.S3ResizeBackup("false", "", "", "", "", "")
	}
	return common.S3ResizeBackup(
		"true",
		backup.BucketName.ValueString(),
		backup.BackupAccessId.ValueString(),
		backup.BackupAccessSecretKey.ValueString(),
		backup.BackupUrl.ValueString(),
		backup.RetentionDays.ValueString(),
	)
}

func appendEnableMySQLBackupCreatePayload(payload map[string]any, backup *ResourceMySQLEnableMySQLBackupModel) {
	if !enableMySQLBackupConfigured(backup) {
		return
	}
	payload["mysqlBackup"] = "true"
	payload["bucketName"] = backup.BucketName.ValueString()
	payload["backupAccessKeyId"] = backup.BackupAccessId.ValueString()
	payload["backupUrl"] = backup.BackupUrl.ValueString()
	payload["retentionDays"] = backup.RetentionDays.ValueString()
	payload["backupAccessSecretKey"] = backup.BackupAccessSecretKey.ValueString()
}

func enableMySQLBackupFromAPI(prior *ResourceMySQLEnableMySQLBackupModel, entity *ResourceMySQLAPIEntity) *ResourceMySQLEnableMySQLBackupModel {
	if entity.BucketName == "" {
		return nil
	}
	secret := types.StringValue(entity.BackupAccessSecretKey)
	if entity.BackupAccessSecretKey == "" && prior != nil {
		secret = prior.BackupAccessSecretKey
	}
	return &ResourceMySQLEnableMySQLBackupModel{
		BackupAccessId:        types.StringValue(entity.BackupAccessId),
		BackupAccessSecretKey: secret,
		BackupUrl:             types.StringValue(entity.BackupUrl),
		BucketName:            types.StringValue(entity.BucketName),
		RetentionDays:         types.StringValue(entity.RetentionDays),
	}
}

func applyFromAPI(data *ResourceMySQLModel, entity *ResourceMySQLAPIEntity, includeComputedNetworking bool) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	data.ID = types.StringValue(entity.CiMasterID)
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.DisableS3Backup = common.DisableS3BackupFromAPI(entity.MySQLBackup)
	data.S3BackupStatus = common.S3BackupStatusFromAPI(entity.MySQLBackup)
	data.Replicas = types.StringValue(entity.Replicas)
	data.StorageCapacity = types.Int64Value(storage)
	username := entity.Username
	if username == "" {
		username = entity.UserName
	}
	data.Username = types.StringValue(username)
	common.ApplyBusinessUnitEnvironmentFromNamespace(entity.Namespace, &data.BusinessUnitID, &data.EnvironmentID)
	data.Version = types.StringValue(entity.Version)
	data.InstanceFlavor = common.InstanceFlavorFromAPI(data.InstanceFlavor, entity.Flavor)
	data.EnableMySQLBackup = enableMySQLBackupFromAPI(data.EnableMySQLBackup, entity)
	if includeComputedNetworking {
		applyMySQLNetworkingFromAPI(data, entity)
	}
	return nil
}

func applyMySQLNetworkingFromAPI(data *ResourceMySQLModel, entity *ResourceMySQLAPIEntity) {
	data.IngressURL = common.IngressURLFromAPI(entity.IngressURL)
	rw := entity.ReadWritePort.TerraformString()
	if rw.IsNull() && len(entity.Ports) > 0 {
		rw = types.StringValue(entity.Ports[0])
	}
	data.ReadWritePort = rw
}
