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

var _ datasource.DataSource = &DataMySQLVersions{}

func NewDataMySQLVersions() datasource.DataSource { return &DataMySQLVersions{} }

type DataMySQLVersions struct {
	client *client.Client
}

type DataMySQLVersionsModel struct {
	Versions []*DataVersionsDataModel `tfsdk:"versions"`
}

func (d *DataMySQLVersions) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mysql_versions"
}

func (d *DataMySQLVersions) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists supported MySQL versions from PaaS cluster templates.",
		MarkdownDescription: "Returns MySQL version names from the cluster template form control.",
		Attributes: map[string]schema.Attribute{
			"versions": paasVersionsListSchema("Supported MySQL versions.", "Supported MySQL versions."),
		},
	}
}

func (d *DataMySQLVersions) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataMySQLVersions) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataMySQLVersionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	versions, err := readPaasVersionsForService(ctx, d.client, paasVersionServiceSpecs["mysqlVersions"])
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Versions", err.Error())
		return
	}
	data.Versions = versions
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
