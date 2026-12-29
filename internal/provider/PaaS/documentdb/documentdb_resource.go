// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package documentdb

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
	_ resource.Resource                = &ResourceDocumentDB{}
	_ resource.ResourceWithConfigure   = &ResourceDocumentDB{}
	_ resource.ResourceWithImportState = &ResourceDocumentDB{}
)

const documentdbServiceType = "IKSDocumentDB"

// NewResourceDocumentDB constructs a Terraform plugin framework resource for managed DocumentDB.
func NewResourceDocumentDB() resource.Resource {
	return &ResourceDocumentDB{}
}

// ResourceDocumentDB implements vayucloud_documentdb (IKSDocumentDB).
type ResourceDocumentDB struct {
	client *client.Client
}

// ResourceDocumentDBEnableDocumentDBBackupModel holds external object-store backup settings.
type ResourceDocumentDBEnableDocumentDBBackupModel struct {
	BackupAccessId        types.String `tfsdk:"backup_access_id"`
	BackupAccessSecretKey types.String `tfsdk:"backup_access_secret_key"`
	BackupUrl             types.String `tfsdk:"backup_url"`
	BucketName            types.String `tfsdk:"bucket_name"`
	RetentionDays         types.String `tfsdk:"retention_days"`
}

// ResourceDocumentDBModel is Terraform state/plan for vayucloud_documentdb.
type ResourceDocumentDBModel struct {
	ID                     types.String                                   `tfsdk:"id"`
	AuditId                types.String                                   `tfsdk:"audit_id"`
	BusinessUnitID         types.Int64                                    `tfsdk:"business_unit_id"`
	EnvironmentID          types.Int64                                    `tfsdk:"environment_id"`
	EnableDocumentDBBackup *ResourceDocumentDBEnableDocumentDBBackupModel `tfsdk:"enable_documentdb_backup"`
	InstanceFlavor         types.String                                   `tfsdk:"instance_flavor"`
	InstanceName           types.String                                   `tfsdk:"instance_name"`
	Password               types.String                                   `tfsdk:"password"`
	DisableS3Backup        types.Bool                                     `tfsdk:"disable_s3_backup"`
	S3BackupStatus         types.String                                   `tfsdk:"s3_backup_status"`
	Replicas               types.String                                   `tfsdk:"replicas"`
	StorageCapacity        types.Int64                                    `tfsdk:"storage_capacity"`
	Username               types.String                                   `tfsdk:"username"`
	Version                types.String                                   `tfsdk:"version"`
	Tags                   []common.TagModel                              `tfsdk:"tags"`
}

// ResourceDocumentDBAPIEntity mirrors list / resource info API rows for IKSDocumentDB.
type ResourceDocumentDBAPIEntity struct {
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
	DocumentDBBackup      string                        `json:"documentdbBackup"`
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
	ReadPort              common.FlexibleAPIString      `json:"readPort"`
}

func (r *ResourceDocumentDB) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_documentdb"
}

func (r *ResourceDocumentDB) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed DocumentDB service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed DocumentDB service (`IKSDocumentDB`) within a PaaS engagement scope (`engagement_id`, `business_unit_id`, `environment_id`). Supports external object-store backup via `enable_documentdb_backup`, storage resize, flavor changes, and tag association on update. Create sends `backup: \"false\"` for platform Commvault backup.\n\nChanging `engagement_id`, `business_unit_id`, `environment_id`, or `instance_name` forces replacement. Changing `version` forces replacement.\n\n`password` is write-only; it is sent at create and must remain in configuration after import.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("DocumentDB instance")),
			"audit_id":         common.ResourceAuditID(),
			"s3_backup_status": common.ResourceS3BackupStatus(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_flavor":  common.ResourceInstanceFlavorRequired(),
			"instance_name":    common.ResourceInstanceName(),
			"password":         common.ResourcePassword(true),
			"replicas":         common.ResourceReplicasString(),
			"storage_capacity": common.ResourceStorageCapacityInt64Required(),
			"username":         common.ResourceUsername(),
			"enable_documentdb_backup": schema.SingleNestedAttribute{
				Description:         "External object-store backup configuration for DocumentDB.",
				MarkdownDescription: "External object-store backup configuration for DocumentDB. When set, enables backup to the specified bucket and credentials.",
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
						Description:         "Name of the bucket used for DocumentDB backups.",
						MarkdownDescription: "Name of the bucket used for DocumentDB backups.",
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

func (r *ResourceDocumentDB) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

func (r *ResourceDocumentDB) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

func (r *ResourceDocumentDB) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceDocumentDBModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating DocumentDB resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, documentdbServiceType, "documentdb", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating DocumentDB", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, documentdbServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating DocumentDB", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditId = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "DocumentDB resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceDocumentDB) loadFromAPI(ctx context.Context, engagementID int64, data *ResourceDocumentDBModel) error {
	priorAudit := data.AuditId
	entity, err := common.ReadManagedServiceEntity[ResourceDocumentDBAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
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
	data.AuditId = common.PreserveResourceAuditID(priorAudit)
	return nil
}

func (r *ResourceDocumentDB) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceDocumentDBModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading DocumentDB")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceDocumentDB) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourceDocumentDBModel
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
		enableDocumentDBBackupChanged(data.EnableDocumentDBBackup, state.EnableDocumentDBBackup),
		enableDocumentDBBackupConfigured(data.EnableDocumentDBBackup),
		func() map[string]any { return resizeBackupPayload(data.EnableDocumentDBBackup) },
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
		tflog.Debug(ctx, "Updating DocumentDB resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, documentdbServiceType, "documentdb", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating DocumentDB", err.Error())
			return
		}
	}
	data.ID = state.ID
	data.AuditId = state.AuditId
	if err := r.loadFromAPI(ctx, engagementID, &data); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "DocumentDB resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceDocumentDB) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceDocumentDBModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting DocumentDB resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	_, err := common.FindManagedService[ResourceDocumentDBAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading DocumentDB") {
		return
	}
	body := common.ManagedServiceMinimalDeleteBody(ref)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, documentdbServiceType, "documentdb", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting DocumentDB", err.Error())
		return
	}
	tflog.Info(ctx, "DocumentDB resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourceDocumentDB) ref(data *ResourceDocumentDBModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(documentdbServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

func (r *ResourceDocumentDB) buildCreateBody(ctx context.Context, engagementID int64, data *ResourceDocumentDBModel) (map[string]any, error) {
	ref := r.ref(data, engagementID)
	payload := common.CreateBase(ref)
	if err := common.AppendTagsToMap(ctx, r.client, ref.EngagementID, payload, data.Tags); err != nil {
		return nil, err
	}

	payload["backup"] = "false"
	payload["replicas"] = data.Replicas.ValueString()
	payload["version"] = data.Version.ValueString()
	payload["selectFlavour"] = data.InstanceFlavor.ValueString()
	payload["pvcSize"] = data.StorageCapacity.ValueInt64()
	payload["serviceType"] = documentdbServiceType
	payload["username"] = data.Username.ValueString()
	payload["password"] = data.Password.ValueString()
	appendEnableDocumentDBBackupCreatePayload(payload, data.EnableDocumentDBBackup)
	return payload, nil
}

func enableDocumentDBBackupConfigured(backup *ResourceDocumentDBEnableDocumentDBBackupModel) bool {
	return backup != nil && !backup.BucketName.IsNull() && backup.BucketName.ValueString() != ""
}

func enableDocumentDBBackupChanged(plan, state *ResourceDocumentDBEnableDocumentDBBackupModel) bool {
	if plan == nil || state == nil {
		return plan != state
	}
	return !plan.BackupAccessId.Equal(state.BackupAccessId) ||
		!plan.BackupAccessSecretKey.Equal(state.BackupAccessSecretKey) ||
		!plan.BackupUrl.Equal(state.BackupUrl) ||
		!plan.BucketName.Equal(state.BucketName) ||
		!plan.RetentionDays.Equal(state.RetentionDays)
}

func resizeBackupPayload(backup *ResourceDocumentDBEnableDocumentDBBackupModel) map[string]any {
	if !enableDocumentDBBackupConfigured(backup) {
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

func appendEnableDocumentDBBackupCreatePayload(payload map[string]any, backup *ResourceDocumentDBEnableDocumentDBBackupModel) {
	if !enableDocumentDBBackupConfigured(backup) {
		return
	}
	payload["documentdbBackup"] = "true"
	payload["bucketName"] = backup.BucketName.ValueString()
	payload["backupAccessKeyId"] = backup.BackupAccessId.ValueString()
	payload["backupUrl"] = backup.BackupUrl.ValueString()
	payload["retentionDays"] = backup.RetentionDays.ValueString()
	payload["backupAccessSecretKey"] = backup.BackupAccessSecretKey.ValueString()
}

func enableDocumentDBBackupFromAPI(prior *ResourceDocumentDBEnableDocumentDBBackupModel, entity *ResourceDocumentDBAPIEntity) *ResourceDocumentDBEnableDocumentDBBackupModel {
	if entity.BucketName == "" {
		return nil
	}
	secret := types.StringValue(entity.BackupAccessSecretKey)
	if entity.BackupAccessSecretKey == "" && prior != nil {
		secret = prior.BackupAccessSecretKey
	}
	return &ResourceDocumentDBEnableDocumentDBBackupModel{
		BackupAccessId:        types.StringValue(entity.BackupAccessId),
		BackupAccessSecretKey: secret,
		BackupUrl:             types.StringValue(entity.BackupUrl),
		BucketName:            types.StringValue(entity.BucketName),
		RetentionDays:         types.StringValue(entity.RetentionDays),
	}
}

func applyFromAPI(data *ResourceDocumentDBModel, entity *ResourceDocumentDBAPIEntity) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	data.ID = types.StringValue(entity.CiMasterID)
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.DisableS3Backup = common.DisableS3BackupFromAPI(entity.DocumentDBBackup)
	data.S3BackupStatus = common.S3BackupStatusFromAPI(entity.DocumentDBBackup)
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
	data.EnableDocumentDBBackup = enableDocumentDBBackupFromAPI(data.EnableDocumentDBBackup, entity)
	return nil
}
