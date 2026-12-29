// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// ResolveListEndpointIDs returns portal endpoint IDs for PaaS list request bodies.
// When filters are nil or endpoint_ids is empty, all endpoints for the engagement are returned.
func ResolveListEndpointIDs(ctx context.Context, c *client.Client, engagementID int64, filters *client.EndpointListFilters) ([]int64, error) {
	endpoints, err := c.GetEndpointsByEngagement(ctx, engagementID)
	if err != nil {
		return nil, err
	}
	allowed := make(map[int64]struct{}, len(endpoints))
	all := make([]int64, 0, len(endpoints))
	for _, ep := range endpoints {
		allowed[ep.EndpointId] = struct{}{}
		all = append(all, ep.EndpointId)
	}
	if filters == nil || filters.EndpointIDs.IsNull() || filters.EndpointIDs.IsUnknown() {
		return all, nil
	}
	requested := client.FrameworkIntListToSlice(filters.EndpointIDs.Elements())
	if len(requested) == 0 {
		return all, nil
	}
	for _, id := range requested {
		if _, ok := allowed[id]; !ok {
			return nil, fmt.Errorf("endpoint_ids contains %d which is not available for engagement %d", id, engagementID)
		}
	}
	return requested, nil
}

func ResolveListBusinessUnitIDs(ctx context.Context, c *client.Client, endpointIDs []int64, engagementID int64, filters *client.BusinessUnitFilters) ([]client.ResponseData, error) {
	var buIDs map[int64]bool
	if filters != nil && !filters.BusinessUnitIDs.IsNull() && !filters.BusinessUnitIDs.IsUnknown() {
		requested := client.FrameworkIntListToSlice(filters.BusinessUnitIDs.Elements())
		if len(requested) > 0 {
			buIDs = make(map[int64]bool, len(requested))
			for _, id := range requested {
				buIDs[id] = true
			}
		}
	}

	respbusinessUnits := make([]client.ResponseData, 0)
	for _, endpointID := range endpointIDs {
		firewalls, err := c.ListFirewallsByEngagementEndpoint(ctx, engagementID, endpointID)
		if err != nil {
			tflog.Error(ctx, "Error listing firewalls", map[string]any{"error": err.Error()})
			continue
		}
		for _, fw := range firewalls {
			businessUnits, err := c.ListBusinessUnitsByFirewall(ctx, fw.ID)
			if err != nil {
				tflog.Error(ctx, "Error listing business units", map[string]any{"error": err.Error()})
				continue
			}
			for _, bu := range businessUnits {
				if len(buIDs) > 0 && !buIDs[bu.ID] {
					continue
				}
				respbusinessUnits = append(respbusinessUnits, bu)
			}
		}
	}
	return respbusinessUnits, nil
}
