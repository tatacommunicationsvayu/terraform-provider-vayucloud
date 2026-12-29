// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package postgres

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
	_ resource.Resource                = &ResourcePostgres{}
	_ resource.ResourceWithConfigure   = &ResourcePostgres{}
	_ resource.ResourceWithImportState = &ResourcePostgres{}
)

const postgresServiceType = "IKSPostgres"

// NewResourcePostgres constructs a Terraform plugin framework resource for managed PostgreSQL.
//
// Purpose: Factory function registered with the provider to expose the postgres resource.
// Description: Returns a new ResourcePostgres instance with no configured API client.
// Parameters: None.
// Returns: resource.Resource implementation for PostgreSQL managed services.
func NewResourcePostgres() resource.Resource {
	return &ResourcePostgres{}
}

// ResourcePostgres implements the Terraform resource for VayuCloud managed PostgreSQL (IKSPostgres).
//
// Purpose: CRUD lifecycle and schema for PostgreSQL PaaS instances.
// Description: Holds the configured API client and implements resource.Resource and ResourceWithConfigure.
type ResourcePostgres struct {
	client *client.Client
}

// ResourcePostgresEnablePostgresBackupModel holds external object-store backup settings in Terraform state.
//
// Purpose: Maps the enable_postgres_backup nested block in the resource schema.
// Description: Stores S3-compatible backup credentials, bucket, URL, and retention for PostgreSQL.
type ResourcePostgresEnablePostgresBackupModel struct {
	BackupAccessId        types.String `tfsdk:"backup_access_id"`
	BackupAccessSecretKey types.String `tfsdk:"backup_access_secret_key"`
	BackupUrl             types.String `tfsdk:"backup_url"`
	BucketName            types.String `tfsdk:"bucket_name"`
	RetentionDays         types.String `tfsdk:"retention_days"`
}

// ResourcePostgresModel is the Terraform state/plan model for vayucloud_postgres.
//
// Purpose: Binds Terraform attribute names (tfsdk tags) to framework types for CRUD operations.
// Description: Represents user-configurable and computed fields for a PostgreSQL instance.
type ResourcePostgresModel struct {
	ID                   types.String                               `tfsdk:"id"`
	AuditId              types.String                               `tfsdk:"audit_id"`
	BusinessUnitID       types.Int64                                `tfsdk:"business_unit_id"`
	EnvironmentID        types.Int64                                `tfsdk:"environment_id"`
	EnablePostgresBackup *ResourcePostgresEnablePostgresBackupModel `tfsdk:"enable_postgres_backup"`
	InstanceFlavor       types.String                               `tfsdk:"instance_flavor"`
	InstanceName         types.String                               `tfsdk:"instance_name"`
	Password             types.String                               `tfsdk:"password"`
	DisableS3Backup      types.Bool                                 `tfsdk:"disable_s3_backup"`
	S3BackupStatus       types.String                               `tfsdk:"s3_backup_status"`
	Replicas             types.String                               `tfsdk:"replicas"`
	StorageCapacity      types.Int64                                `tfsdk:"storage_capacity"`
	Username             types.String                               `tfsdk:"username"`
	Version              types.String                               `tfsdk:"version"`
	IngressURL           types.String                               `tfsdk:"ingress_url"`
	ReadWritePort        types.String                               `tfsdk:"read_write_port"`
	ReadPort             types.String                               `tfsdk:"read_port"`
	Tags                 []common.TagModel                          `tfsdk:"tags"`
}

// ResourcePostgresAPIEntity mirrors a PostgreSQL instance returned by the PaaS listManagedServices API.
//
// Purpose: JSON deserialization and state mapping from API responses.
// Description: Includes both user-facing fields and internal identifiers used for updates and deletes.
type ResourcePostgresAPIEntity struct {
	AuditId               string `json:"instanceAuditId"`
	BackupAccessId        string `json:"backupAccessKeyId"`
	BackupAccessSecretKey string `json:"backupAccessSecretKey"`
	BackupUrl             string `json:"backupUrl"`
	BucketName            string `json:"bucketName"`
	RetentionDays         string `json:"retentionDays"`
	Environment           string `json:"environmentName"`
	InstanceName          string `json:"name"`
	Replicas              string `json:"replicas"`
	StorageCapacity       string `json:"volumeSize"`
	Username              string `json:"username"`
	UserName              string `json:"userName"`
	Version               string `json:"version"`
	Namespace             string `json:"namespace"`
	PostgresBackup        string `json:"postgresBackup"`
	//internal purpose
	Cluster           string                   `json:"clusterName"`
	DepartmentName    string                   `json:"departmentName"`
	DataCenter        string                   `json:"dataCenter"`
	ClusterID         int64                    `json:"clusterId"`
	InstanceNamespace string                   `json:"instanceNamespace"`
	Backup            string                   `json:"backup"`
	EndpointID        int64                    `json:"endpointId"`
	Flavor            string                   `json:"skuCode"`
	CpuLimit          string                   `json:"maxCpuLimit"`
	MemoryLimit       string                   `json:"maxMemLimit"`
	CiMasterID        string                   `json:"ciMasterId"`
	IngressURL        string                   `json:"ingressUrl"`
	ReadWritePort     common.FlexibleAPIString `json:"readWritePort"`
	ReadPort          common.FlexibleAPIString `json:"readPort"`
}

// Metadata sets the Terraform resource type name for this resource.
//
// Purpose: Satisfy resource.Resource.Metadata.
// Description: Sets TypeName to "<provider>_postgres".
// Parameters: ctx — request context; req — metadata request with ProviderTypeName; resp — response to populate.
// Returns: None; TypeName is written to resp.
func (r *ResourcePostgres) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_postgres"
}

// Schema defines the Terraform schema for vayucloud_postgres.
//
// Purpose: Satisfy resource.Resource.Schema.
// Description: Declares engagement scope, sizing, credentials, backup, version, and tags attributes.
// Parameters: ctx — request context; req — schema request; resp — response to populate with schema.
// Returns: None; schema is written to resp.Schema.
func (r *ResourcePostgres) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Manages a managed PostgreSQL service on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a managed PostgreSQL service (`IKSPostgres`) within a PaaS engagement scope (`engagement_id`, `business_unit_id`, `environment_id`). Supports external object-store backup via `enable_postgres_backup`, storage resize, flavor changes, tag association, and S3 backup toggles on update. Create sends `backup: \"false\"` for platform Commvault backup.\n\nThe provider validates engagement scope before create. Changing `engagement_id`, `business_unit_id`, `environment_id`, or `instance_name` forces replacement. Changing `version` forces replacement.\n\n`password` is write-only; it is sent at create and must remain in configuration after import.",
		Attributes: map[string]schema.Attribute{
			"id":               common.ResourceComputedID(common.AttrResourceIDDesc("PostgreSQL instance")),
			"s3_backup_status": common.ResourceS3BackupStatus(),
			"audit_id":         common.ResourceAuditID(),
			"ingress_url":      common.ResourceIngressURL(),
			"read_write_port":  common.ResourcePostgresReadWritePort(),
			"read_port":        common.ResourcePostgresReadPort(),
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"instance_flavor":  common.ResourceInstanceFlavorRequired(),
			"instance_name":    common.ResourceInstanceName(),
			"password":         common.ResourcePassword(true),
			"replicas":         common.ResourceReplicasString(),
			"storage_capacity": common.ResourceStorageCapacityInt64Required(),
			"username":         common.ResourceUsername(),
			"enable_postgres_backup": schema.SingleNestedAttribute{
				Description:         "External object-store backup configuration for PostgreSQL.",
				MarkdownDescription: "External object-store backup configuration for PostgreSQL. When set, enables backup to the specified bucket and credentials.",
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
						Description:         "Name of the bucket used for PostgreSQL backups.",
						MarkdownDescription: "Name of the bucket used for PostgreSQL backups.",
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

// Configure injects the provider-configured API client into the resource.
func (r *ResourcePostgres) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

// ImportState accepts common.CIMasterImportIDFormat only. Read uses POST /resources/info with `id`.
// The password is write-only and must be set in config.
func (r *ResourcePostgres) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

// Create submits POST /services/IKSPostgres and waits for the audit workflow to complete.
func (r *ResourcePostgres) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourcePostgresModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating Postgres resource", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
	})

	body, err := r.buildCreateBody(ctx, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}
	auditLog, err := common.ProvisionManagedService(ctx, r.client, postgresServiceType, "postgres", body)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Postgres", err.Error())
		return
	}
	ciMasterID, err := common.ResolveManagedServiceCIMasterID(ctx, r.client, postgresServiceType, body, auditLog)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Postgres", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditId = types.StringValue(auditLog.AuditID)
	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Create", err.Error())
		return
	}
	tflog.Info(ctx, "Postgres resource created", map[string]any{
		"instance_name": data.InstanceName.ValueString(),
		"ci_master_id":  ciMasterID,
		"audit_id":      auditLog.AuditID,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourcePostgres) loadFromAPI(ctx context.Context, engagementID int64, data *ResourcePostgresModel, includeComputedNetworking bool) error {
	priorAudit := data.AuditId
	entity, err := common.ReadManagedServiceEntity[ResourcePostgresAPIEntity](ctx, r.client, r.ref(data, engagementID), data.ID)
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
func (r *ResourcePostgres) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourcePostgresModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	if err := r.loadFromAPI(ctx, engagementID, &data, true); err != nil {
		common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Postgres")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update sends a single PATCH /services/IKSPostgres with every changed S3 backup, tag, storage, and flavor field.
func (r *ResourcePostgres) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state ResourcePostgresModel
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
		enablePostgresBackupChanged(data.EnablePostgresBackup, state.EnablePostgresBackup),
		enablePostgresBackupConfigured(data.EnablePostgresBackup),
		func() map[string]any { return resizeBackupPayload(data.EnablePostgresBackup) },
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
		tflog.Debug(ctx, "Updating Postgres resource", map[string]any{
			"instance_name": ref.DeploymentName,
			"ci_master_id":  state.ID.ValueString(),
		})
		if err := common.PatchManagedServiceAndWait(ctx, r.client, postgresServiceType, "postgres", payload); err != nil {
			resp.Diagnostics.AddError("Error Updating Postgres", err.Error())
			return
		}
	}
	data.ID = state.ID
	data.AuditId = state.AuditId
	if err := r.loadFromAPI(ctx, engagementID, &data, false); err != nil {
		resp.Diagnostics.AddError("Error Refreshing After Update", err.Error())
		return
	}
	tflog.Info(ctx, "Postgres resource updated", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
		"changed":       changed,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete sends DELETE /services/IKSPostgres for the live instance.
func (r *ResourcePostgres) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourcePostgresModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	ref := r.ref(&data, engagementID)
	tflog.Debug(ctx, "Deleting Postgres resource", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
	_, err := common.FindManagedService[ResourcePostgresAPIEntity](ctx, r.client, ref)
	if common.HandleLookupError(ctx, err, &resp.State, &resp.Diagnostics, "Error Reading Postgres") {
		return
	}
	body := common.ManagedServiceMinimalDeleteBody(ref)
	if err := common.DeleteManagedServiceAndWait(ctx, r.client, postgresServiceType, "postgres", body); err != nil {
		resp.Diagnostics.AddError("Error Deleting Postgres", err.Error())
		return
	}
	tflog.Info(ctx, "Postgres resource deleted", map[string]any{
		"instance_name": ref.DeploymentName,
		"ci_master_id":  data.ID.ValueString(),
	})
}

func (r *ResourcePostgres) ref(data *ResourcePostgresModel, engagementID int64) common.ManagedServiceRef {
	return common.NewManagedServiceRef(postgresServiceType, engagementID, data.BusinessUnitID, data.EnvironmentID, data.InstanceName)
}

// buildCreateBody validates the engagement scope and assembles the POST /services/IKSPostgres body.
func (r *ResourcePostgres) buildCreateBody(ctx context.Context, engagementID int64, data *ResourcePostgresModel) (map[string]any, error) {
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
	payload["serviceType"] = postgresServiceType
	payload["username"] = data.Username.ValueString()
	payload["password"] = data.Password.ValueString()
	appendEnablePostgresBackupCreatePayload(payload, data.EnablePostgresBackup)
	return payload, nil
}

func enablePostgresBackupConfigured(backup *ResourcePostgresEnablePostgresBackupModel) bool {
	return backup != nil && !backup.BucketName.IsNull() && backup.BucketName.ValueString() != ""
}

func enablePostgresBackupChanged(plan, state *ResourcePostgresEnablePostgresBackupModel) bool {
	if plan == nil || state == nil {
		return plan != state
	}
	return !plan.BackupAccessId.Equal(state.BackupAccessId) ||
		!plan.BackupAccessSecretKey.Equal(state.BackupAccessSecretKey) ||
		!plan.BackupUrl.Equal(state.BackupUrl) ||
		!plan.BucketName.Equal(state.BucketName) ||
		!plan.RetentionDays.Equal(state.RetentionDays)
}

// resizeBackupPayload builds the PATCH resizeBackup object, disabling S3 backup when the block was removed.
func resizeBackupPayload(backup *ResourcePostgresEnablePostgresBackupModel) map[string]any {
	if !enablePostgresBackupConfigured(backup) {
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

func appendEnablePostgresBackupCreatePayload(payload map[string]any, backup *ResourcePostgresEnablePostgresBackupModel) {
	if !enablePostgresBackupConfigured(backup) {
		return
	}
	payload["postgresBackup"] = "true"
	payload["bucketName"] = backup.BucketName.ValueString()
	payload["backupAccessKeyId"] = backup.BackupAccessId.ValueString()
	payload["backupUrl"] = backup.BackupUrl.ValueString()
	payload["retentionDays"] = backup.RetentionDays.ValueString()
	payload["backupAccessSecretKey"] = backup.BackupAccessSecretKey.ValueString()
}

// enablePostgresBackupFromAPI maps the S3 backup fields, returning nil when no bucket is configured.
// The API may omit the secret key, in which case the prior state value is retained.
func enablePostgresBackupFromAPI(prior *ResourcePostgresEnablePostgresBackupModel, entity *ResourcePostgresAPIEntity) *ResourcePostgresEnablePostgresBackupModel {
	if entity.BucketName == "" {
		return nil
	}
	secret := types.StringValue(entity.BackupAccessSecretKey)
	if entity.BackupAccessSecretKey == "" && prior != nil {
		secret = prior.BackupAccessSecretKey
	}
	return &ResourcePostgresEnablePostgresBackupModel{
		BackupAccessId:        types.StringValue(entity.BackupAccessId),
		BackupAccessSecretKey: secret,
		BackupUrl:             types.StringValue(entity.BackupUrl),
		BucketName:            types.StringValue(entity.BucketName),
		RetentionDays:         types.StringValue(entity.RetentionDays),
	}
}

// applyFromAPI copies API entity fields into the Terraform model (password is write-only and never read back).
func applyFromAPI(data *ResourcePostgresModel, entity *ResourcePostgresAPIEntity, includeComputedNetworking bool) error {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return err
	}
	data.ID = types.StringValue(entity.CiMasterID)
	data.InstanceName = types.StringValue(entity.InstanceName)
	data.DisableS3Backup = common.DisableS3BackupFromAPI(entity.PostgresBackup)
	data.S3BackupStatus = common.S3BackupStatusFromAPI(entity.PostgresBackup)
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
	data.EnablePostgresBackup = enablePostgresBackupFromAPI(data.EnablePostgresBackup, entity)
	if includeComputedNetworking {
		data.IngressURL = common.IngressURLFromAPI(entity.IngressURL)
		data.ReadWritePort = entity.ReadWritePort.TerraformString()
		data.ReadPort = entity.ReadPort.TerraformString()
	}
	return nil
}
