// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package opensearch

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataOpenSearch{}

func NewDataOpenSearch() datasource.DataSource {
	return &DataOpenSearch{}
}

type DataOpenSearch struct {
	client *client.Client
}

type opensearchListAPIEntity struct {
	ResourceOpenSearchAPIEntity
	EngagementName string `json:"engagementName"`
}

type DataOpenSearchModel struct {
	Filters        *client.ManagedServiceFilters `tfsdk:"filters"`
	OpenSearchData []DataOpenSearchDataModel     `tfsdk:"opensearch_data"`
}

type DataOpenSearchDataModel struct {
	ID                types.String `tfsdk:"id"`
	AuditID           types.String `tfsdk:"audit_id"`
	EngagementName    types.String `tfsdk:"engagement_name"`
	BusinessUnitID    types.Int64  `tfsdk:"business_unit_id"`
	EnvironmentID     types.Int64  `tfsdk:"environment_id"`
	InstanceName      types.String `tfsdk:"instance_name"`
	OpenSearchVersion types.String `tfsdk:"opensearch_version"`
	InstanceFlavor    types.String `tfsdk:"instance_flavor"`
	StorageCapacity   types.Int64  `tfsdk:"storage_capacity"`
	Replicas          types.Int64  `tfsdk:"replicas"`
	IngressURL        types.String `tfsdk:"ingress_url"`
	Ports             types.List   `tfsdk:"ports"`
}

func (d *DataOpenSearch) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_opensearch"
}

func (d *DataOpenSearch) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists managed OpenSearch (IKSOpenSearch) services for a PaaS engagement.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"opensearch_data": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":                 common.DataSourceComputedID(common.AttrResourceIDDesc("OpenSearch instance")),
						"audit_id":           common.DataSourceAuditIDComputed(),
						"instance_name":      schema.StringAttribute{Computed: true, Description: common.AttrInstanceNameDesc},
						"opensearch_version": schema.StringAttribute{Computed: true, Description: common.AttrVersionDesc},
						"instance_flavor":    schema.StringAttribute{Computed: true, Description: common.AttrInstanceFlavorDesc},
						"storage_capacity":   schema.Int64Attribute{Computed: true, Description: common.AttrStorageCapacityDesc},
						"replicas":           schema.Int64Attribute{Computed: true, Description: common.AttrReplicasDesc},
						"ingress_url":        common.DataSourceIngressURL(),
						"ports":              common.DataSourceServicePorts(),
					}),
				},
			},
		},
	}
}

func (d *DataOpenSearch) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataOpenSearch) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataOpenSearchModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := common.ValidateManagedServiceFilters(data.Filters); err != nil {
		resp.Diagnostics.AddError("Invalid filters", err.Error())
		return
	}
	items, err := common.ListEngagementManagedServices[opensearchListAPIEntity](ctx, d.client, opensearchServiceType, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading OpenSearch Data Source", err.Error())
		return
	}
	for i := range items {
		row, err := d.rowFromAPI(&items[i])
		if err != nil {
			resp.Diagnostics.AddError("Error Reading OpenSearch Data Source", err.Error())
			return
		}
		data.OpenSearchData = append(data.OpenSearchData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *DataOpenSearch) rowFromAPI(entity *opensearchListAPIEntity) (DataOpenSearchDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataOpenSearchDataModel{}, err
	}
	replicas, err := common.ParseAPIInt64("replicas", entity.OpenSearchReplica)
	if err != nil {
		return DataOpenSearchDataModel{}, err
	}
	ports, err := common.PortsListFromAPI(entity.Ports)
	if err != nil {
		return DataOpenSearchDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataOpenSearchDataModel{
		ID:                types.StringValue(entity.CiMasterID),
		AuditID:           types.StringValue(entity.AuditID),
		EngagementName:    common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:    businessUnitID,
		EnvironmentID:     environmentID,
		InstanceName:      types.StringValue(entity.InstanceName),
		OpenSearchVersion: types.StringValue(entity.OpenSearchVersion),
		InstanceFlavor:    types.StringValue(entity.OpenSearchFlavor),
		StorageCapacity:   types.Int64Value(storage),
		Replicas:          types.Int64Value(replicas),
		IngressURL:        common.IngressURLFromAPI(entity.IngressURL),
		Ports:             ports,
	}, nil
}
