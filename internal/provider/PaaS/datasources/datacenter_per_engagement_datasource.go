// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataDatacenterPerEngagement{}

// NewDataDatacenterPerEngagement constructs the datacenter-per-engagement Terraform data source.
//
// Purpose: Register the datacenter_per_engagement data source with the Terraform provider framework.
// Description: Returns a new DataDatacenterPerEngagement instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataDatacenterPerEngagement.
func NewDataDatacenterPerEngagement() datasource.DataSource {
	return &DataDatacenterPerEngagement{}
}

// DataDatacenterPerEngagement implements the vayucloud_datacenter_per_engagement data source.
//
// Purpose: List data centers (endpoints) available for a PaaS engagement.
// Description: Holds the configured API client used during Read to query endpoints by engagement.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataDatacenterPerEngagement struct {
	client *client.Client
}

// DataDatacenterPerEngagementModel holds Terraform state for the datacenter-per-engagement data source.
//
// Purpose: Map practitioner input and computed datacenter list to Go types.
// Description: Contains required engagement_name and the computed datacenters list.
// Parameters: None (populated by the framework and API responses).
// Returns: N/A (struct type).
type DataDatacenterPerEngagementModel struct {
	Filters     *EndpointListFiltersModel              `tfsdk:"filters"`
	Datacenters []DataDatacenterPerEngagementDataModel `tfsdk:"datacenters"`
}

type EndpointListFiltersModel struct {
	EndpointID types.Int64 `tfsdk:"endpoint_id"`
}

// DataDatacenterPerEngagementDataModel represents one datacenter in the computed list.
//
// Purpose: Map a single endpoint name to Terraform state.
// Description: Stores the computed datacenter_name from the platform endpoint API.
// Parameters: None (name set during Read).
// Returns: N/A (struct type).
type DataDatacenterPerEngagementDataModel struct {
	Name types.String `tfsdk:"endpoint_display_name"`
	Code types.String `tfsdk:"endpoint_code"`
	ID   types.Int64  `tfsdk:"id"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_datacenter_per_engagement.
// Description: Sets resp.TypeName using the provider type name plus the "_datacenter_per_engagement" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataDatacenterPerEngagement) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_paas_datacenter_per_engagement"
}

// Schema defines the Terraform schema for the datacenter-per-engagement data source.
//
// Purpose: Declare required engagement_name and computed datacenters nested list.
// Description: Builds a schema listing endpoint names available for the specified engagement.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataDatacenterPerEngagement) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists data centers (endpoints) available for a PaaS engagement.",
		MarkdownDescription: "Returns data centers (endpoints) for the resolved PaaS engagement.\n\nUse nested `id` as `endpoint_id` on PaaS resources and data sources, or `endpoint_code` on `vayucloud_vayu_container_registry`.",
		Attributes: map[string]schema.Attribute{
			"filters": schema.SingleNestedAttribute{
				Description:         "Filters to apply to the datacenters.",
				MarkdownDescription: "Filters to apply to the datacenters.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"endpoint_id": schema.Int64Attribute{
						Description:         "Endpoint ID to filter by.",
						MarkdownDescription: "Endpoint ID to filter by.",
						Optional:            true,
					},
				},
			},
			"datacenters": schema.ListNestedAttribute{
				Description:         "Data centers available for the engagement.",
				MarkdownDescription: "Data centers available for the engagement.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"endpoint_display_name": schema.StringAttribute{
							Description:         common.AttrEndpointDisplayNameDesc,
							MarkdownDescription: common.AttrEndpointDisplayNameMD,
							Computed:            true,
						},
						"id": common.DataSourceEndpointIDComputed(),
						"endpoint_code": schema.StringAttribute{
							Description:         "Endpoint code (for example EP_V2_BL).",
							MarkdownDescription: "Endpoint code on the engagement. Use as `endpoint_code` on `vayucloud_vayu_container_registry`.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure attaches the provider API client to the data source.
//
// Purpose: Supply the shared Vayu Cloud client for API calls during Read.
// Description: Extracts *client.Client from req.ProviderData when present and stores it on the receiver.
// Parameters: ctx — request context; req — configure request with provider data; resp — configure response for diagnostics.
// Returns: None (sets d.client on success).
// Errors: Adds a diagnostic error if ProviderData is not *client.Client.
func (d *DataDatacenterPerEngagement) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read fetches datacenters for an engagement from the API and writes Terraform state.
//
// Purpose: Populate the computed datacenters list for the requested engagement.
// Description: Loads config, calls GetEndpointsByEngagement, maps endpoint names to state, and sets state.
// Parameters: ctx — request context; req — read request with config; resp — read response for state and diagnostics.
// Returns: None (writes state on resp).
// Errors: Adds diagnostics on config read failure, API errors ("Error Getting Datacenters"), or state set failure.
func (d *DataDatacenterPerEngagement) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataDatacenterPerEngagementModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	datacenters, err := d.client.GetEndpointsByEngagement(ctx, engagementID)
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Datacenters", err.Error())
		return
	}
	var filterEndpointID int64
	if data.Filters != nil && !data.Filters.EndpointID.IsNull() && !data.Filters.EndpointID.IsUnknown() {
		filterEndpointID = data.Filters.EndpointID.ValueInt64()
	}
	for _, dc := range datacenters {
		if filterEndpointID != 0 && filterEndpointID != dc.EndpointId {
			continue
		}
		data.Datacenters = append(data.Datacenters, DataDatacenterPerEngagementDataModel{
			Name: types.StringValue(dc.EndpointName),
			ID:   types.Int64Value(dc.EndpointId),
			Code: types.StringValue(dc.Endpoint),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
