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

var _ datasource.DataSource = &DataVKSK8sVersions{}

// NewDataVKSK8sVersions constructs the VKS Kubernetes versions data source.
func NewDataVKSK8sVersions() datasource.DataSource {
	return &DataVKSK8sVersions{}
}

// DataVKSK8sVersions lists eligible Kubernetes versions for VKS worker nodes at an endpoint.
type DataVKSK8sVersions struct {
	client *client.Client
}

// DataVKSK8sVersionsModel holds Terraform state for the data source.
type DataVKSK8sVersionsModel struct {
	EndpointID  types.Int64    `tfsdk:"endpoint_id"`
	K8sVersions []types.String `tfsdk:"k8s_versions"`
}

func (d *DataVKSK8sVersions) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_versions"
}

func (d *DataVKSK8sVersions) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Eligible Kubernetes versions for VKS worker nodes at a data center (endpoint).",
		MarkdownDescription: "Eligible Kubernetes versions for VKS worker nodes at a data center (endpoint), derived from engagement templates with VKS filtering rules (latest six versions).",
		Attributes: map[string]schema.Attribute{
			"endpoint_id": common.DataSourceEndpointIDRequired(),
			"k8s_versions": schema.ListAttribute{
				Description:         "Kubernetes versions available for the endpoint (e.g. v1.34.6), newest first, at most six.",
				MarkdownDescription: "Kubernetes versions available for the endpoint (e.g. `v1.34.6`), newest first, at most six.",
				ElementType:         types.StringType,
				Computed:            true,
			},
		},
	}
}

func (d *DataVKSK8sVersions) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataVKSK8sVersions) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataVKSK8sVersionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}

	images, err := d.client.GetVKSEnabledTemplateImages(ctx, engagementID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading VKS Templates", err.Error())
		return
	}

	versions := FilterK8sVersions(images, data.EndpointID.ValueInt64())
	data.K8sVersions = make([]types.String, 0, len(versions))
	for _, v := range versions {
		data.K8sVersions = append(data.K8sVersions, types.StringValue(v))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
