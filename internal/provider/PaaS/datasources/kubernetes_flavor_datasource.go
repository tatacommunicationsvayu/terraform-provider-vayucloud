// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataVKSFlavors{}

// NewDataVKSFlavors constructs the VKS flavors Terraform data source.
//
// Purpose: Register the kubernetes_flavors data source with the Terraform provider framework.
// Description: Returns a new DataVKSFlavors instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataVKSFlavors.
func NewDataVKSFlavors() datasource.DataSource {
	return &DataVKSFlavors{}
}

// DataVKSFlavors implements the vayucloud_kubernetes_flavors data source.
//
// Purpose: Expose VKS (container) flavors for an engagement and data center.
// Description: Holds the configured API client used during Read to resolve endpoints and query VKS flavors.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataVKSFlavors struct {
	client *client.Client
}

// DataVKSFlavorsModel holds Terraform state for the VKS flavors data source.
//
// Purpose: Map practitioner input and computed flavor list to Go types.
// Description: Contains engagement_name, data_center, optional node_type filter, and computed flavors.
// Parameters: None (populated by the framework and API responses).
// Returns: N/A (struct type).
type DataVKSFlavorsModel struct {
	EndpointID types.Int64               `tfsdk:"endpoint_id"`
	NodeType   types.String              `tfsdk:"node_type"`
	Flavors    []DataVKSFlavorsDataModel `tfsdk:"flavors"`
}

// DataVKSFlavorsDataModel represents one VKS flavor in the computed list.
//
// Purpose: Map VKS flavor SKU and sizing fields to Terraform state.
// Description: Stores CPU, memory, flavor_code, flavor_name, flavor_category, and storage as computed values.
// Parameters: None (fields set during Read from API flavor objects).
// Returns: N/A (struct type).
type DataVKSFlavorsDataModel struct {
	CPU            types.Int64  `tfsdk:"cpu"`
	Memory         types.String `tfsdk:"memory"`
	FlavorCode     types.String `tfsdk:"flavor_code"`
	FlavorName     types.String `tfsdk:"flavor_name"`
	FlavorCategory types.String `tfsdk:"flavor_category"`
	Storage        types.String `tfsdk:"storage"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_kubernetes_flavors.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_kubernetes_flavors" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataVKSFlavors) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_flavors"
}

// Schema defines the Terraform schema for the VKS flavors data source.
//
// Purpose: Declare required engagement and data center inputs plus computed flavor attributes.
// Description: Builds a schema with optional node_type filter and a computed flavors nested list.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataVKSFlavors) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists VKS (container) node flavors for an engagement and data center.",
		MarkdownDescription: "Returns Vayu Kubernetes Service worker or master node flavors for the resolved engagement and `endpoint_id`.\n\nOptionally filter by `node_type` (flavor category).",
		Attributes: map[string]schema.Attribute{
			"endpoint_id": common.DataSourceEndpointIDRequired(),
			"node_type": schema.StringAttribute{
				Description:         "Filter flavors by category (for example, worker or master).",
				MarkdownDescription: "Filter flavors by category (for example, `worker` or `master`). When set, only flavors matching `flavor_category` are returned.",
				Optional:            true,
			},
			"flavors": schema.ListNestedAttribute{
				Description:         "VKS node flavors.",
				MarkdownDescription: "VKS flavors. Each element includes CPU, memory, flavor codes, category, and storage.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"cpu": schema.Int64Attribute{
							Description:         "vCPU count.",
							MarkdownDescription: "vCPU count.",
							Computed:            true,
						},
						"memory": schema.StringAttribute{
							Description:         "Memory size (for example, 8GB).",
							MarkdownDescription: "Memory size (for example, `8GB`).",
							Computed:            true,
						},
						"flavor_code": schema.StringAttribute{
							Description:         "SKU or flavor code.",
							MarkdownDescription: "SKU / flavor code.",
							Computed:            true,
						},
						"flavor_name": schema.StringAttribute{
							Description:         "Display flavor name.",
							MarkdownDescription: "Display flavor name.",
							Computed:            true,
						},
						"flavor_category": schema.StringAttribute{
							Description:         "Flavor category (for example, worker).",
							MarkdownDescription: "Flavor category (for example, `worker`).",
							Computed:            true,
						},
						"storage": schema.StringAttribute{
							Description:         "Disk size (for example, 100GB).",
							MarkdownDescription: "Disk size (for example, `100GB`).",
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
func (d *DataVKSFlavors) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read fetches VKS flavors from the API and writes Terraform state.
//
// Purpose: Populate the computed flavors list for the given engagement, data center, and optional node type.
// Description: Resolves endpoint ID, builds a container-type payload, fetches VKS flavors, filters by node_type when set, and sets state.
// Parameters: ctx — request context; req — read request with config; resp — read response for state and diagnostics.
// Returns: None (writes state on resp).
// Errors: Adds diagnostics on config read failure, API errors ("Error Getting Flavors"), or state set failure.
func (d *DataVKSFlavors) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataVKSFlavorsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	payload := map[string]any{
		"engagementId": engagementID,
		"endpointId":   data.EndpointID.ValueInt64(),
		"type":         "container",
	}
	flavors, err := d.client.GetVKSFlavors(ctx, payload)
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Flavors", err.Error())
		return
	}
	for _, flavor := range flavors {
		if data.NodeType.ValueString() != "" && flavor.FlavorCategory != data.NodeType.ValueString() {
			continue
		}
		data.Flavors = append(data.Flavors, DataVKSFlavorsDataModel{
			CPU:            types.Int64Value(int64(flavor.VCpu)),
			Memory:         types.StringValue(fmt.Sprintf("%dGB", (flavor.VRam / 1024))),
			FlavorCode:     types.StringValue(flavor.SkuCode),
			FlavorName:     types.StringValue(flavor.FlavorName),
			FlavorCategory: types.StringValue(flavor.FlavorCategory),
			Storage:        types.StringValue(fmt.Sprintf("%dGB", flavor.VDisk)),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
