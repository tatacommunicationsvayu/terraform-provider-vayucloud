// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kubernetes_cluster

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataKubernetesCluster{}

// DataKubernetesClusterModel holds Terraform state for the Kubernetes cluster data source.
//
// Purpose: Map practitioner input and computed Kubernetes cluster list to Go types.
// Description: Contains engagement_name, optional filters (including zones), and the computed kubernetes_data nested list.
// Parameters: None (populated during Read).
// Returns: N/A (struct type).
type DataKubernetesClusterModel struct {
	Filters        *client.KubernetesClusterFilters `tfsdk:"filters"`
	KubernetesData []DataKubernetesDataModel        `tfsdk:"kubernetes_data"`
}

// DataKubernetesDataModel represents one VKS cluster in the computed list.
//
// Purpose: Map a single Kubernetes cluster entry to Terraform state.
// Description: Stores cluster name, location, version, node count, backup, status, and cluster type fields.
// Parameters: None (fields set during Read).
// Returns: N/A (struct type).
type DataKubernetesDataModel struct {
	ID                types.String `tfsdk:"id"`
	Cluster           types.String `tfsdk:"cluster"`
	Location          types.String `tfsdk:"location"`
	KubernetesVersion types.String `tfsdk:"kubernetes_version"`
	CreateTime        types.String `tfsdk:"create_time"`
	NodeCount         types.String `tfsdk:"node_count"`
	Backup            types.String `tfsdk:"backup"`
	ClusterType       types.String `tfsdk:"cluster_type"`
	Status            types.String `tfsdk:"status"`
}

// DataKubernetesCluster implements the vayucloud_kubernetes_cluster data source.
//
// Purpose: List Vayu Kubernetes Service (VKS) clusters for a PaaS engagement.
// Description: Holds the configured API client used during Read to query the cluster list SSE stream endpoint.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataKubernetesCluster struct {
	client *client.Client
}

// NewDataKubernetesCluster constructs the Kubernetes cluster Terraform data source.
//
// Purpose: Register the kubernetes_cluster data source with the Terraform provider framework.
// Description: Returns a new DataKubernetesCluster instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataKubernetesCluster.
func NewDataKubernetesCluster() datasource.DataSource {
	return &DataKubernetesCluster{}
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_kubernetes_cluster.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_kubernetes_cluster" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataKubernetesCluster) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_cluster"
}

// Schema defines the Terraform schema for the Kubernetes cluster data source.
//
// Purpose: Declare required engagement_name, optional filters (with zones), and computed kubernetes_data attributes.
// Description: Builds a schema with nested cluster attributes including version, node count, backup, status, and cluster type.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataKubernetesCluster) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists Vayu Kubernetes Service (VKS) clusters for a PaaS engagement. Optional filters narrow results by business unit, endpoint, environment, or zone.",
		MarkdownDescription: "Lists Vayu Kubernetes Service (VKS) clusters for a PaaS engagement. Optional filters narrow results by business unit, endpoint, environment, or zone.\n\nReturns VKS clusters for the resolved engagement via the cluster list SSE stream API.",
		Attributes: map[string]schema.Attribute{
			"filters": schema.SingleNestedAttribute{
				Description:         common.AttrFiltersDesc,
				MarkdownDescription: common.AttrFiltersMD,
				Optional:            true,
				Attributes: map[string]schema.Attribute{
					"endpoint_ids": schema.ListAttribute{
						Description:         common.AttrEndpointIDFilterDesc,
						MarkdownDescription: common.AttrEndpointIDFilterMD,
						Optional:            true,
						ElementType:         types.Int64Type,
					},
					"business_unit_ids": schema.ListAttribute{
						Description:         "Filter results by business unit ID.",
						MarkdownDescription: "Filter results by business unit ID.",
						Optional:            true,
						ElementType:         types.Int64Type,
					},
					"environment_ids": schema.ListAttribute{
						Description:         common.AttrEnvironmentDesc,
						MarkdownDescription: common.AttrEnvironmentMD,
						Optional:            true,
						ElementType:         types.Int64Type,
					},
					"zone_ids": schema.ListAttribute{
						Description:         "Filter results by PaaS zone ID.",
						MarkdownDescription: "Filter results by PaaS zone ID.",
						Optional:            true,
						ElementType:         types.Int64Type,
					},
				},
			},
			"kubernetes_data": schema.ListNestedAttribute{
				Description:         "Kubernetes clusters matching the engagement and filters.",
				MarkdownDescription: "Kubernetes clusters matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description:         "Cluster CI master ID.",
							MarkdownDescription: "Cluster CI master ID (`ciMasterId` from the platform).",
							Computed:            true,
						},
						"cluster": schema.StringAttribute{
							Description:         "Cluster name.",
							MarkdownDescription: "Cluster name.",
							Computed:            true,
						},
						"location": schema.StringAttribute{
							Description:         "Data center display name or endpoint label.",
							MarkdownDescription: "Data center display name / endpoint label.",
							Computed:            true,
						},
						"kubernetes_version": schema.StringAttribute{
							Description:         "Kubernetes version.",
							MarkdownDescription: "Kubernetes version.",
							Computed:            true,
						},
						"create_time": schema.StringAttribute{
							Description:         "Cluster creation timestamp from the platform.",
							MarkdownDescription: "Cluster creation timestamp from the platform.",
							Computed:            true,
						},
						"node_count": schema.StringAttribute{
							Description:         "Node count.",
							MarkdownDescription: "Node count.",
							Computed:            true,
						},
						"backup": schema.StringAttribute{
							Description:         "Whether IKS backup is enabled.",
							MarkdownDescription: "Whether IKS backup is enabled.",
							Computed:            true,
						},
						"status": common.DataSourceAPIStatus(),
						"cluster_type": schema.StringAttribute{
							Description:         "Cluster type label (Management for MGMT, Application for APP, or raw API value).",
							MarkdownDescription: "Cluster type label (`Management` for `MGMT`, `Application` for `APP`, or the raw API value).",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

// Configure attaches the provider API client to the data source.
//
// Purpose: Supply the shared Vayu Cloud client for API calls during Read.
// Description: Extracts *client.Client from req.ProviderData when present and stores it on the receiver.
// Parameters: ctx — request context; req — configure request with provider data; resp — configure response for diagnostics.
// Returns: None (sets d.client on success).
// Errors: Adds a diagnostic error if ProviderData is not *client.Client.
func (d *DataKubernetesCluster) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read fetches VKS clusters and writes Terraform state.
//
// Purpose: Populate the computed kubernetes_data list for the requested engagement and optional filters.
// Description: Resolves endpoints and filter IDs, posts to the cluster list SSE stream, parses results, and sets state.
// Parameters: ctx — request context; req — read request with config; resp — read response for state and diagnostics.
// Returns: None (writes state on resp).
// Errors: Adds diagnostics on config read failure, missing filter combinations, engagement lookup failure, ID resolution failure, stream request/parse errors, or state set failure.
func (d *DataKubernetesCluster) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataKubernetesClusterModel
	var businessUnits, environments, endpointIDs, zones []int64
	var body = map[string]any{}
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}

	hasFilters := data.Filters != nil
	if hasFilters {
		businessUnits = client.FrameworkIntListToSlice(data.Filters.BusinessUnitIDs.Elements())
		environments = client.FrameworkIntListToSlice(data.Filters.EnvironmentIDs.Elements())
		endpointIDs = client.FrameworkIntListToSlice(data.Filters.EndpointIDs.Elements())
		zones = client.FrameworkIntListToSlice(data.Filters.ZoneIDs.Elements())

		if len(zones) > 0 {
			body["zones"] = zones
		} else if len(environments) > 0 {
			body["environments"] = environments
		} else if len(businessUnits) > 0 {
			body["businessUnits"] = businessUnits
		}
	}
	endpoints, err := d.client.GetEndpointsByEngagement(ctx, engagementID)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Getting Endpoints by Engagement",
			err.Error(),
		)
		return
	}
	arr := make([]int64, 0, len(endpoints))
	hasEndpointFilter := len(endpointIDs) > 0
	for _, endpoint := range endpoints {
		if hasEndpointFilter && !slices.Contains(endpointIDs, endpoint.EndpointId) {
			continue
		}
		arr = append(arr, endpoint.EndpointId)
	}
	body["endpoints"] = arr
	path := fmt.Sprintf("paas/%d/clusterlist/stream", engagementID)
	raw, err := common.PostPAASStream(ctx, d.client, path, body)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Kubernetes Cluster List", err.Error())
		return
	}

	endpointPayloads, err := ParseClusterListStreamSSE(raw)
	if err != nil {
		resp.Diagnostics.AddError("Error Parsing Cluster List Stream", err.Error())
		return
	}

	for _, ep := range endpointPayloads {
		for _, c := range ep.Clusters {
			if c.Type == "MGMT" {
				continue
			}
			data.KubernetesData = append(data.KubernetesData, DataKubernetesDataModel{
				Cluster:           types.StringValue(c.ClusterName),
				Location:          types.StringValue(c.DisplayNameEndpoint),
				KubernetesVersion: types.StringValue(c.KubernetesVersion),
				CreateTime:        types.StringValue(c.CreatedTime),
				NodeCount:         types.StringValue(c.NodesCount),
				Backup:            types.StringValue(c.IsIksBackupEnabled),
				Status:            types.StringValue(c.Status),
				ID:                types.StringValue(strconv.FormatInt(c.CiMasterId, 10)),
				ClusterType:       types.StringValue(getClusterType(c.Type)),
			})
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// getClusterType maps API cluster type codes to display labels.
//
// Purpose: Normalize cluster type values from the API into practitioner-friendly strings.
// Description: Translates "MGMT" to "Management" and "APP" to "Application"; returns the original value for unknown types.
// Parameters: clusterType — raw cluster type string from the API response.
// Returns: A display-friendly cluster type label.
func getClusterType(clusterType string) string {
	switch clusterType {
	case "APP":
		return "Application"
	default:
		return clusterType
	}
}
