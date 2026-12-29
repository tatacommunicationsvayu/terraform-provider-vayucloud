// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataPostgresFlavors{}

func NewDataPostgresFlavors() datasource.DataSource { return &DataPostgresFlavors{} }

type DataPostgresFlavors struct {
	client *client.Client
}

type DataPostgresFlavorsModel struct {
	Flavors []*DataFlavorsNameOnlyModel `tfsdk:"flavors"`
}

func (d *DataPostgresFlavors) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_postgres_flavors"
}

func (d *DataPostgresFlavors) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists supported Postgres managed-service flavors for an engagement.",
		MarkdownDescription: "Lists supported Postgres flavors from `getFlavorsForMsService` for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"flavors": nameOnlyFlavorsListSchema("Supported Postgres flavors.", "Supported Postgres flavors."),
		},
	}
}

func (d *DataPostgresFlavors) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataPostgresFlavors) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataPostgresFlavorsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	flavors, err := readLegacyPaasFlavors(ctx, d.client, engagementID, "Psqld", 0)
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Flavors", err.Error())
		return
	}
	data.Flavors = flavors
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
