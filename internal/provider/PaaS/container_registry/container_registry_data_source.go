// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package container_registry

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataContainerRegistry{}

// NewDataContainerRegistry constructs the vayucloud_container_registry data source.
func NewDataContainerRegistry() datasource.DataSource {
	return &DataContainerRegistry{}
}

// DataContainerRegistry lists managed IKSContainerRegistry instances for an engagement.
type DataContainerRegistry struct {
	client *client.Client
}

type containerRegistryListAPIEntity struct {
	ResourceContainerRegistryAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataContainerRegistryModel holds practitioner input and computed instance list.
type DataContainerRegistryModel struct {
	Filters               *client.ManagedServiceFilters `tfsdk:"filters"`
	ContainerRegistryData []DataContainerRegistryRow    `tfsdk:"container_registry_data"`
}

// DataContainerRegistryRow is one managed container registry in the computed list.
type DataContainerRegistryRow struct {
	ID                      types.String `tfsdk:"id"`
	AuditID                 types.String `tfsdk:"audit_id"`
	EngagementName          types.String `tfsdk:"engagement_name"`
	BusinessUnitID          types.Int64  `tfsdk:"business_unit_id"`
	EnvironmentID           types.Int64  `tfsdk:"environment_id"`
	Cluster                 types.String `tfsdk:"cluster"`
	ContainerRegistryBackup types.String `tfsdk:"container_registry_backup"`
	BusinessUnit            types.String `tfsdk:"business_unit"`
	CpuLimit                types.String `tfsdk:"cpu_limit"`
	Environment             types.String `tfsdk:"environment"`
	RegistryVersion         types.String `tfsdk:"registry_version"`
	InstanceName            types.String `tfsdk:"instance_name"`
	MemoryLimit             types.String `tfsdk:"memory_limit"`
	StorageCapacity         types.Int64  `tfsdk:"storage_capacity"`
}

func (d *DataContainerRegistry) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_container_registry"
}

func (d *DataContainerRegistry) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed container registry services for a PaaS engagement.",
		MarkdownDescription: "Lists managed container registry services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed container registry instances (`IKSContainerRegistry`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"container_registry_data": schema.ListNestedAttribute{
				Description:         "Managed container registry instances matching the engagement and filters.",
				MarkdownDescription: "Managed container registry instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":       common.DataSourceComputedID(common.AttrResourceIDDesc("container registry instance")),
						"audit_id": common.DataSourceAuditIDComputed(),
						"cluster": schema.StringAttribute{
							Description: common.AttrClusterDesc, MarkdownDescription: common.AttrClusterMD,
							Computed: true,
						},
						"container_registry_backup": schema.StringAttribute{
							Description:         common.AttrPlatformBackupDesc,
							MarkdownDescription: common.AttrPlatformBackupMD,
							Computed:            true,
						},
						"business_unit": schema.StringAttribute{
							Description: common.AttrBusinessUnitDesc, MarkdownDescription: common.AttrBusinessUnitMD,
							Computed: true,
						},
						"cpu_limit": schema.StringAttribute{
							Description:         "Maximum CPU limit allocated to the instance.",
							MarkdownDescription: "Maximum CPU limit allocated to the instance.",
							Computed:            true,
						},
						"environment": schema.StringAttribute{
							Description: common.AttrEnvironmentDesc, MarkdownDescription: common.AttrEnvironmentMD,
							Computed: true,
						},
						"registry_version": schema.StringAttribute{
							Description:         common.AttrVersionDesc,
							MarkdownDescription: common.AttrVersionMD,
							Computed:            true,
						},
						"instance_name": schema.StringAttribute{
							Description: common.AttrInstanceNameDesc, MarkdownDescription: common.AttrInstanceNameMD,
							Computed: true,
						},
						"memory_limit": schema.StringAttribute{
							Description:         "Maximum memory limit allocated to the instance.",
							MarkdownDescription: "Maximum memory limit allocated to the instance.",
							Computed:            true,
						},
						"storage_capacity": common.DataSourceStorageCapacityComputed(),
					}),
				},
			},
		},
	}
}

func (d *DataContainerRegistry) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataContainerRegistry) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataContainerRegistryModel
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
	items, err := common.ListEngagementManagedServices[containerRegistryListAPIEntity](ctx, d.client, containerRegistryServiceType, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
		return
	}
	for i := range items {
		row, err := mapDataRow(&items[i])
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
			return
		}
		data.ContainerRegistryData = append(data.ContainerRegistryData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func mapDataRow(entity *containerRegistryListAPIEntity) (DataContainerRegistryRow, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataContainerRegistryRow{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataContainerRegistryRow{
		ID:                      types.StringValue(entity.CiMasterID),
		AuditID:                 types.StringValue(entity.AuditID),
		EngagementName:          common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:          businessUnitID,
		EnvironmentID:           environmentID,
		Cluster:                 types.StringValue(entity.Cluster),
		ContainerRegistryBackup: types.StringValue(entity.Backup),
		BusinessUnit:            types.StringValue(entity.DepartmentName),
		CpuLimit:                types.StringValue(entity.CpuLimit),
		Environment:             types.StringValue(entity.Environment),
		RegistryVersion:         types.StringValue(entity.Version),
		InstanceName:            types.StringValue(entity.InstanceName),
		MemoryLimit:             types.StringValue(entity.MemoryLimit),
		StorageCapacity:         types.Int64Value(storage),
	}, nil
}
