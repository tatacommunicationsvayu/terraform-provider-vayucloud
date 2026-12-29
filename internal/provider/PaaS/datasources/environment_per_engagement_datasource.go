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

var _ datasource.DataSource = &DataEnvironmentPerEngagement{}

func NewDataEnvironmentPerEngagement() datasource.DataSource {
	return &DataEnvironmentPerEngagement{}
}

type DataEnvironmentPerEngagement struct {
	client *client.Client
}

type DataEnvironmentPerEngagementModel struct {
	Filters       *client.BusinessUnitFilters             `tfsdk:"filters"`
	BusinessUnits []DataEnvironmentPerEngagementDataModel `tfsdk:"environments"`
}

type DataEnvironmentPerEngagementDataModel struct {
	ID           types.Int64             `tfsdk:"id"`
	BusinessUnit types.String            `tfsdk:"business_unit"`
	Environments []DataEnvironmentDetail `tfsdk:"environments"`
}

type DataEnvironmentDetail struct {
	ID   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func (d *DataEnvironmentPerEngagement) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_environments_per_engagement"
}

func (d *DataEnvironmentPerEngagement) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists environments per engagement.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceBusinessUnitFiltersBlock(),
			"environments": schema.ListNestedAttribute{
				Description: "Environments per engagement.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Computed:            true,
							Description:         "ID of the business unit.",
							MarkdownDescription: "ID of the business unit.",
						},
						"business_unit": schema.StringAttribute{
							Computed:            true,
							Description:         "Name of the business unit.",
							MarkdownDescription: "Name of the business unit.",
						},
						"environments": schema.ListNestedAttribute{
							Description: "Environments per business unit.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"id": common.DataSourceEnvironmentIDComputed(),
									"name": schema.StringAttribute{
										Computed:            true,
										Description:         "Name of the environment.",
										MarkdownDescription: "Name of the environment.",
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *DataEnvironmentPerEngagement) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataEnvironmentPerEngagement) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataEnvironmentPerEngagementModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	var endpointFilters *client.EndpointListFilters
	if data.Filters != nil {
		endpointFilters = &data.Filters.EndpointListFilters
	}
	endpointIDs, err := common.ResolveListEndpointIDs(ctx, d.client, engagementID, endpointFilters)
	if err != nil {
		resp.Diagnostics.AddError("Error Resolving Endpoints", err.Error())
		return
	}
	businessUnitIDs, err := common.ResolveListBusinessUnitIDs(ctx, d.client, endpointIDs, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Resolving Business Units", err.Error())
		return
	}
	for _, buID := range businessUnitIDs {
		environments, err := d.client.ListEnvironmentsByBusinessUnit(ctx, buID.ID)
		if err != nil {
			tflog.Error(ctx, "Error listing environments", map[string]any{"error": err.Error()})
			continue
		}
		envDetails := make([]DataEnvironmentDetail, 0, len(environments))
		for _, env := range environments {
			envDetails = append(envDetails, DataEnvironmentDetail{
				ID:   types.Int64Value(env.ID),
				Name: types.StringValue(env.Environment),
			})
		}
		data.BusinessUnits = append(data.BusinessUnits, DataEnvironmentPerEngagementDataModel{
			ID:           types.Int64Value(buID.ID),
			BusinessUnit: types.StringValue(buID.BusinessUnit),
			Environments: envDetails,
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
