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

type apiResponse struct {
	Data struct {
		Data []client.ResponseData `json:"data"`
	} `json:"data"`
	Status string `json:"status"`
}

var _ datasource.DataSource = &DataCNI{}

type DataCNI struct {
	client *client.Client
}

type DataCNIModel struct {
	EndpointID types.Int64        `tfsdk:"endpoint_id"`
	K8sVersion types.String       `tfsdk:"k8s_version"`
	CNIList    []DataCNIDataModel `tfsdk:"cni_data"`
}

type DataCNIDataModel struct {
	CNIName types.String `tfsdk:"cni_name"`
}

func NewDataCNI() datasource.DataSource {
	return &DataCNI{}
}

func (d *DataCNI) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_cni"
}

func (d *DataCNI) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists Vayu Kubernetes Service (VKS) CNI drivers for an endpoint and Kubernetes version.",
		MarkdownDescription: "Returns supported CNI drivers for VKS application clusters at a given `endpoint_id` and `k8s_version`.",
		Attributes: map[string]schema.Attribute{
			"endpoint_id": common.DataSourceEndpointIDRequired(),
			"k8s_version": schema.StringAttribute{
				Description:         "The Kubernetes version to list CNIs for.",
				MarkdownDescription: "The Kubernetes version to list CNIs for.",
				Required:            true,
			},
			"cni_data": schema.ListNestedAttribute{
				Description:         "The list of CNIs for the endpoint and Kubernetes version (e.g., 'calico', 'flannel', 'cilium').",
				MarkdownDescription: "The list of CNIs for the endpoint and Kubernetes version (e.g., 'calico', 'flannel', 'cilium').",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"cni_name": schema.StringAttribute{
							Description:         "The name of the CNI (e.g., 'calico', 'flannel', 'cilium').",
							MarkdownDescription: "The name of the CNI (e.g., 'calico', 'flannel', 'cilium').",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *DataCNI) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataCNI) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataCNIModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}

	path := fmt.Sprintf("paas/cluster/getIksMsWithEndpoint/%d?version=%s&type=network&clusterType=APP", data.EndpointID.ValueInt64(), data.K8sVersion.ValueString())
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
		data.CNIList = append(data.CNIList, DataCNIDataModel{
			CNIName: types.StringValue(item.Name),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
