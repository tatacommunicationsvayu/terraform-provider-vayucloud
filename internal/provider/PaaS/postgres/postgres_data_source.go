// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package postgres

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataPostgres{}

// NewDataPostgres constructs the PostgreSQL Terraform data source.
//
// Purpose: Register the postgres data source with the Terraform provider framework.
// Description: Returns a new DataPostgres instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataPostgres.
func NewDataPostgres() datasource.DataSource {
	return &DataPostgres{}
}

// DataPostgres implements the vayucloud_postgres data source.
//
// Purpose: List managed PostgreSQL services for a PaaS engagement.
// Description: Holds the configured API client used during Read to query listManagedServices for IKSPostgres.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataPostgres struct {
	client *client.Client
}

type postgresListAPIEntity struct {
	ResourcePostgresAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataPostgresModel holds Terraform state for the PostgreSQL data source.
//
// Purpose: Map practitioner input and computed PostgreSQL instance list to Go types.
// Description: Contains engagement_id, optional filters, and the computed postgres_data nested list.
// Parameters: None (populated during Read).
// Returns: N/A (struct type).
type DataPostgresModel struct {
	Filters      *client.ManagedServiceFilters `tfsdk:"filters"`
	PostgresData []DataPostgresDataModel       `tfsdk:"postgres_data"`
}

// DataPostgresDataModel represents one managed PostgreSQL instance in the computed list.
//
// Purpose: Map a single PostgreSQL service entry to Terraform state.
// Description: Stores cluster, backup, sizing, credentials, and nested enable_postgres_backup configuration fields.
// Parameters: None (fields set during Read via applyFromAPI).
// Returns: N/A (struct type).
type DataPostgresDataModel struct {
	ID                   types.String                              `tfsdk:"id"`
	AuditId              types.String                              `tfsdk:"audit_id"`
	EngagementName       types.String                              `tfsdk:"engagement_name"`
	BusinessUnitID       types.Int64                               `tfsdk:"business_unit_id"`
	EnvironmentID        types.Int64                               `tfsdk:"environment_id"`
	Cluster              types.String                              `tfsdk:"cluster"`
	BusinessUnit         types.String                              `tfsdk:"business_unit"`
	EnablePostgresBackup ResourcePostgresEnablePostgresBackupModel `tfsdk:"enable_postgres_backup"`
	Environment          types.String                              `tfsdk:"environment"`
	InstanceName         types.String                              `tfsdk:"instance_name"`
	Replicas             types.String                              `tfsdk:"replicas"`
	StorageCapacity      types.Int64                               `tfsdk:"storage_capacity"`
	Username             types.String                              `tfsdk:"username"`
	Version              types.String                              `tfsdk:"version"`
	InstanceFlavor       types.String                              `tfsdk:"instance_flavor"`
	CpuLimit             types.String                              `tfsdk:"cpu_limit"`
	MemoryLimit          types.String                              `tfsdk:"memory_limit"`
	IngressURL           types.String                              `tfsdk:"ingress_url"`
	ReadWritePort        types.String                              `tfsdk:"read_write_port"`
	ReadPort             types.String                              `tfsdk:"read_port"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_postgres.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_postgres" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataPostgres) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_postgres"
}

// Schema defines the Terraform schema for the PostgreSQL data source.
//
// Purpose: Declare required engagement_name, optional filters, and computed postgres_data attributes.
// Description: Builds a schema with nested PostgreSQL instance attributes including enable_postgres_backup block.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataPostgres) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed PostgreSQL services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.",
		MarkdownDescription: "Lists managed PostgreSQL services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed PostgreSQL instances (`IKSPostgres`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"postgres_data": schema.ListNestedAttribute{
				Description:         "Managed PostgreSQL instances matching the engagement and filters.",
				MarkdownDescription: "Managed PostgreSQL instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":       common.DataSourceComputedID(common.AttrResourceIDDesc("PostgreSQL instance")),
						"audit_id": common.DataSourceAuditIDComputed(),
						"business_unit": schema.StringAttribute{
							Description:         common.AttrBusinessUnitDesc,
							MarkdownDescription: common.AttrBusinessUnitMD,
							Computed:            true,
						},
						"cpu_limit": schema.StringAttribute{
							Description:         "Maximum CPU limit allocated to the instance.",
							MarkdownDescription: "Maximum CPU limit allocated to the instance.",
							Computed:            true,
						},
						"memory_limit": schema.StringAttribute{
							Description:         "Maximum memory limit allocated to the instance.",
							MarkdownDescription: "Maximum memory limit allocated to the instance.",
							Computed:            true,
						},
						"cluster": schema.StringAttribute{
							Description:         common.AttrClusterDesc,
							MarkdownDescription: common.AttrClusterMD,
							Computed:            true,
						},
						"enable_postgres_backup": schema.SingleNestedAttribute{
							Description:         "External object-store backup configuration for PostgreSQL.",
							MarkdownDescription: "External object-store backup configuration for PostgreSQL.",
							Computed:            true,
							Attributes: map[string]schema.Attribute{
								"backup_access_id": schema.StringAttribute{
									Description:         "Access key ID for the backup object store.",
									MarkdownDescription: "Access key ID for the backup object store.",
									Computed:            true,
								},
								"backup_access_secret_key": schema.StringAttribute{
									Description:         "Secret access key for the backup object store.",
									MarkdownDescription: "Secret access key for the backup object store.",
									Computed:            true,
									Sensitive:           true,
								},
								"backup_url": schema.StringAttribute{
									Description:         "Base URL of the backup object store.",
									MarkdownDescription: "Base URL of the backup object store.",
									Computed:            true,
								},
								"bucket_name": schema.StringAttribute{
									Description:         "Name of the backup bucket.",
									MarkdownDescription: "Name of the backup bucket.",
									Computed:            true,
								},
								"retention_days": schema.StringAttribute{
									Description:         "Number of days backups are retained.",
									MarkdownDescription: "Number of days backups are retained.",
									Computed:            true,
								},
							},
						},
						"environment": schema.StringAttribute{
							Description:         common.AttrEnvironmentDesc,
							MarkdownDescription: common.AttrEnvironmentMD,
							Computed:            true,
						},
						"instance_name": schema.StringAttribute{
							Description:         common.AttrInstanceNameDesc,
							MarkdownDescription: common.AttrInstanceNameMD,
							Computed:            true,
						},
						"replicas": schema.StringAttribute{
							Description:         common.AttrReplicasDesc,
							MarkdownDescription: common.AttrReplicasMD,
							Computed:            true,
						},
						"storage_capacity": common.DataSourceStorageCapacityComputed(),
						"instance_flavor": schema.StringAttribute{
							Description:         common.AttrInstanceFlavorDesc,
							MarkdownDescription: common.AttrInstanceFlavorMD,
							Computed:            true,
						},
						"username": schema.StringAttribute{
							Description:         common.AttrUsernameDesc,
							MarkdownDescription: common.AttrUsernameMD,
							Computed:            true,
						},
						"version": schema.StringAttribute{
							Description:         common.AttrVersionDesc,
							MarkdownDescription: common.AttrVersionMD,
							Computed:            true,
						},
						"ingress_url":     common.DataSourceIngressURL(),
						"read_write_port": common.DataSourcePostgresReadWritePort(),
						"read_port":       common.DataSourcePostgresReadPort(),
					}),
				},
			},
		},
	}
}

// Configure attaches the provider API client to the data source.
func (d *DataPostgres) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read lists managed PostgreSQL services for the engagement, honouring the optional filters.
func (d *DataPostgres) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataPostgresModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := common.ValidateManagedServiceFilters(data.Filters); err != nil {
		resp.Diagnostics.AddError("Missing Required Filter", err.Error())
		return
	}
	items, err := common.ListEngagementManagedServices[postgresListAPIEntity](ctx, d.client, postgresServiceType, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
		return
	}
	for i := range items {
		row, err := d.applyFromAPI(&items[i])
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
			return
		}
		data.PostgresData = append(data.PostgresData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// applyFromAPI maps a PostgreSQL API entity to a Terraform data model.
//
// Purpose: Convert a ResourcePostgresAPIEntity from the listManagedServices response into DataPostgresDataModel.
// Description: Copies cluster, backup, sizing, credentials, and external backup configuration fields to Terraform types.
// Parameters: entity — pointer to the API response item for one PostgreSQL instance.
// Returns: A DataPostgresDataModel populated from the API entity.
func (d *DataPostgres) applyFromAPI(entity *postgresListAPIEntity) (DataPostgresDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataPostgresDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataPostgresDataModel{
		ID:              types.StringValue(entity.CiMasterID),
		AuditId:         types.StringValue(entity.AuditId),
		EngagementName:  common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:  businessUnitID,
		EnvironmentID:   environmentID,
		BusinessUnit:    types.StringValue(entity.DepartmentName),
		Cluster:         types.StringValue(entity.Cluster),
		Environment:     types.StringValue(entity.Environment),
		InstanceName:    types.StringValue(entity.InstanceName),
		Replicas:        types.StringValue(entity.Replicas),
		StorageCapacity: types.Int64Value(storage),
		Username:        types.StringValue(entity.Username),
		Version:         types.StringValue(entity.Version),
		EnablePostgresBackup: ResourcePostgresEnablePostgresBackupModel{
			BackupAccessId:        types.StringValue(entity.BackupAccessId),
			BackupAccessSecretKey: types.StringValue(entity.BackupAccessSecretKey),
			BackupUrl:             types.StringValue(entity.BackupUrl),
			BucketName:            types.StringValue(entity.BucketName),
			RetentionDays:         types.StringValue(entity.RetentionDays),
		},
		InstanceFlavor: types.StringValue(entity.Flavor),
		CpuLimit:       types.StringValue(entity.CpuLimit),
		MemoryLimit:    types.StringValue(entity.MemoryLimit),
		IngressURL:     common.IngressURLFromAPI(entity.IngressURL),
		ReadWritePort:  entity.ReadWritePort.TerraformString(),
		ReadPort:       entity.ReadPort.TerraformString(),
	}, nil
}
