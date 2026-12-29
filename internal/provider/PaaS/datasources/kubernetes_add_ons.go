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
	_ datasource.DataSource              = &DataAddOns{}
	_ datasource.DataSourceWithConfigure = &DataAddOns{}
)

type DataAddOns struct {
	client *client.Client
}

type DataAddOnsModel struct {
	ZoneID     types.Int64           `tfsdk:"zone_id"`
	K8sVersion types.String          `tfsdk:"k8s_version"`
	AddOns     []DataAddOnsDataModel `tfsdk:"add_ons"`
}

type DataAddOnsDataModel struct {
	Name types.String `tfsdk:"name"`
}

func NewDataAddOns() datasource.DataSource {
	return &DataAddOns{}
}

func (d *DataAddOns) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_add_ons"
}

func (d *DataAddOns) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists Vayu Kubernetes Service (VKS) observability add-ons for a zone and Kubernetes version.",
		MarkdownDescription: "Returns observability add-ons available for VKS application clusters in a `zone_id` at a given `k8s_version`.\n\nUse returned names in managed-service configuration on `vayucloud_kubernetes_cluster`.",
		Attributes: map[string]schema.Attribute{
			"zone_id": common.DataSourceZoneIDRequired(),
			"k8s_version": schema.StringAttribute{
				Description:         "The Kubernetes version to list add-ons for.",
				MarkdownDescription: "The Kubernetes version to list add-ons for.",
				Required:            true,
			},
			"add_ons": schema.ListNestedAttribute{
				Description:         "The list of add-ons for the engagement.",
				MarkdownDescription: "The list of add-ons for the engagement.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description:         "The name of the add-on.",
							MarkdownDescription: "The name of the add-on.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *DataAddOns) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataAddOns) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataAddOnsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}

	path := fmt.Sprintf("paas/cluster/getIksMs/%d?version=%s&type=addon&clusterType=APP", data.ZoneID.ValueInt64(), data.K8sVersion.ValueString())
	raw, err := d.client.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
		return
	}
	var entity apiResponse
	if err := json.Unmarshal(raw, &entity); err != nil {
		resp.Diagnostics.AddError("Error Parsing Read Response", err.Error())
		return
	}
	for _, item := range entity.Data.Data {
		data.AddOns = append(data.AddOns, DataAddOnsDataModel{
			Name: types.StringValue(item.Name),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
