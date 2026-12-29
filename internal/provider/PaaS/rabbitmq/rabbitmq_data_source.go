// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package rabbitmq

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataRabbitMQ{}

func NewDataRabbitMQ() datasource.DataSource {
	return &DataRabbitMQ{}
}

type DataRabbitMQ struct {
	client *client.Client
}

type rabbitmqListAPIEntity struct {
	ResourceRabbitMQAPIEntity
	EngagementName string `json:"engagementName"`
}

type DataRabbitMQModel struct {
	Filters      *client.ManagedServiceFilters `tfsdk:"filters"`
	RabbitMQData []DataRabbitMQDataModel       `tfsdk:"rabbitmq_data"`
}

type DataRabbitMQDataModel struct {
	ID              types.String `tfsdk:"id"`
	AuditID         types.String `tfsdk:"audit_id"`
	EngagementName  types.String `tfsdk:"engagement_name"`
	BusinessUnitID  types.Int64  `tfsdk:"business_unit_id"`
	EnvironmentID   types.Int64  `tfsdk:"environment_id"`
	InstanceName    types.String `tfsdk:"instance_name"`
	DeploymentType  types.String `tfsdk:"deployment_type"`
	RabbitMQVersion types.String `tfsdk:"rabbitmq_version"`
	InstanceFlavor  types.String `tfsdk:"instance_flavor"`
	StorageCapacity types.Int64  `tfsdk:"storage_capacity"`
	Replicas        types.Int64  `tfsdk:"replicas"`
	RabbitMQBackup  types.String `tfsdk:"rabbitmq_backup"`
	IngressURL      types.String `tfsdk:"ingress_url"`
	URL             types.String `tfsdk:"url"`
	Ports           types.List   `tfsdk:"ports"`
}

func (d *DataRabbitMQ) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rabbitmq"
}

func (d *DataRabbitMQ) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists managed RabbitMQ (IKSRabbitMQ) services for a PaaS engagement.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"rabbitmq_data": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":       common.DataSourceComputedID(common.AttrResourceIDDesc("RabbitMQ instance")),
						"audit_id": common.DataSourceAuditIDComputed(),
						"instance_name": schema.StringAttribute{
							Description:         common.AttrInstanceNameDesc,
							MarkdownDescription: common.AttrInstanceNameMD,
							Computed:            true,
						},
						"deployment_type":  schema.StringAttribute{Computed: true, Description: "Standalone or HA."},
						"rabbitmq_version": schema.StringAttribute{Computed: true, Description: common.AttrVersionDesc},
						"instance_flavor":  schema.StringAttribute{Computed: true, Description: common.AttrInstanceFlavorDesc},
						"storage_capacity": schema.Int64Attribute{Computed: true, Description: common.AttrStorageCapacityDesc},
						"replicas":         schema.Int64Attribute{Computed: true, Description: common.AttrReplicasDesc},
						"rabbitmq_backup":  schema.StringAttribute{Computed: true, Description: "Platform backup flag."},
						"ingress_url":      common.DataSourceIngressURL(),
						"url": schema.StringAttribute{
							Description: "RabbitMQ dashboard URL from the platform.",
							Computed:    true,
						},
						"ports": common.DataSourceServicePorts(),
					}),
				},
			},
		},
	}
}

func (d *DataRabbitMQ) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

func (d *DataRabbitMQ) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataRabbitMQModel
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
	items, err := common.ListEngagementManagedServices[rabbitmqListAPIEntity](ctx, d.client, rabbitmqServiceType, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading RabbitMQ Data Source", err.Error())
		return
	}
	for i := range items {
		row, err := d.rowFromAPI(&items[i])
		if err != nil {
			resp.Diagnostics.AddError("Error Reading RabbitMQ Data Source", err.Error())
			return
		}
		data.RabbitMQData = append(data.RabbitMQData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *DataRabbitMQ) rowFromAPI(entity *rabbitmqListAPIEntity) (DataRabbitMQDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataRabbitMQDataModel{}, err
	}
	replicas, err := common.ParseAPIInt64("replicas", entity.RabbitMQReplica)
	if err != nil {
		return DataRabbitMQDataModel{}, err
	}
	ports, err := common.PortsListFromAPI(entity.Ports)
	if err != nil {
		return DataRabbitMQDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataRabbitMQDataModel{
		ID:              types.StringValue(entity.resolvedCIMasterID()),
		AuditID:         types.StringValue(entity.AuditID),
		EngagementName:  common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:  businessUnitID,
		EnvironmentID:   environmentID,
		InstanceName:    types.StringValue(entity.InstanceName),
		DeploymentType:  types.StringValue(rabbitmqDeploymentTypeFromAPI(entity.RabbitMQType, replicas)),
		RabbitMQVersion: types.StringValue(entity.RabbitMQVersion),
		InstanceFlavor:  types.StringValue(entity.RabbitMQFlavor),
		StorageCapacity: types.Int64Value(storage),
		Replicas:        types.Int64Value(replicas),
		RabbitMQBackup:  types.StringValue(common.NormalizeBooleanStringFlag(entity.RabbitMQBackup)),
		IngressURL:      terraformStringFromAPI(entity.IngressURL),
		URL:             terraformStringFromAPI(entity.URL),
		Ports:           ports,
	}, nil
}
