// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package gitlab

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataGitlab{}

// NewDataGitlab constructs the GitLab Terraform data source.
//
// Purpose: Register the gitlab data source with the Terraform provider framework.
// Description: Returns a new DataGitlab instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataGitlab.
func NewDataGitlab() datasource.DataSource {
	return &DataGitlab{}
}

// DataGitlabModel holds Terraform state for the GitLab data source.
//
// Purpose: Map practitioner input and computed GitLab instance list to Go types.
// Description: Contains engagement_name, optional filters, and the computed gitlab_data nested list.
// Parameters: None (populated during Read).
// Returns: N/A (struct type).
type DataGitlabModel struct {
	Filters    *client.ManagedServiceFilters `tfsdk:"filters"`
	GitlabData []DataGitlabDataModel         `tfsdk:"gitlab_data"`
}

// DataGitlab implements the vayucloud_gitlab data source.
//
// Purpose: List managed GitLab services for a PaaS engagement.
// Description: Holds the configured API client used during Read to query listManagedServices for IKSGitlab.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataGitlab struct {
	client *client.Client
}

type gitlabListAPIEntity struct {
	ResourceGitlabAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataGitlabDataModel represents one managed GitLab instance in the computed list.
//
// Purpose: Map a single GitLab service entry to Terraform state.
// Description: Stores cluster, backup, sizing, version, and placement attributes for one GitLab instance.
// Parameters: None (fields set during Read via applyFromAPI).
// Returns: N/A (struct type).
type DataGitlabDataModel struct {
	ID              types.String `tfsdk:"id"`
	AuditId         types.String `tfsdk:"audit_id"`
	EngagementName  types.String `tfsdk:"engagement_name"`
	BusinessUnitID  types.Int64  `tfsdk:"business_unit_id"`
	EnvironmentID   types.Int64  `tfsdk:"environment_id"`
	Cluster         types.String `tfsdk:"cluster"`
	Backup          types.String `tfsdk:"gitlab_backup"`
	BusinessUnit    types.String `tfsdk:"business_unit"`
	CpuLimit        types.String `tfsdk:"cpu_limit"`
	Environment     types.String `tfsdk:"environment"`
	InstanceFlavor  types.String `tfsdk:"instance_flavor"`
	GitlabVersion   types.String `tfsdk:"gitlab_version"`
	InstanceName    types.String `tfsdk:"instance_name"`
	MemoryLimit     types.String `tfsdk:"memory_limit"`
	StorageCapacity types.Int64  `tfsdk:"storage_capacity"`
	IngressURL      types.String `tfsdk:"ingress_url"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_gitlab.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_gitlab" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataGitlab) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gitlab"
}

// Schema defines the Terraform schema for the GitLab data source.
//
// Purpose: Declare required engagement_name, optional filters, and computed gitlab_data attributes.
// Description: Builds a schema with nested GitLab instance attributes including cluster, backup, sizing, and version fields.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataGitlab) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed GitLab services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.",
		MarkdownDescription: "Lists managed GitLab services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed GitLab instances (`IKSGitlab`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"gitlab_data": schema.ListNestedAttribute{
				Description:         "Managed GitLab instances matching the engagement and filters.",
				MarkdownDescription: "Managed GitLab instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":       common.DataSourceComputedID(common.AttrResourceIDDesc("GitLab instance")),
						"audit_id": common.DataSourceAuditIDComputed(),
						"cluster": schema.StringAttribute{
							Description: common.AttrClusterDesc, MarkdownDescription: common.AttrClusterMD,
							Computed: true,
						},
						"gitlab_backup": schema.StringAttribute{
							Description:         "Whether platform-managed backup is enabled.",
							MarkdownDescription: "Whether platform-managed backup is enabled.",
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
						"instance_flavor": schema.StringAttribute{
							Description: common.AttrInstanceFlavorDesc, MarkdownDescription: common.AttrInstanceFlavorMD,
							Computed: true,
						},
						"gitlab_version": schema.StringAttribute{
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
						"ingress_url":      common.DataSourceIngressURL(),
					}),
				},
			},
		},
	}
}

// Configure attaches the provider API client to the data source.
func (d *DataGitlab) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read lists managed GitLab services for the engagement, honouring the optional filters.
func (d *DataGitlab) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataGitlabModel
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
	items, err := common.ListEngagementManagedServices[gitlabListAPIEntity](ctx, d.client, gitlabServiceType, engagementID, data.Filters)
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
		data.GitlabData = append(data.GitlabData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// applyFromAPI maps a GitLab API entity to a Terraform data model.
//
// Purpose: Convert a ResourceGitlabAPIEntity from the listManagedServices response into DataGitlabDataModel.
// Description: Copies instance name, cluster, backup, sizing, version, and placement fields to Terraform types.
// Parameters: entity — pointer to the API response item for one GitLab instance.
// Returns: A DataGitlabDataModel populated from the API entity.
func (d *DataGitlab) applyFromAPI(entity *gitlabListAPIEntity) (DataGitlabDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataGitlabDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataGitlabDataModel{
		ID:              types.StringValue(entity.resolvedCIMasterID()),
		AuditId:         types.StringValue(entity.AuditId),
		EngagementName:  common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:  businessUnitID,
		EnvironmentID:   environmentID,
		InstanceName:    types.StringValue(entity.InstanceName),
		Cluster:         types.StringValue(entity.Cluster),
		Backup:          types.StringValue(entity.Backup),
		BusinessUnit:    types.StringValue(entity.DepartmentName),
		CpuLimit:        types.StringValue(entity.CpuLimit),
		Environment:     types.StringValue(entity.Environment),
		InstanceFlavor:  types.StringValue(entity.Flavor),
		GitlabVersion:   types.StringValue(entity.GitlabVersion),
		MemoryLimit:     types.StringValue(entity.MemoryLimit),
		StorageCapacity: types.Int64Value(storage),
		IngressURL:      common.IngressURLFromAPI(entity.IngressURL),
	}, nil
}
