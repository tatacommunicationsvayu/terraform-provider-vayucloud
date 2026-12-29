// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// VKSTemplateImage is one entry from getTemplatesByEngagement (all-images or vks-enabledImages).
type VKSTemplateImage struct {
	Continent           string `json:"continent"`
	OSMake              string `json:"osMake"`
	ImageName           string `json:"imageName"`
	Endpoint            string `json:"endpoint"`
	TemplateFlavorType  string `json:"templateFlavorType"`
	EndpointID          int64  `json:"endpointId"`
	Hypervisor          string `json:"hypervisor"`
	EndpointName        string `json:"endpointName"`
	ID                  int64  `json:"id"`
	ApplicationCategory string `json:"applicationCategory"`
}

type templatesByEngagementData struct {
	AllImages        []VKSTemplateImage `json:"allImages"`
	VKSEnabledImages []VKSTemplateImage `json:"vksEnabledImages"`
}

type templatesByEngagementResponse struct {
	Status string                    `json:"status"`
	Data   templatesByEngagementData `json:"data"`
}

// GetVKSEnabledTemplateImages loads worker template images for an engagement.
// Prefer data.vks-enabledImages; fall back to data.all-images when the enabled list is empty.
func (c *Client) GetVKSEnabledTemplateImages(ctx context.Context, engagementID int64) ([]VKSTemplateImage, error) {
	path := fmt.Sprintf("catalogs/engagements/%d/templates", engagementID)
	body, err := c.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get templates for engagement %d: %w", engagementID, err)
	}
	var resp templatesByEngagementResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse templates for engagement %d: %w", engagementID, err)
	}
	if resp.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get templates for engagement %d: %s", engagementID, resp.Status)
	}
	if len(resp.Data.VKSEnabledImages) > 0 {
		return resp.Data.VKSEnabledImages, nil
	}
	return resp.Data.AllImages, nil
}
