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

var _ datasource.DataSource = &DataJenkinsPlugin{}

// NewDataJenkinsPlugin constructs the Jenkins plugins Terraform data source.
//
// Purpose: Register the jenkins_plugins data source with the Terraform provider framework.
// Description: Returns a new DataJenkinsPlugin instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataJenkinsPlugin.
func NewDataJenkinsPlugin() datasource.DataSource {
	return &DataJenkinsPlugin{}
}

// DataJenkinsPlugin implements the vayucloud_jenkins_plugins data source.
//
// Purpose: Expose available Jenkins plugins from the platform cluster template.
// Description: Holds the configured API client used during Read to query Jenkins form controls.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataJenkinsPlugin struct {
	client *client.Client
}

// DataJenkinsPluginModel holds Terraform state for the Jenkins plugins data source.
//
// Purpose: Map computed plugins list to Go types.
// Description: Contains the plugins nested list populated from cluster template plugin form control options.
// Parameters: None (populated during Read).
// Returns: N/A (struct type).
type DataJenkinsPluginModel struct {
	Plugins []DataJenkinsPluginDataModel `tfsdk:"plugins"`
}

// DataJenkinsPluginDataModel represents one Jenkins plugin in the computed list.
//
// Purpose: Map a single plugin option name to Terraform state.
// Description: Stores the computed plugin name from cluster template form control options.
// Parameters: None (name set during Read).
// Returns: N/A (struct type).
type DataJenkinsPluginDataModel struct {
	Name types.String `tfsdk:"name"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_jenkins_plugins.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_jenkins_plugins" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataJenkinsPlugin) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jenkins_plugins"
}

// Schema defines the Terraform schema for the Jenkins plugins data source.
//
// Purpose: Declare the computed plugins nested list attribute.
// Description: Builds a schema with plugin name per list element.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataJenkinsPlugin) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists available Jenkins plugins from PaaS cluster templates.",
		MarkdownDescription: "Returns available Jenkins plugin names from the Jenkins cluster template plugin form control.\n\nCombine with a version when setting `plugin_with_version` on `vayucloud_jenkins` (format `plugin:version`).",
		Attributes: map[string]schema.Attribute{
			"plugins": schema.ListNestedAttribute{
				Description:         "Available Jenkins plugins.",
				MarkdownDescription: "Available Jenkins plugins.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description:         "Supported version or flavor name.",
							MarkdownDescription: "Supported version or flavor name.",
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
func (d *DataJenkinsPlugin) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read fetches Jenkins plugin options from cluster templates and writes Terraform state.
//
// Purpose: Populate the computed plugins list from the Jenkins cluster template plugin form control.
// Description: Loads config, fetches Jenkins cluster templates (service ID 4), extracts plugin options, and sets state.
// Parameters: ctx — request context; req — read request with config; resp — read response for state and diagnostics.
// Returns: None (writes state on resp).
// Errors: Adds diagnostics on config read failure, API errors ("Error Getting Versions"), or state set failure.
func (d *DataJenkinsPlugin) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataJenkinsPluginModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}

	clusterTemplates, err := d.client.GetClusterTemplateForPaas(ctx, 4, "jenkins")
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Versions", err.Error())
		return
	}
OUTER:
	for _, clusterTemplate := range clusterTemplates {
		for _, formControl := range clusterTemplate.FormControls {
			if formControl.Name == "plugin" {
				for _, option := range formControl.Options {
					data.Plugins = append(data.Plugins, DataJenkinsPluginDataModel{
						Name: types.StringValue(option.ItemName),
					})
				}
				break OUTER
			}
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
