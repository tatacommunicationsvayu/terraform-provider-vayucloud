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

var _ datasource.DataSource = &DataKafkaFlavors{}

func NewDataKafkaFlavors() datasource.DataSource { return &DataKafkaFlavors{} }

type DataKafkaFlavors struct {
	client *client.Client
}

type DataKafkaFlavorsModel struct {
	Flavors []*DataFlavorsNameOnlyModel `tfsdk:"flavors"`
}

func (d *DataKafkaFlavors) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kafka_flavors"
}

func (d *DataKafkaFlavors) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists supported Kafka managed-service flavors for an engagement.",
		MarkdownDescription: "Lists supported Kafka flavors for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"flavors": nameOnlyFlavorsListSchema("Supported Kafka flavors.", "Supported Kafka flavors."),
		},
	}
}

func (d *DataKafkaFlavors) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataKafkaFlavors) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataKafkaFlavorsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	flavors, err := readLegacyPaasFlavors(ctx, d.client, engagementID, "kafka", 0)
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Flavors", err.Error())
		return
	}
	data.Flavors = flavors
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
