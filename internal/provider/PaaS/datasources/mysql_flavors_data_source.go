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

const mysqlFlavorsAPIServiceType = "IKSMySql"

var _ datasource.DataSource = &DataMySQLFlavors{}

func NewDataMySQLFlavors() datasource.DataSource { return &DataMySQLFlavors{} }

type DataMySQLFlavors struct {
	client *client.Client
}

type DataMySQLFlavorsModel struct {
	EndpointID types.Int64                 `tfsdk:"endpoint_id"`
	Flavors    []*DataFlavorsNameOnlyModel `tfsdk:"flavors"`
}

func (d *DataMySQLFlavors) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mysql_flavors"
}

func (d *DataMySQLFlavors) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists supported MySQL managed-service flavors for an engagement.",
		MarkdownDescription: "Lists supported MySQL flavors from `getFlavorsForMsService` for the resolved engagement. Optional `endpoint_id` is sent as `endpointId` when set.",
		Attributes: map[string]schema.Attribute{
			"endpoint_id": schema.Int64Attribute{
				Description: "Optional portal endpoint ID sent as endpointId in the flavor request.",
				Optional:    true,
			},
			"flavors": nameOnlyFlavorsListSchema("Supported MySQL flavors.", "Supported MySQL flavors."),
		},
	}
}

func (d *DataMySQLFlavors) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataMySQLFlavors) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataMySQLFlavorsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	var endpointID int64
	if !data.EndpointID.IsNull() && !data.EndpointID.IsUnknown() {
		endpointID = data.EndpointID.ValueInt64()
	}
	flavors, err := readLegacyPaasFlavors(ctx, d.client, engagementID, mysqlFlavorsAPIServiceType, endpointID)
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Flavors", err.Error())
		return
	}
	data.Flavors = flavors
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
