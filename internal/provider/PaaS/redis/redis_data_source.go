// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package redis

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var _ datasource.DataSource = &DataRedis{}

// NewDataRedis constructs the Redis Terraform data source.
//
// Purpose: Register the redis data source with the Terraform provider framework.
// Description: Returns a new DataRedis instance that implements datasource.DataSource.
// Parameters: None.
// Returns: A datasource.DataSource backed by DataRedis.
func NewDataRedis() datasource.DataSource {
	return &DataRedis{}
}

// DataRedis implements the vayucloud_redis data source.
//
// Purpose: List managed Redis services for a PaaS engagement.
// Description: Holds the configured API client used during Read; schema defines computed redis_data attributes.
// Parameters: None (client is injected via Configure).
// Returns: N/A (struct type).
type DataRedis struct {
	client *client.Client
}

type redisListAPIEntity struct {
	ResourceRedisAPIEntity
	EngagementName string `json:"engagementName"`
}

// DataRedisModel holds Terraform state for the Redis data source.
//
// Purpose: Map practitioner input and computed Redis instance list to Go types.
// Description: Contains engagement_name, optional filters, and the computed redis_data nested list.
// Parameters: None (populated during Read).
// Returns: N/A (struct type).
type DataRedisModel struct {
	Filters   *client.ManagedServiceFilters `tfsdk:"filters"`
	RedisData []DataRedisDataModel          `tfsdk:"redis_data"`
}

// DataRedisDataModel represents one managed Redis instance in the computed list.
//
// Purpose: Map a single Redis service entry to Terraform state.
// Description: Stores cluster, placement, backup, type, version, and nested configuration_and_storage_capacity fields.
// Parameters: None (fields set during Read).
// Returns: N/A (struct type).
type DataRedisDataModel struct {
	ID                              types.String                                  `tfsdk:"id"`
	AuditId                         types.String                                  `tfsdk:"audit_id"`
	EngagementName                  types.String                                  `tfsdk:"engagement_name"`
	BusinessUnitID                  types.Int64                                   `tfsdk:"business_unit_id"`
	EnvironmentID                   types.Int64                                   `tfsdk:"environment_id"`
	Cluster                         types.String                                  `tfsdk:"cluster"`
	BusinessUnit                    types.String                                  `tfsdk:"business_unit"`
	ConfigurationAndStorageCapacity DataRedisConfigurationAndStorageCapacityModel `tfsdk:"configuration_and_storage_capacity"`
	Environment                     types.String                                  `tfsdk:"environment"`
	InstanceName                    types.String                                  `tfsdk:"instance_name"`
	RedisType                       types.String                                  `tfsdk:"redis_type"`
	RedisVersion                    types.String                                  `tfsdk:"redis_version"`
	AccessUrl                       types.String                                  `tfsdk:"access_url"`
	Ports                           types.List                                    `tfsdk:"ports"`
}

// DataRedisConfigurationAndStorageCapacityModel holds sizing fields for list data source entries (no password).
type DataRedisConfigurationAndStorageCapacityModel struct {
	StorageCapacity types.Int64  `tfsdk:"storage_capacity"`
	RedisFlavor     types.String `tfsdk:"redis_flavor"`
	RedisReplica    types.Int64  `tfsdk:"redis_replica"`
}

// Metadata sets the Terraform data source type name.
//
// Purpose: Identify this data source in Terraform as <provider>_redis.
// Description: Sets resp.TypeName using the provider type name from the request plus the "_redis" suffix.
// Parameters: ctx — request context; req — metadata request with provider type name; resp — metadata response to populate.
// Returns: None (writes TypeName on resp).
func (d *DataRedis) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_redis"
}

// Schema defines the Terraform schema for the Redis data source.
//
// Purpose: Declare required engagement_name, optional filters, and computed redis_data attributes.
// Description: Builds a schema with nested Redis instance attributes including configuration_and_storage_capacity block.
// Parameters: ctx — request context; req — schema request; resp — schema response to populate.
// Returns: None (writes Schema on resp).
func (d *DataRedis) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "Lists managed Redis services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.",
		MarkdownDescription: "Lists managed Redis services for a PaaS engagement. Optional filters narrow results by business unit, data center, or environment.\n\nReturns managed Redis instances (`IKSRedis`) for an `engagement_id`.",
		Attributes: map[string]schema.Attribute{
			"filters": common.DataSourceFiltersBlock(),
			"redis_data": schema.ListNestedAttribute{
				Description:         "Managed Redis instances matching the engagement and filters.",
				MarkdownDescription: "Managed Redis instances matching the engagement and filters.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: common.MergeDataSourceAttributes(map[string]schema.Attribute{
						"id":       common.DataSourceComputedID(common.AttrResourceIDDesc("Redis instance")),
						"audit_id": common.DataSourceAuditIDComputed(),
						"business_unit": schema.StringAttribute{
							Description:         common.AttrBusinessUnitDesc,
							MarkdownDescription: common.AttrBusinessUnitMD,
							Computed:            true,
						},
						"cluster": schema.StringAttribute{
							Description:         common.AttrClusterDesc,
							MarkdownDescription: common.AttrClusterMD,
							Computed:            true,
						},
						"configuration_and_storage_capacity": schema.SingleNestedAttribute{
							Description:         "Redis sizing, flavor, and replica count.",
							MarkdownDescription: "Redis sizing, flavor, and replica count.",
							Computed:            true,
							Attributes: map[string]schema.Attribute{
								"storage_capacity": schema.Int64Attribute{
									Description:         common.AttrStorageCapacityDesc,
									MarkdownDescription: common.AttrStorageCapacityMD,
									Computed:            true,
								},
								"redis_flavor": schema.StringAttribute{
									Description:         common.AttrInstanceFlavorDesc,
									MarkdownDescription: common.AttrInstanceFlavorMD,
									Computed:            true,
								},
								"redis_replica": schema.Int64Attribute{
									Description:         common.AttrReplicasDesc,
									MarkdownDescription: common.AttrReplicasMD,
									Computed:            true,
								},
							},
						},
						"environment": schema.StringAttribute{
							Description:         common.AttrEnvironmentDesc,
							MarkdownDescription: common.AttrEnvironmentMD,
							Computed:            true,
						},
						"instance_name": schema.StringAttribute{
							Description:         common.AttrInstanceNameDesc,
							MarkdownDescription: common.AttrInstanceNameMD,
							Computed:            true,
						},
						"redis_type": schema.StringAttribute{
							Description:         "Redis deployment type.",
							MarkdownDescription: "Redis deployment type.",
							Computed:            true,
						},
						"redis_version": schema.StringAttribute{
							Description:         common.AttrVersionDesc,
							MarkdownDescription: common.AttrVersionMD,
							Computed:            true,
						},
						"access_url": common.DataSourceRedisAccessURL(),
						"ports":      common.DataSourceServicePorts(),
					}),
				},
			},
		},
	}
}

// Configure attaches the provider API client to the data source.
func (d *DataRedis) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	common.ConfigureDataSourceClient(req, resp, &d.client)
}

// Read lists managed Redis services for the engagement, honouring the optional filters.
func (d *DataRedis) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data DataRedisModel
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
	items, err := common.ListEngagementManagedServices[redisListAPIEntity](ctx, d.client, redisServiceType, engagementID, data.Filters)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
		return
	}
	for i := range items {
		item, err := d.applyFromAPI(&items[i])
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Data Source", err.Error())
			return
		}
		data.RedisData = append(data.RedisData, item)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *DataRedis) applyFromAPI(entity *redisListAPIEntity) (DataRedisDataModel, error) {
	storageCapacity, err := common.ParseAPIInt64("volumeSize", entity.StorageCapacity)
	if err != nil {
		return DataRedisDataModel{}, err
	}
	redisReplica, err := common.ParseAPIInt64("replicas", entity.RedisReplica)
	if err != nil {
		return DataRedisDataModel{}, err
	}
	ports, err := common.PortsListFromAPI(entity.Ports)
	if err != nil {
		return DataRedisDataModel{}, err
	}
	businessUnitID, environmentID := common.DataSourceScopeFromNamespace(entity.Namespace)
	return DataRedisDataModel{
		ID:             types.StringValue(entity.CiMasterID),
		AuditId:        types.StringValue(entity.AuditId),
		EngagementName: common.ComputedStringFromAPI(entity.EngagementName),
		BusinessUnitID: businessUnitID,
		EnvironmentID:  environmentID,
		BusinessUnit:   types.StringValue(entity.BusinessUnit),
		InstanceName:   types.StringValue(entity.InstanceName),
		Environment:    types.StringValue(entity.Environment),
		Cluster:        types.StringValue(entity.Cluster),
		RedisType:      types.StringValue(entity.RedisType),
		RedisVersion:   types.StringValue(entity.RedisVersion),
		AccessUrl:      common.IngressURLFromAPI(entity.AccessUrl),
		Ports:          ports,
		ConfigurationAndStorageCapacity: DataRedisConfigurationAndStorageCapacityModel{
			StorageCapacity: types.Int64Value(storageCapacity),
			RedisFlavor:     types.StringValue(entity.RedisFlavor),
			RedisReplica:    types.Int64Value(redisReplica),
		},
	}, nil
}
