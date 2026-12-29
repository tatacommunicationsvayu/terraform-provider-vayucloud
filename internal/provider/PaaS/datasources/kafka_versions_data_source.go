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

var _ datasource.DataSource = &DataKafkaVersions{}

func NewDataKafkaVersions() datasource.DataSource { return &DataKafkaVersions{} }

type DataKafkaVersions struct {
	client *client.Client
}

type DataKafkaVersionsModel struct {
	Versions []*DataVersionsDataModel `tfsdk:"versions"`
}

func (d *DataKafkaVersions) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kafka_versions"
}

func (d *DataKafkaVersions) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists supported Kafka versions from PaaS cluster templates.",
		MarkdownDescription: "Returns Kafka version names from the cluster template form control.",
		Attributes: map[string]schema.Attribute{
			"versions": paasVersionsListSchema("Supported Kafka versions.", "Supported Kafka versions."),
		},
	}
}

func (d *DataKafkaVersions) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataKafkaVersions) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataKafkaVersionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	versions, err := readPaasVersionsForService(ctx, d.client, paasVersionServiceSpecs["kafkaVersions"])
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Versions", err.Error())
		return
	}
	data.Versions = versions
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
