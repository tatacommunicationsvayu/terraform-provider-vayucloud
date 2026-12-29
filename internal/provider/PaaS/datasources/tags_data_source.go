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

var _ datasource.DataSource = &DataTags{}

// NewDataTags constructs the PaaS tags Terraform data source.
//
// Purpose: Register the tags data source with the Terraform provider framework.
// Description: Returns a new DataTags instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataTags.
func NewDataTags() datasource.DataSource {
	return &DataTags{}
}

// DataTags implements the vayucloud_tags data source.
//
// Purpose: List tags available on a PaaS engagement.
// Description: Holds the configured API client used during Read to resolve engagements and fetch tag lists.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataTags struct {
	client *client.Client
}

// DataTagsModel holds Terraform state for the tags data source.
//
// Purpose: Map practitioner input and computed tag list to Go types.
// Description: Contains required engagement_name and the computed tags nested list.
// Parameters: None (populated by the framework and API responses).
// Returns: N/A (struct type).
type DataTagsModel struct {
	Tags []DataTagsDataModel `tfsdk:"tags"`
}

// DataTagsDataModel represents one tag in the computed list.
//
// Purpose: Map a single tag name and description to Terraform state.
// Description: Stores computed name and description from the portal tag list API.
// Parameters: None (fields set during Read).
// Returns: N/A (struct type).
type DataTagsDataModel struct {
	ID          types.Int64  `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_tags.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_tags" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataTags) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_tags"
}

// Schema defines the Terraform schema for the tags data source.
//
// Purpose: Declare required engagement_name and computed tags nested list.
// Description: Builds a schema with tag name and description per list element.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataTags) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists tags available on a PaaS engagement.",
		MarkdownDescription: "Returns tags defined on an engagement from the portal tag list API.\n\nUse tag `name` values (and `id` where required) on PaaS resource `tags` arguments.",
		Attributes: map[string]schema.Attribute{
			"tags": schema.ListNestedAttribute{
				Description:         common.AttrTagsDataSourceListDesc,
				MarkdownDescription: common.AttrTagsDataSourceListMD,
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Description:         "Tag ID.",
							MarkdownDescription: "Tag ID.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							Description:         "Tag name.",
							MarkdownDescription: "Tag name.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							Description:         "Tag description.",
							MarkdownDescription: "Tag description.",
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
func (d *DataTags) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read fetches tags for an engagement from the API and writes Terraform state.
//
// Purpose: Populate the computed tags list for the requested engagement.
// Description: Resolves engagement ID, GETs tag lists, validates response status, and sets state.
// Parameters: ctx — request context; req — read request with config; resp — read response for state and diagnostics.
// Returns: None (writes state on resp).
// Errors: Adds diagnostics on config read failure, engagement lookup errors ("Error Getting Engagements"), tag API errors ("Error Getting Tags"), parse errors ("Error Parsing Tags"), non-success status, engagement not found ("Engagement Not Found"), or state set failure.
func (d *DataTags) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataTagsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	tagsList, err := d.client.ListEngagementTags(ctx, engagementID)
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Tags", err.Error())
		return
	}

	for _, tag := range tagsList {
		data.Tags = append(data.Tags, DataTagsDataModel{
			ID:          types.Int64Value(tag.ID),
			Name:        types.StringValue(tag.Name),
			Description: types.StringValue(tag.Description),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
