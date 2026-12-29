// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// DataFlavorsNameOnlyModel is a flavor entry with only a computed name (Postgres, DocumentDB, Kafka, Redis).
type DataFlavorsNameOnlyModel struct {
	Name types.String `tfsdk:"name"`
}

// DataFlavorsExtendedModel is a flavor entry with pricing and storage options (Jenkins, GitLab, VCR).
type DataFlavorsExtendedModel struct {
	Name           types.String         `tfsdk:"name"`
	PricingModel   []PricingModel       `tfsdk:"pricing_model"`
	StorageOptions []StorageOptionModel `tfsdk:"storage_options"`
}

type PricingModel struct {
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
}

type StorageOptionModel struct {
	Description  types.String   `tfsdk:"description"`
	IOPS         types.String   `tfsdk:"iops"`
	Name         types.String   `tfsdk:"name"`
	PricingModel []PricingModel `tfsdk:"pricing_model"`
}

func pricingModelListSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Computed: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"name": schema.StringAttribute{
					Computed: true,
				},
				"description": schema.StringAttribute{
					Computed: true,
				},
			},
		},
	}
}

func storageOptionsListSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Computed: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"description": schema.StringAttribute{
					Computed: true,
				},
				"iops": schema.StringAttribute{
					Computed: true,
				},
				"name": schema.StringAttribute{
					Computed: true,
				},
				"pricing_model": pricingModelListSchema(),
			},
		},
	}
}

func extendedPaasFlavorListSchema(description, markdown string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description:         description,
		MarkdownDescription: markdown,
		Computed:            true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"name": schema.StringAttribute{
					Description:         "Supported flavor name.",
					MarkdownDescription: "Supported flavor name.",
					Computed:            true,
				},
				"pricing_model":   pricingModelListSchema(),
				"storage_options": storageOptionsListSchema(),
			},
		},
	}
}

func nameOnlyFlavorsListSchema(description, markdown string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description:         description,
		MarkdownDescription: markdown,
		Computed:            true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"name": schema.StringAttribute{
					Description:         "Supported flavor name.",
					MarkdownDescription: "Supported flavor name.",
					Computed:            true,
				},
			},
		},
	}
}

func paasFlavorEntryFromClient(f client.PaaSFlavor, storage []client.StorageOption) *DataFlavorsExtendedModel {
	return &DataFlavorsExtendedModel{
		Name:           types.StringValue(f.Name),
		PricingModel:   pricingModelsFromClient(f.PricingModel),
		StorageOptions: storageOptionsFromClient(storage),
	}
}

func pricingModelsFromClient(in []client.PricingModel) []PricingModel {
	out := make([]PricingModel, 0, len(in))
	for _, p := range in {
		name := p.Value
		description := p.Label
		out = append(out, PricingModel{
			Name:        types.StringValue(name),
			Description: types.StringValue(description),
		})
	}
	return out
}

func storageOptionsFromClient(in []client.StorageOption) []StorageOptionModel {
	out := make([]StorageOptionModel, 0, len(in))
	for _, s := range in {
		out = append(out, StorageOptionModel{
			Description:  types.StringValue(s.Name),
			IOPS:         types.StringValue(s.IOPS),
			Name:         types.StringValue(s.SKU),
			PricingModel: pricingModelsFromClient(s.PricingModel),
		})
	}
	return out
}

func vcrFlavorEntriesFromStorage(storage []client.StorageOption) []*DataFlavorsExtendedModel {
	out := make([]*DataFlavorsExtendedModel, 0, len(storage))
	for _, s := range storage {
		displayName := s.SKU
		if displayName == "" {
			displayName = s.Name
		}
		out = append(out, &DataFlavorsExtendedModel{
			Name:           types.StringValue(displayName),
			PricingModel:   pricingModelsFromClient(s.PricingModel),
			StorageOptions: storageOptionsFromClient([]client.StorageOption{s}),
		})
	}
	return out
}

func readLegacyPaasFlavors(ctx context.Context, c *client.Client, engagementID int64, apiServiceType string, endpointID int64) ([]*DataFlavorsNameOnlyModel, error) {
	tflog.Debug(ctx, "Fetching PaaS flavors", map[string]any{
		"service_type":  apiServiceType,
		"engagement_id": engagementID,
		"endpoint_id":   endpointID,
	})
	flavors, err := c.GetFlavorsForPaas(ctx, engagementID, apiServiceType, endpointID)
	if err != nil {
		tflog.Error(ctx, "Failed to fetch PaaS flavors", map[string]any{
			"service_type":  apiServiceType,
			"engagement_id": engagementID,
			"error":         err.Error(),
		})
		return nil, fmt.Errorf("service %q (engagement %d): %w", apiServiceType, engagementID, err)
	}
	out := make([]*DataFlavorsNameOnlyModel, 0, len(flavors))
	for _, flavor := range flavors {
		out = append(out, &DataFlavorsNameOnlyModel{
			Name: types.StringValue(flavor.Name),
		})
	}
	return out, nil
}

func readMSPaasFlavors(ctx context.Context, c *client.Client, engagementID, dataCenterID int64, apiServiceType string, vcrStorageOnly bool) ([]*DataFlavorsExtendedModel, error) {
	tflog.Debug(ctx, "Fetching PaaS managed-service flavors", map[string]any{
		"service_type":  apiServiceType,
		"engagement_id": engagementID,
		"endpoint_id":   dataCenterID,
	})
	result, err := c.GetFlavorsForPaasNew(ctx, engagementID, dataCenterID, apiServiceType)
	if err != nil {
		tflog.Error(ctx, "Failed to fetch PaaS managed-service flavors", map[string]any{
			"service_type":  apiServiceType,
			"engagement_id": engagementID,
			"endpoint_id":   dataCenterID,
			"error":         err.Error(),
		})
		return nil, fmt.Errorf("service %q (engagement %d, endpoint %d): %w", apiServiceType, engagementID, dataCenterID, err)
	}
	if vcrStorageOnly && len(result.PaaSFlavors) == 0 {
		return vcrFlavorEntriesFromStorage(result.StorageOptions), nil
	}
	out := make([]*DataFlavorsExtendedModel, 0, len(result.PaaSFlavors))
	for _, f := range result.PaaSFlavors {
		out = append(out, paasFlavorEntryFromClient(f, result.StorageOptions))
	}
	return out, nil
}
