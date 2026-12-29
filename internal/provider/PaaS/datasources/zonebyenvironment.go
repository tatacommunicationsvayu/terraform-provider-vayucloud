// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var (
	_ datasource.DataSource              = &DataZoneByEnvironmentDataSource{}
	_ datasource.DataSourceWithConfigure = &DataZoneByEnvironmentDataSource{}
)

type DataZoneByEnvironmentModel struct {
	EnvironmentID types.Int64                      `tfsdk:"environment_id"`
	Zones         []DataZoneByEnvironmentZoneModel `tfsdk:"zones"`
}

type DataZoneByEnvironmentZoneModel struct {
	ZoneID   types.Int64  `tfsdk:"zone_id"`
	ZoneName types.String `tfsdk:"zone_name"`
}

type DataZoneByEnvironmentDataSource struct {
	client *client.Client
}

func NewDataZoneByEnvironmentDataSource() datasource.DataSource {
	return &DataZoneByEnvironmentDataSource{}
}

func (d *DataZoneByEnvironmentDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_paas_zone_by_environment"
}

func (d *DataZoneByEnvironmentDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists PaaS zones for an environment.",
		MarkdownDescription: "Returns zones (gateways) for a given `environment_id` from the portal security service zones API.\n\nUse `zone_id` on `vayucloud_kubernetes_cluster` and related VKS data sources.",
		Attributes: map[string]schema.Attribute{
			"environment_id": schema.Int64Attribute{
				Description:         common.AttrEnvironmentIDDesc,
				MarkdownDescription: common.AttrEnvironmentIDMD,
				Required:            true,
			},
			"zones": schema.ListNestedAttribute{
				Description:         "Zones in the environment.",
				MarkdownDescription: "Zones in the environment. Each element includes `zone_id` and `zone_name`.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"zone_id": schema.Int64Attribute{
							Description:         "Zone identifier.",
							MarkdownDescription: "Zone identifier.",
							Computed:            true,
						},
						"zone_name": schema.StringAttribute{
							Description:         "Zone name.",
							MarkdownDescription: "Zone name.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *DataZoneByEnvironmentDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataZoneByEnvironmentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataZoneByEnvironmentModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	path := fmt.Sprintf("network/zones-state/%d", data.EnvironmentID.ValueInt64())
	raw, err := d.client.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
		return
	}
	var entity client.ListResponse
	if err := json.Unmarshal(raw, &entity); err != nil {
		resp.Diagnostics.AddError("Error Parsing Read Response", err.Error())
		return
	}
	data.Zones = make([]DataZoneByEnvironmentZoneModel, 0, len(entity.Data))
	for _, zone := range entity.Data {
		data.Zones = append(data.Zones, DataZoneByEnvironmentZoneModel{
			ZoneID:   types.Int64Value(zone.ID),
			ZoneName: types.StringValue(zone.Name),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
