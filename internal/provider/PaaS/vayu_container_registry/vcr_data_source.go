// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package vayucontainerregistry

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

var _ datasource.DataSource = &DataVayuContainerRegistry{}

func NewDataVayuContainerRegistry() datasource.DataSource {
	return &DataVayuContainerRegistry{}
}

type DataVayuContainerRegistry struct {
	client *client.Client
}

type DataVayuContainerRegistryModel struct {
	Filters                   *client.EndpointListFilters    `tfsdk:"filters"`
	VayuContainerRegistryData []DataVayuContainerRegistryRow `tfsdk:"vayu_container_registry_data"`
}

type DataVayuContainerRegistryRow struct {
	ID            types.String                      `tfsdk:"id"`
	Name          types.String                      `tfsdk:"name"`
	Region        types.String                      `tfsdk:"region"`
	Status        types.String                      `tfsdk:"status"`
	IngressVIP    types.String                      `tfsdk:"ingress_vip"`
	LastApplyTime types.String                      `tfsdk:"last_apply_time"`
	StorageQuota  types.String                      `tfsdk:"storage_quota"`
	Reason        types.String                      `tfsdk:"reason"`
	Memberships   []DataVayuContainerRegistryMember `tfsdk:"memberships"`
}

type DataVayuContainerRegistryMember struct {
	Name types.String `tfsdk:"name"`
	Role types.String `tfsdk:"role"`
	Type types.String `tfsdk:"type"`
}

type vcrListAPIResponse struct {
	Data         map[string][]vcrHarborProjectAPI `json:"data"`
	Message      string                           `json:"message"`
	ResponseCode int                              `json:"responseCode"`
	Status       string                           `json:"status"`
}

type vcrHarborProjectAPI struct {
	CiMasterID json.RawMessage      `json:"cimasterid"`
	Metadata   vcrHarborMetadataAPI `json:"metadata"`
	Spec       vcrHarborSpecAPI     `json:"spec"`
	Status     vcrHarborStatusAPI   `json:"status"`
}

type vcrHarborMetadataAPI struct {
	Name string `json:"name"`
}

type vcrHarborSpecAPI struct {
	StorageQuota string                   `json:"storageQuota"`
	Memberships  []vcrHarborMembershipAPI `json:"memberships"`
}

type vcrHarborStatusAPI struct {
	Status        string                   `json:"status"`
	Reason        string                   `json:"reason"`
	IngressVIP    string                   `json:"ingressVIP"`
	LastApplyTime string                   `json:"lastApplyTime"`
	Memberships   []vcrHarborMembershipAPI `json:"memberships"`
}

type vcrHarborMembershipAPI struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (d *DataVayuContainerRegistry) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vayu_container_registry"
}

func (d *DataVayuContainerRegistry) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists shared Vayu Container Registry (Harbor) projects for a PaaS engagement.",
		MarkdownDescription: "Lists shared **Vayu Container Registry** (Harbor) projects via `POST listVayuContainerRegistryEp/{engagementId}`. Optional `filters.endpoint_ids` narrow results; otherwise all engagement endpoints are queried.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceEndpointFiltersBlock(),
			"vayu_container_registry_data": schema.ListNestedAttribute{
				Description:         "Harbor projects returned for the engagement and endpoint filter.",
				MarkdownDescription: "Harbor projects returned for the engagement and endpoint filter.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": common.DataSourceComputedID(common.AttrResourceIDDesc("VCR project")),
						"name": schema.StringAttribute{
							Description: "Harbor project name.", Computed: true,
						},
						"region": schema.StringAttribute{
							Description: "Portal region / data center label from the list response map key.", Computed: true,
						},
						"status": schema.StringAttribute{
							Description: "Project status from status.status (for example Success or Fail).", Computed: true,
						},
						"ingress_vip": schema.StringAttribute{
							Description: "Ingress VIP from status.ingressVIP when present.", Computed: true,
						},
						"last_apply_time": schema.StringAttribute{
							Description: "Last apply timestamp from status.lastApplyTime.", Computed: true,
						},
						"storage_quota": schema.StringAttribute{
							Description: "Storage quota from spec.storageQuota (for example 3Gi).", Computed: true,
						},
						"reason": schema.StringAttribute{
							Description: "Status reason from status.reason.", Computed: true,
						},
						"memberships": schema.ListNestedAttribute{
							Description: "Membership entries from status.memberships when present, otherwise spec.memberships.",
							Computed:    true,
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"name": schema.StringAttribute{Computed: true},
									"role": schema.StringAttribute{Computed: true},
									"type": schema.StringAttribute{Computed: true},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *DataVayuContainerRegistry) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataVayuContainerRegistry) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataVayuContainerRegistryModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}

	endpointIDs, err := common.ResolveListEndpointIDs(ctx, d.client, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Resolving Endpoints", err.Error())
		return
	}

	path := fmt.Sprintf("%s%d", common.PathListVayuContainerRegistryEpPrefix, engagementID)
	body := map[string]any{
		"serviceType": "vcr",
		"endpoints":   endpointIDs,
	}
	raw, err := d.client.DoRequest(ctx, http.MethodPost, path, body)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Vayu Container Registry List", err.Error())
		return
	}

	var apiResp vcrListAPIResponse
	if err := json.Unmarshal(raw, &apiResp); err != nil {
		resp.Diagnostics.AddError("Error Parsing Vayu Container Registry List", err.Error())
		return
	}
	if strings.ToLower(strings.TrimSpace(apiResp.Status)) != "success" {
		resp.Diagnostics.AddError(
			"Error Reading Vayu Container Registry List",
			fmt.Sprintf("API status %q responseCode %d: %s", apiResp.Status, apiResp.ResponseCode, apiResp.Message),
		)
		return
	}

	rows := make([]DataVayuContainerRegistryRow, 0)
	for region, projects := range apiResp.Data {
		for i := range projects {
			rows = append(rows, mapVCRListRow(region, &projects[i]))
		}
	}
	data.VayuContainerRegistryData = rows
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func mapVCRListRow(region string, p *vcrHarborProjectAPI) DataVayuContainerRegistryRow {
	return DataVayuContainerRegistryRow{
		ID:            common.CIMasterIDStringFromJSON(p.CiMasterID),
		Name:          types.StringValue(strings.TrimSpace(p.Metadata.Name)),
		Region:        types.StringValue(region),
		Status:        types.StringValue(strings.TrimSpace(p.Status.Status)),
		IngressVIP:    common.ComputedStringFromAPI(strings.TrimSpace(p.Status.IngressVIP)),
		LastApplyTime: common.ComputedStringFromAPI(strings.TrimSpace(p.Status.LastApplyTime)),
		StorageQuota:  common.ComputedStringFromAPI(strings.TrimSpace(p.Spec.StorageQuota)),
		Reason:        common.ComputedStringFromAPI(strings.TrimSpace(p.Status.Reason)),
		Memberships:   membershipsFromHarborProject(p),
	}
}

func membershipsFromHarborProject(p *vcrHarborProjectAPI) []DataVayuContainerRegistryMember {
	source := p.Status.Memberships
	if len(source) == 0 {
		source = p.Spec.Memberships
	}
	if len(source) == 0 {
		return []DataVayuContainerRegistryMember{}
	}
	out := make([]DataVayuContainerRegistryMember, 0, len(source))
	for _, m := range source {
		out = append(out, DataVayuContainerRegistryMember{
			Name: types.StringValue(m.Name),
			Role: common.ComputedStringFromAPI(m.Role),
			Type: common.ComputedStringFromAPI(m.Type),
		})
	}
	return out
}
