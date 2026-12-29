// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package jenkins

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataJenkins{}

// NewDataJenkins constructs the Jenkins Terraform data source.
//
// Purpose: Register the jenkins data source with the Terraform provider framework.
// Description: Returns a new DataJenkins instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataJenkins.
func NewDataJenkins() datasource.DataSource {
	return &DataJenkins{}
}

// DataJenkinsModel holds Terraform state for the Jenkins data source.
//
// Purpose: Map practitioner input and computed Jenkins instance list to Go types.
// Description: Contains engagement_name, optional filters, and the computed jenkins_data nested list.
// Parameters: None (populated during Read).
// Returns: N/A (struct type).
type DataJenkinsModel struct {
	Filters     *client.ManagedServiceFilters `tfsdk:"filters"`
	JenkinsData []DataJenkinsDataModel        `tfsdk:"jenkins_data"`
}

// DataJenkins implements the vayucloud_jenkins data source.
//
// Purpose: List managed Jenkins services for a PaaS engagement.
// Description: Holds the configured API client used during Read to query listManagedServices for IKSJenkins.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataJenkins struct {
	client *client.Client
}

type jenkinsListAPIEntity struct {
	ResourceJenkinsAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataJenkinsDataModel represents one managed Jenkins instance in the computed list.
//
// Purpose: Map a single Jenkins service entry to Terraform state.
// Description: Stores cluster, sizing, version, plugins, and placement attributes for one Jenkins instance.
// Parameters: None (fields set during Read via applyFromAPI).
// Returns: N/A (struct type).
type DataJenkinsDataModel struct {
	EngagementName    types.String `tfsdk:"engagement_name"`
	BusinessUnitID    types.Int64  `tfsdk:"business_unit_id"`
	EnvironmentID     types.Int64  `tfsdk:"environment_id"`
	Cluster           types.String `tfsdk:"cluster"`
	Backup            types.String `tfsdk:"backup"`
	BusinessUnit      types.String `tfsdk:"business_unit"`
	CpuLimit          types.String `tfsdk:"cpu_limit"`
	Environment       types.String `tfsdk:"environment"`
	JenkinsVersion    types.String `tfsdk:"jenkins_version"`
	InstanceName      types.String `tfsdk:"instance_name"`
	MemoryLimit       types.String `tfsdk:"memory_limit"`
	StorageCapacity   types.Int64  `tfsdk:"storage_capacity"`
	PluginWithVersion types.String `tfsdk:"plugin_with_version"`
	IngressURL        types.String `tfsdk:"ingress_url"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_jenkins.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_jenkins" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataJenkins) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jenkins"
}

// Schema defines the Terraform schema for the Jenkins data source.
//
// Purpose: Declare required engagement_name, optional filters, and computed jenkins_data attributes.
// Description: Builds a schema with nested Jenkins instance attributes including cluster, backup, sizing, and plugin fields.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataJenkins) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed Jenkins services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.",
		MarkdownDescription: "Lists managed Jenkins services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed Jenkins instances (`IKSJenkins`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"jenkins_data": schema.ListNestedAttribute{
				Description:         "Managed Jenkins instances matching the engagement and filters.",
				MarkdownDescription: "Managed Jenkins instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"cluster": schema.StringAttribute{
							Description: common.AttrClusterDesc, MarkdownDescription: common.AttrClusterMD,
							Computed: true,
						},
						"backup": schema.StringAttribute{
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
						"jenkins_version": schema.StringAttribute{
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
						"plugin_with_version": schema.StringAttribute{
							Description:         "Installed Jenkins plugins in plugin:version format.",
							MarkdownDescription: "Installed Jenkins plugins in `plugin:version` format.",
							Computed:            true,
						},
						"ingress_url": common.DataSourceIngressURL(),
					}),
				},
			},
		},
	}
}

// Configure attaches the provider API client to the data source.
func (d *DataJenkins) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read lists managed Jenkins services for the engagement, honouring the optional filters.
func (d *DataJenkins) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataJenkinsModel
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
	items, err := common.ListEngagementManagedServices[jenkinsListAPIEntity](ctx, d.client, jenkinsServiceType, engagementID, data.Filters)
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
		data.JenkinsData = append(data.JenkinsData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// applyFromAPI maps a Jenkins API entity to a Terraform data model.
//
// Purpose: Convert a ResourceJenkinsAPIEntity from the listManagedServices response into DataJenkinsDataModel.
// Description: Copies instance name, cluster, backup, sizing, version, plugins, and placement fields to Terraform types.
// Parameters: entity — pointer to the API response item for one Jenkins instance.
// Returns: A DataJenkinsDataModel populated from the API entity.
func (d *DataJenkins) applyFromAPI(entity *jenkinsListAPIEntity) (DataJenkinsDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataJenkinsDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataJenkinsDataModel{
		EngagementName:    common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:    businessUnitID,
		EnvironmentID:     environmentID,
		InstanceName:      types.StringValue(entity.InstanceName),
		Cluster:           types.StringValue(entity.Cluster),
		Backup:            types.StringValue(entity.Backup),
		BusinessUnit:      types.StringValue(entity.DepartmentName),
		CpuLimit:          types.StringValue(entity.CpuLimit),
		Environment:       types.StringValue(entity.Environment),
		JenkinsVersion:    types.StringValue(entity.JenkinsVersion),
		MemoryLimit:       types.StringValue(entity.MemoryLimit),
		StorageCapacity:   types.Int64Value(storage),
		PluginWithVersion: types.StringValue(entity.PluginWithVersion),
		IngressURL:        common.IngressURLFromAPI(entity.IngressURL),
	}, nil
}
