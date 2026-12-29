// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataBusinessUnitPerEngagement{}

func NewDataBusinessUnitPerEngagement() datasource.DataSource {
	return &DataBusinessUnitPerEngagement{}
}

type DataBusinessUnitPerEngagement struct {
	client *client.Client
}

type DataBusinessUnitPerEngagementModel struct {
	Filters       *client.EndpointListFilters              `tfsdk:"filters"`
	BusinessUnits []DataBusinessUnitPerEngagementDataModel `tfsdk:"business_units"`
}

type DataBusinessUnitPerEngagementDataModel struct {
	ID         types.Int64  `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	EndpointID types.Int64  `tfsdk:"endpoint_id"`
}

func (d *DataBusinessUnitPerEngagement) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_business_unit_per_engagement"
}

func (d *DataBusinessUnitPerEngagement) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists business units per engagement.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceEndpointFiltersBlock(),
			"business_units": schema.ListNestedAttribute{
				Description: "Business units per engagement.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": common.DataSourceBusinessUnitIDComputed(),
						"name": schema.StringAttribute{
							Computed:            true,
							Description:         common.AttrBusinessUnitDesc,
							MarkdownDescription: common.AttrBusinessUnitMD,
						},
						"endpoint_id": common.DataSourceEndpointIDComputed(),
					},
				},
			},
		},
	}
}

func (d *DataBusinessUnitPerEngagement) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataBusinessUnitPerEngagement) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataBusinessUnitPerEngagementModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	endpointIDs, err := common.ResolveListEndpointIDs(ctx, d.client, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Resolving Endpoints", err.Error())
		return
	}
	for _, endpointID := range endpointIDs {
		firewalls, err := d.client.ListFirewallsByEngagementEndpoint(ctx, engagementID, endpointID)
		if err != nil {
			tflog.Error(ctx, "Error listing firewalls", map[string]any{"error": err.Error()})
			continue
		}
		for _, fw := range firewalls {
			businessUnits, err := d.client.ListBusinessUnitsByFirewall(ctx, fw.ID)
			if err != nil {
				resp.Diagnostics.AddError("Error listing business units", err.Error())
				return
			}
			for _, bu := range businessUnits {
				data.BusinessUnits = append(data.BusinessUnits, DataBusinessUnitPerEngagementDataModel{
					ID:         types.Int64Value(bu.ID),
					Name:       types.StringValue(bu.BusinessUnit),
					EndpointID: types.Int64Value(endpointID),
				})
			}
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
