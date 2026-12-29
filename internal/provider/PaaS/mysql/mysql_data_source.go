// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package mysql

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataMySQL{}

// NewDataMySQL constructs the MySQL Terraform data source.
func NewDataMySQL() datasource.DataSource {
	return &DataMySQL{}
}

// DataMySQL implements the vayucloud_mysql data source.
type DataMySQL struct {
	client *client.Client
}

type mysqlListAPIEntity struct {
	ResourceMySQLAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataMySQLModel holds Terraform state for the MySQL data source.
type DataMySQLModel struct {
	Filters   *client.ManagedServiceFilters `tfsdk:"filters"`
	MySQLData []DataMySQLDataModel          `tfsdk:"mysql_data"`
}

// DataMySQLDataModel represents one managed MySQL instance in the computed list.
type DataMySQLDataModel struct {
	ID                types.String                        `tfsdk:"id"`
	AuditId           types.String                        `tfsdk:"audit_id"`
	EngagementName    types.String                        `tfsdk:"engagement_name"`
	BusinessUnitID    types.Int64                         `tfsdk:"business_unit_id"`
	EnvironmentID     types.Int64                         `tfsdk:"environment_id"`
	Cluster           types.String                        `tfsdk:"cluster"`
	BusinessUnit      types.String                        `tfsdk:"business_unit"`
	EnableMySQLBackup ResourceMySQLEnableMySQLBackupModel `tfsdk:"enable_mysql_backup"`
	Environment       types.String                        `tfsdk:"environment"`
	InstanceName      types.String                        `tfsdk:"instance_name"`
	Replicas          types.String                        `tfsdk:"replicas"`
	StorageCapacity   types.Int64                         `tfsdk:"storage_capacity"`
	Username          types.String                        `tfsdk:"username"`
	Version           types.String                        `tfsdk:"version"`
	InstanceFlavor    types.String                        `tfsdk:"instance_flavor"`
	CpuLimit          types.String                        `tfsdk:"cpu_limit"`
	MemoryLimit       types.String                        `tfsdk:"memory_limit"`
	IngressURL        types.String                        `tfsdk:"ingress_url"`
	Ports             types.List                          `tfsdk:"ports"`
	ReadWritePort     types.String                        `tfsdk:"read_write_port"`
}

func (d *DataMySQL) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mysql"
}

func (d *DataMySQL) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed MySQL services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.",
		MarkdownDescription: "Lists managed MySQL services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed MySQL instances (`IKSMySql`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"mysql_data": schema.ListNestedAttribute{
				Description:         "Managed MySQL instances matching the engagement and filters.",
				MarkdownDescription: "Managed MySQL instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":       common.DataSourceComputedID(common.AttrResourceIDDesc("MySQL instance")),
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
						"enable_mysql_backup": schema.SingleNestedAttribute{
							Description:         "External object-store backup configuration for MySQL.",
							MarkdownDescription: "External object-store backup configuration for MySQL.",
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
					}),
				},
			},
		},
	}
}

func (d *DataMySQL) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataMySQL) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataMySQLModel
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
	items, err := common.ListEngagementManagedServices[mysqlListAPIEntity](ctx, d.client, mysqlServiceType, engagementID, data.Filters)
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
		data.MySQLData = append(data.MySQLData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *DataMySQL) applyFromAPI(entity *mysqlListAPIEntity) (DataMySQLDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataMySQLDataModel{}, err
	}
	ports, err := common.PortsListFromAPI(entity.Ports)
	if err != nil {
		return DataMySQLDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	username := entity.Username
	if username == "" {
		username = entity.UserName
	}
	backupBlock := ResourceMySQLEnableMySQLBackupModel{
		BackupAccessId:        common.ComputedStringFromAPI(entity.BackupAccessId),
		BackupAccessSecretKey: common.ComputedStringFromAPI(entity.BackupAccessSecretKey),
		BackupUrl:             common.ComputedStringFromAPI(entity.BackupUrl),
		BucketName:            common.ComputedStringFromAPI(entity.BucketName),
		RetentionDays:         common.ComputedStringFromAPI(entity.RetentionDays),
	}
	row := DataMySQLDataModel{
		ID:                types.StringValue(entity.CiMasterID),
		AuditId:           types.StringValue(entity.AuditId),
		EngagementName:    common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:    businessUnitID,
		EnvironmentID:     environmentID,
		BusinessUnit:      types.StringValue(entity.DepartmentName),
		Cluster:           types.StringValue(entity.Cluster),
		Environment:       types.StringValue(entity.Environment),
		InstanceName:      types.StringValue(entity.InstanceName),
		Replicas:          types.StringValue(entity.Replicas),
		StorageCapacity:   types.Int64Value(storage),
		Username:          types.StringValue(username),
		Version:           types.StringValue(entity.Version),
		EnableMySQLBackup: backupBlock,
		InstanceFlavor:    types.StringValue(entity.Flavor),
		CpuLimit:          types.StringValue(entity.CpuLimit),
		MemoryLimit:       types.StringValue(entity.MemoryLimit),
		IngressURL:        common.IngressURLFromAPI(entity.IngressURL),
		Ports:             ports,
		ReadWritePort:     entity.ReadWritePort.TerraformString(),
	}
	if row.ReadWritePort.IsNull() && len(entity.Ports) > 0 {
		row.ReadWritePort = types.StringValue(entity.Ports[0])
	}
	return row, nil
}
