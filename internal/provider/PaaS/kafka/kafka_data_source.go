// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kafka

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataKafka{}

// NewDataKafka constructs the Kafka Terraform data source.
//
// Purpose: Register the kafka data source with the Terraform provider framework.
// Description: Returns a new DataKafka instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataKafka.
func NewDataKafka() datasource.DataSource {
	return &DataKafka{}
}

// DataKafkaModel holds Terraform state for the Kafka data source.
//
// Purpose: Map practitioner input and computed Kafka instance list to Go types.
// Description: Contains engagement_name, optional filters, and the computed kafka_data nested list.
// Parameters: None (populated during Read).
// Returns: N/A (struct type).
type DataKafkaModel struct {
	Filters   *client.ManagedServiceFilters `tfsdk:"filters"`
	KafkaData []DataKafkaDataModel          `tfsdk:"kafka_data"`
}

// DataKafka implements the vayucloud_kafka data source.
//
// Purpose: List managed Kafka services for a PaaS engagement.
// Description: Holds the configured API client used during Read to query listManagedServices for IKSKafka.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataKafka struct {
	client *client.Client
}

// kafkaListAPIEntity decodes list API rows including datasource-only engagementName.
type kafkaListAPIEntity struct {
	ResourceKafkaAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataKafkaDataModel represents one managed Kafka instance in the computed list.
//
// Purpose: Map a single Kafka service entry to Terraform state.
// Description: Stores cluster, sizing, version, and placement attributes for one Kafka instance.
// Parameters: None (fields set during Read via applyFromAPI).
// Returns: N/A (struct type).
type DataKafkaDataModel struct {
	EngagementName  types.String `tfsdk:"engagement_name"`
	BusinessUnitID  types.Int64  `tfsdk:"business_unit_id"`
	EnvironmentID   types.Int64  `tfsdk:"environment_id"`
	Cluster         types.String `tfsdk:"cluster"`
	Backup          types.String `tfsdk:"backup"`
	Mode            types.String `tfsdk:"mode"`
	Replicas        types.String `tfsdk:"replicas"`
	BusinessUnit    types.String `tfsdk:"business_unit"`
	CpuLimit        types.String `tfsdk:"cpu_limit"`
	Environment     types.String `tfsdk:"environment"`
	InstanceFlavor  types.String `tfsdk:"instance_flavor"`
	KafkaVersion    types.String `tfsdk:"kafka_version"`
	InstanceName    types.String `tfsdk:"instance_name"`
	MemoryLimit     types.String `tfsdk:"memory_limit"`
	StorageCapacity types.Int64  `tfsdk:"storage_capacity"`
	IngressURL      types.String `tfsdk:"ingress_url"`
	Ports           types.List   `tfsdk:"ports"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_kafka.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_kafka" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataKafka) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kafka"
}

// Schema defines the Terraform schema for the Kafka data source.
//
// Purpose: Declare required engagement_name, optional filters, and computed kafka_data attributes.
// Description: Builds a schema with nested Kafka instance attributes including cluster, mode, replicas, and sizing fields.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataKafka) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed Kafka services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.",
		MarkdownDescription: "Lists managed Kafka services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed Kafka instances (`IKSKafka`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"kafka_data": schema.ListNestedAttribute{
				Description:         "Managed Kafka instances matching the engagement and filters.",
				MarkdownDescription: "Managed Kafka instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"cluster": schema.StringAttribute{
							Description: common.AttrClusterDesc, MarkdownDescription: common.AttrClusterMD,
							Computed: true,
						},
						"mode": schema.StringAttribute{
							Description:         "Deployment mode (for example, HA or standalone).",
							MarkdownDescription: "Deployment mode (for example, `HA` or `standalone`).",
							Computed:            true,
						},
						"replicas": schema.StringAttribute{
							Description:         "Replica count.",
							MarkdownDescription: "Replica count.",
							Computed:            true,
						},
						"backup": schema.StringAttribute{
							Description:         common.AttrPlatformBackupDesc,
							MarkdownDescription: common.AttrPlatformBackupMD,
							Computed:            true,
						},
						"business_unit": schema.StringAttribute{
							Description: common.AttrBusinessUnitDesc, MarkdownDescription: common.AttrBusinessUnitMD,
							Computed: true,
						},
						"cpu_limit": schema.StringAttribute{
							Description:         "Maximum CPU limit allocated to the instance.",
							MarkdownDescription: "Maximum CPU limit allocated to the instance.",
							Computed:            true,
						},
						"environment": schema.StringAttribute{
							Description: common.AttrEnvironmentDesc, MarkdownDescription: common.AttrEnvironmentMD,
							Computed: true,
						},
						"instance_flavor": schema.StringAttribute{
							Description: common.AttrInstanceFlavorDesc, MarkdownDescription: common.AttrInstanceFlavorMD,
							Computed: true,
						},
						"kafka_version": schema.StringAttribute{
							Description:         common.AttrVersionDesc,
							MarkdownDescription: common.AttrVersionMD,
							Computed:            true,
						},
						"instance_name": schema.StringAttribute{
							Description: common.AttrInstanceNameDesc, MarkdownDescription: common.AttrInstanceNameMD,
							Computed: true,
						},
						"memory_limit": schema.StringAttribute{
							Description:         "Maximum memory limit allocated to the instance.",
							MarkdownDescription: "Maximum memory limit allocated to the instance.",
							Computed:            true,
						},
						"storage_capacity": common.DataSourceStorageCapacityComputed(),
						"ingress_url":      common.DataSourceIngressURL(),
						"ports":            common.DataSourceServicePorts(),
					}),
				},
			},
		},
	}
}

// Configure attaches the provider API client to the data source.
func (d *DataKafka) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read lists managed Kafka services for the engagement, honouring the optional filters.
func (d *DataKafka) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataKafkaModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(d.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, d.client, &resp.Diagnostics)
	if !ok {
		return
	}
	if err := common.ValidateManagedServiceFilters(data.Filters); err != nil {
		resp.Diagnostics.AddError("Missing Required Filter", err.Error())
		return
	}
	items, err := common.ListEngagementManagedServices[kafkaListAPIEntity](ctx, d.client, kafkaServiceType, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
		return
	}
	for i := range items {
		row, err := d.applyFromAPI(&items[i])
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
			return
		}
		data.KafkaData = append(data.KafkaData, row)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// applyFromAPI maps a Kafka API entity to a Terraform data model.
//
// Purpose: Convert a ResourceKafkaAPIEntity from the listManagedServices response into DataKafkaDataModel.
// Description: Copies instance name, cluster, backup, mode, replicas, sizing, and placement fields to Terraform types.
// Parameters: entity — pointer to the API response item for one Kafka instance.
// Returns: A DataKafkaDataModel populated from the API entity.
func (d *DataKafka) applyFromAPI(entity *kafkaListAPIEntity) (DataKafkaDataModel, error) {
	storage, err := common.ParseAPIInt64("volumeSize", entity.Storage)
	if err != nil {
		return DataKafkaDataModel{}, err
	}
	ports, err := common.PortsListFromAPI(entity.Ports)
	if err != nil {
		return DataKafkaDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataKafkaDataModel{
		EngagementName:  common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID:  businessUnitID,
		EnvironmentID:   environmentID,
		InstanceName:    types.StringValue(entity.InstanceName),
		Cluster:         types.StringValue(entity.Cluster),
		Backup:          types.StringValue(entity.EnableKafkaBackup),
		Mode:            types.StringValue(entity.KafkaType),
		Replicas:        types.StringValue(entity.Replica),
		BusinessUnit:    types.StringValue(entity.BusinessUnit),
		CpuLimit:        types.StringValue(entity.CpuLimit),
		Environment:     types.StringValue(entity.Environment),
		InstanceFlavor:  types.StringValue(entity.KafkaFlavor),
		KafkaVersion:    types.StringValue(entity.KafkaVersion),
		MemoryLimit:     types.StringValue(entity.MemoryLimit),
		StorageCapacity: types.Int64Value(storage),
		IngressURL:      common.IngressURLFromAPI(entity.IngressURL),
		Ports:           ports,
	}, nil
}
