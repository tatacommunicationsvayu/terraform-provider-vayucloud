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

var _ datasource.DataSource = &DataJenkinsFlavors{}

func NewDataJenkinsFlavors() datasource.DataSource { return &DataJenkinsFlavors{} }

type DataJenkinsFlavors struct {
	client *client.Client
}

type DataJenkinsFlavorsModel struct {
	EndpointID types.Int64                 `tfsdk:"endpoint_id"`
	Flavors    []*DataFlavorsExtendedModel `tfsdk:"flavors"`
}

func (d *DataJenkinsFlavors) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jenkins_flavors"
}

func (d *DataJenkinsFlavors) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists supported Jenkins managed-service flavors for an engagement and data center.",
		MarkdownDescription: "Lists Jenkins flavors (compute, pricing, storage options) for the resolved engagement and `endpoint_id`.",
		Attributes: map[string]schema.Attribute{
			"endpoint_id": common.DataSourceEndpointIDRequired(),
			"flavors": extendedPaasFlavorListSchema(
				"Supported Jenkins flavors.",
				"Supported Jenkins flavors.",
			),
		},
	}
}

func (d *DataJenkinsFlavors) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataJenkinsFlavors) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataJenkinsFlavorsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	flavors, err := readMSPaasFlavors(ctx, d.client, engagementID, data.EndpointID.ValueInt64(), "jenkins", false)
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Flavors", err.Error())
		return
	}
	data.Flavors = flavors
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
