// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataZoneOSLookup{}

type DataZoneOSLookup struct {
	client *client.Client
}

func NewDataZoneOSLookup() datasource.DataSource {
	return &DataZoneOSLookup{}
}

type DataZoneOSLookupImageModel struct {
	ZoneID  types.Int64                      `tfsdk:"zone_id"`
	Filters *DataZoneOSLookupFiltersModel    `tfsdk:"filters"`
	Images  []DataZoneOSLookupImageItemModel `tfsdk:"images"`
}

type DataZoneOSLookupFiltersModel struct {
	K8sVersion types.String `tfsdk:"k8s_version"`
}

type DataZoneOSLookupImageItemModel struct {
	ID        types.Int64  `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	OsType    types.String `tfsdk:"os_type"`
	OsMake    types.String `tfsdk:"os_make"`
	OsModel   types.String `tfsdk:"os_model"`
	OsVersion types.String `tfsdk:"os_version"`
}

func (d *DataZoneOSLookup) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_paas_zone_os_lookup"
}

func (d *DataZoneOSLookup) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists container OS images available for a PaaS zone.",
		MarkdownDescription: "Returns container OS images for a `zone_id` from the config service templates API (`type=Container`).\n\nUse `id` as `image_id` on `vayucloud_kubernetes_cluster`.",
		Attributes: map[string]schema.Attribute{
			"zone_id": schema.Int64Attribute{
				Description:         "Zone ID to look up images for.",
				MarkdownDescription: "Zone ID to look up images for.",
				Required:            true,
			},
			"filters": schema.SingleNestedAttribute{
				Description:         "Optional filters to narrow image results.",
				MarkdownDescription: "Optional filters to narrow image results.",
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"k8s_version": schema.StringAttribute{
						Description:         "Return only images whose template name includes this Kubernetes version (e.g. v1.34.2).",
						MarkdownDescription: "Return only images whose template name includes this Kubernetes version (e.g. `v1.34.2`).",
						Optional:            true,
					},
				},
			},
			"images": schema.ListNestedAttribute{
				Description:         "Container images for the zone.",
				MarkdownDescription: "Container images for the zone. Each element includes `id`, `name`, and OS metadata fields.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Description:         "Image ID.",
							MarkdownDescription: "Image ID.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							Description:         "Image name.",
							MarkdownDescription: "Image name.",
							Computed:            true,
						},
						"os_type": schema.StringAttribute{
							Description:         "Operating system type.",
							MarkdownDescription: "Operating system type.",
							Computed:            true,
						},
						"os_make": schema.StringAttribute{
							Description:         "OS vendor or make.",
							MarkdownDescription: "OS vendor or make.",
							Computed:            true,
						},
						"os_model": schema.StringAttribute{
							Description:         "OS model string.",
							MarkdownDescription: "OS model string.",
							Computed:            true,
						},
						"os_version": schema.StringAttribute{
							Description:         "OS version.",
							MarkdownDescription: "OS version.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *DataZoneOSLookup) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataZoneOSLookup) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataZoneOSLookupImageModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	path := fmt.Sprintf("vm-instances/%d/templates", data.ZoneID.ValueInt64())
	raw, err := d.client.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
		return
	}
	var templates client.ObjectResponse
	if err := json.Unmarshal(raw, &templates); err != nil {
		resp.Diagnostics.AddError("error in parsing images", err.Error())
		return
	}
	if templates.Status != "success" {
		resp.Diagnostics.AddError("error in getting templates", templates.Status)
		return
	}
	k8sVersionFilter := ""
	if data.Filters != nil && !data.Filters.K8sVersion.IsNull() && !data.Filters.K8sVersion.IsUnknown() {
		k8sVersionFilter = data.Filters.K8sVersion.ValueString()
	}

	for _, img := range templates.Data.Image {
		if k8sVersionFilter != "" && !imageMatchesK8sVersionFilter(img.ImageName, k8sVersionFilter) {
			continue
		}
		data.Images = append(data.Images, DataZoneOSLookupImageItemModel{
			ID:        types.Int64Value(img.Id),
			Name:      types.StringValue(img.ImageName),
			OsType:    types.StringValue(img.OsType),
			OsMake:    types.StringValue(img.OsMake),
			OsModel:   types.StringValue(img.OsModel),
			OsVersion: types.StringValue(strings.TrimSuffix(img.OsVersion, " LTS")),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func imageMatchesK8sVersionFilter(imageName, filterK8sVersion string) bool {
	filter := normalizeK8sVersionInput(filterK8sVersion)
	if filter == "" {
		return true
	}
	parsed := parseK8sVersionFromImageName(imageName)
	if parsed == "" {
		return false
	}
	return normalizeK8sVersionInput(parsed) == filter
}
