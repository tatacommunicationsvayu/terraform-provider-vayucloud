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

var _ datasource.DataSource = &DataGitlabVersions{}

func NewDataGitlabVersions() datasource.DataSource { return &DataGitlabVersions{} }

type DataGitlabVersions struct {
	client *client.Client
}

type DataGitlabVersionsModel struct {
	Versions []*DataVersionsDataModel `tfsdk:"versions"`
}

func (d *DataGitlabVersions) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_gitlab_versions"
}

func (d *DataGitlabVersions) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists supported GitLab versions from PaaS cluster templates.",
		MarkdownDescription: "Returns GitLab version names from the cluster template form control.",
		Attributes: map[string]schema.Attribute{
			"versions": paasVersionsListSchema("Supported GitLab versions.", "Supported GitLab versions."),
		},
	}
}

func (d *DataGitlabVersions) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataGitlabVersions) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataGitlabVersionsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	versions, err := readPaasVersionsForService(ctx, d.client, paasVersionServiceSpecs["GitlabVersions"])
	if err != nil {
		resp.Diagnostics.AddError("Error Getting Versions", err.Error())
		return
	}
	data.Versions = versions
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
