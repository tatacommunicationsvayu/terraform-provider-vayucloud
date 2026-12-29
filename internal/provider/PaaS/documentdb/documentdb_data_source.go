// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package documentdb

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataDocumentDB{}

// NewDataDocumentDB constructs the DocumentDB Terraform data source.
func NewDataDocumentDB() datasource.DataSource {
	return &DataDocumentDB{}
}

// DataDocumentDB implements the vayucloud_documentdb data source.
type DataDocumentDB struct {
	client *client.Client
}

type documentdbListAPIEntity struct {
	ResourceDocumentDBAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataDocumentDBModel holds Terraform state for the DocumentDB data source.
type DataDocumentDBModel struct {
	Filters        *client.ManagedServiceFilters `tfsdk:"filters"`
	DocumentDBData []DataDocumentDBDataModel     `tfsdk:"documentdb_data"`
}

// DataDocumentDBDataModel represents one managed DocumentDB instance in the computed list.
type DataDocumentDBDataModel struct {
	ID                     types.String                                  `tfsdk:"id"`
	AuditId                types.String                                  `tfsdk:"audit_id"`
	EngagementName         types.String                                  `tfsdk:"engagement_name"`
	BusinessUnitID         types.Int64                                   `tfsdk:"business_unit_id"`
	EnvironmentID          types.Int64                                   `tfsdk:"environment_id"`
	Cluster                types.String                                  `tfsdk:"cluster"`
	BusinessUnit           types.String                                  `tfsdk:"business_unit"`
	EnableDocumentDBBackup ResourceDocumentDBEnableDocumentDBBackupModel `tfsdk:"enable_documentdb_backup"`
	Environment            types.String                                  `tfsdk:"environment"`
	InstanceName           types.String                                  `tfsdk:"instance_name"`
	Replicas               types.String                                  `tfsdk:"replicas"`
	StorageCapacity        types.Int64                                   `tfsdk:"storage_capacity"`
	Username               types.String                                  `tfsdk:"username"`
	Version                types.String                                  `tfsdk:"version"`
	InstanceFlavor         types.String                                  `tfsdk:"instance_flavor"`
	CpuLimit               types.String                                  `tfsdk:"cpu_limit"`
	MemoryLimit            types.String                                  `tfsdk:"memory_limit"`
	IngressURL             types.String                                  `tfsdk:"ingress_url"`
	Ports                  types.List                                    `tfsdk:"ports"`
	ReadWritePort          types.String                                  `tfsdk:"read_write_port"`
	ReadPort               types.String                                  `tfsdk:"read_port"`
}

func (d *DataDocumentDB) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_documentdb"
}

func (d *DataDocumentDB) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed DocumentDB services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.",
		MarkdownDescription: "Lists managed DocumentDB services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed DocumentDB instances (`IKSDocumentDB`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"documentdb_data": schema.ListNestedAttribute{
				Description:         "Managed DocumentDB instances matching the engagement and filters.",
				MarkdownDescription: "Managed DocumentDB instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":       common.DataSourceComputedID(common.AttrResourceIDDesc("DocumentDB instance")),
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
						"enable_documentdb_backup": schema.SingleNestedAttribute{
							Description:         "External object-store backup configuration for DocumentDB.",
							MarkdownDescription: "External object-store backup configuration for DocumentDB.",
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
						"ports":           common.DataSourceServicePorts(),
						"read_write_port": common.DataSourcePostgresReadWritePort(),
						"read_port":       common.DataSourcePostgresReadPort(),
					}),
				},
			},
		},
	}
}

func (d *DataDocumentDB) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataDocumentDB) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataDocumentDBModel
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
	items, err := common.ListEngagementManagedServices[documentdbListAPIEntity](ctx, d.client, documentdbServiceType, engagementID, data.Filters)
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
		data.DocumentDBData = append(data.DocumentDBData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *DataDocumentDB) applyFromAPI(entity *documentdbListAPIEntity) (DataDocumentDBDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataDocumentDBDataModel{}, err
	}
	ports, err := common.PortsListFromAPI(entity.Ports)
	if err != nil {
		return DataDocumentDBDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	username := entity.Username
	if username == "" {
		username = entity.UserName
	}
	backupBlock := ResourceDocumentDBEnableDocumentDBBackupModel{
		BackupAccessId:        types.StringValue(entity.BackupAccessId),
		BackupAccessSecretKey: types.StringValue(entity.BackupAccessSecretKey),
		BackupUrl:             types.StringValue(entity.BackupUrl),
		BucketName:            types.StringValue(entity.BucketName),
		RetentionDays:         types.StringValue(entity.RetentionDays),
	}
	return DataDocumentDBDataModel{
		ID:                     types.StringValue(entity.CiMasterID),
		AuditId:                types.StringValue(entity.AuditId),
		EngagementName:         common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:         businessUnitID,
		EnvironmentID:          environmentID,
		BusinessUnit:           types.StringValue(entity.DepartmentName),
		Cluster:                types.StringValue(entity.Cluster),
		Environment:            types.StringValue(entity.Environment),
		InstanceName:           types.StringValue(entity.InstanceName),
		Replicas:               types.StringValue(entity.Replicas),
		StorageCapacity:        types.Int64Value(storage),
		Username:               types.StringValue(username),
		Version:                types.StringValue(entity.Version),
		EnableDocumentDBBackup: backupBlock,
		InstanceFlavor:         types.StringValue(entity.Flavor),
		CpuLimit:               types.StringValue(entity.CpuLimit),
		MemoryLimit:            types.StringValue(entity.MemoryLimit),
		IngressURL:             common.IngressURLFromAPI(entity.IngressURL),
		Ports:                  ports,
		ReadWritePort:          entity.ReadWritePort.TerraformString(),
		ReadPort:               entity.ReadPort.TerraformString(),
	}, nil
}
