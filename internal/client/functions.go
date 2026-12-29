package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/IaaS/common"
)

const (
	// apiStatusSuccess is the status value returned by PaaS and portal APIs on successful responses.
	apiStatusSuccess = "success"
)

// ParseEngagementBusinessUnitEnvironment splits a PaaS namespace string into scope IDs.
// The input must be "engagement_id-business_unit_id-environment_id".
func ParseEngagementBusinessUnitEnvironment(input string) (int64, int64, int64, error) {
	parts := strings.Split(input, "-")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("invalid namespace %q: expected engagement_id-business_unit_id-environment_id", input)
	}

	engagementID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid engagement ID in namespace %q: %w", input, err)
	}

	businessUnitID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid business unit ID in namespace %q: %w", input, err)
	}

	environmentID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid environment ID in namespace %q: %w", input, err)
	}

	return engagementID, businessUnitID, environmentID, nil
}

// FindEngagementById returns the engagement list entry matching engagementID.
func FindEngagementById(engagements []ResponseData, engagementID int64) (*ResponseData, error) {
	for i := range engagements {
		if engagements[i].ID == engagementID {
			return &engagements[i], nil
		}
	}
	return nil, fmt.Errorf("engagement not found: %d", engagementID)
}

// ValidateResponse parses a PaaS audit API response and returns the audit ID on success.
func ValidateResponse(body []byte) (string, error) {
	var auditResponse AuditResponse
	if err := json.Unmarshal(body, &auditResponse); err != nil {
		return auditResponse.Data.Audit.AuditID, fmt.Errorf("failed to parse audit response: %w", err)
	}
	if auditResponse.Status != apiStatusSuccess {
		return auditResponse.Data.Audit.AuditID, fmt.Errorf("audit request failed: %s", auditResponse.Status)
	}
	return auditResponse.Data.Audit.AuditID, nil
}

// FrameworkIntListToSlice converts Terraform Framework int64 list elements into a Go slice.
// Null, unknown, and non-int64 elements are skipped.
func FrameworkIntListToSlice(list []attr.Value) []int64 {
	listInt := make([]int64, 0, len(list))
	for _, v := range list {
		intVal, ok := v.(types.Int64)
		if !ok || intVal.IsNull() || intVal.IsUnknown() {
			continue
		}
		listInt = append(listInt, intVal.ValueInt64())
	}
	return listInt
}

// FrameworkStringListToSliceAndLookup converts Terraform Framework string list elements
// into an ordered slice and a membership map. Null, unknown, and non-string elements are skipped.
func FrameworkStringListToSliceAndLookup(list []attr.Value) ([]string, map[string]bool) {
	listStr := make([]string, 0, len(list))
	listMap := make(map[string]bool, len(list))
	for _, v := range list {
		strVal, ok := v.(types.String)
		if !ok || strVal.IsNull() || strVal.IsUnknown() {
			continue
		}
		value := strVal.ValueString()
		listStr = append(listStr, value)
		listMap[value] = true
	}
	return listStr, listMap
}

// GetEngagements returns all PaaS engagements visible to the authenticated user.
func (c *Client) GetEngagements(ctx context.Context) ([]ResponseData, error) {
	body, err := c.DoRequest(ctx, http.MethodGet, "paas/engagements", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get engagements: %w", err)
	}

	var engagements ListResponse
	if err := json.Unmarshal(body, &engagements); err != nil {
		return nil, fmt.Errorf("failed to parse engagements: %w", err)
	}
	if engagements.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get engagements: %s", engagements.Status)
	}
	if len(engagements.Data) == 0 {
		return nil, fmt.Errorf("the authenticated user is not associated with any PaaS engagement")
	}
	return engagements.Data, nil
}

// ResolvePaasEngagementID returns the sole PaaS engagement ID for the authenticated user.
func (c *Client) ResolvePaasEngagementID(ctx context.Context) (int64, error) {
	engagements, err := c.GetEngagements(ctx)
	if err != nil {
		return 0, err
	}
	if len(engagements) > 1 {
		return 0, fmt.Errorf("multiple PaaS engagements (%d) are available; this provider expects exactly one engagement per user", len(engagements))
	}
	return engagements[0].ID, nil
}

// GetEndpointsByEngagement returns portal endpoints (data centers) for an engagement.
func (c *Client) GetEndpointsByEngagement(ctx context.Context, engagementID int64) ([]ResponseData, error) {
	path := fmt.Sprintf("%s/getEndpointsByEngagement/%d", common.ConfigServicePath, engagementID)
	body, err := c.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get endpoints for engagement %d: %w", engagementID, err)
	}
	var endpoints ListResponse
	if err := json.Unmarshal(body, &endpoints); err != nil {
		return nil, fmt.Errorf("failed to parse endpoints for engagement %d: %w", engagementID, err)
	}
	if endpoints.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get endpoints for engagement %d: %s", engagementID, endpoints.Status)
	}
	if len(endpoints.Data) == 0 {
		return nil, fmt.Errorf("no endpoints found for engagement %d", engagementID)
	}
	return endpoints.Data, nil
}

// ListFirewallsByEngagementEndpoint returns firewall resource IDs for an engagement and endpoint.
//
// GET {NetworkOperationsPath}/firewalls-state/{engagementId}/{endpointId}
func (c *Client) ListFirewallsByEngagementEndpoint(ctx context.Context, engagementID, endpointID int64) ([]ResponseData, error) {
	path := fmt.Sprintf("%s/firewalls-state/%d/%d", common.NetworkOperationsPath, engagementID, endpointID)
	body, err := c.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list firewalls for engagement %d endpoint %d: %w", engagementID, endpointID, err)
	}
	var resp ListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse firewalls for engagement %d endpoint %d: %w", engagementID, endpointID, err)
	}
	if resp.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to list firewalls for engagement %d endpoint %d: %s", engagementID, endpointID, resp.Status)
	}
	return resp.Data, nil
}

// ListBusinessUnitsByFirewall returns business unit IDs and names attached to a firewall.
//
// GET {SecurityServicePath}/businessunits-state/{firewallId}
func (c *Client) ListBusinessUnitsByFirewall(ctx context.Context, firewallID int64) ([]ResponseData, error) {
	path := fmt.Sprintf("%s/businessunits-state/%d", common.SecurityServicePath, firewallID)
	body, err := c.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list business units for firewall %d: %w", firewallID, err)
	}
	var resp ListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse business units for firewall %d: %w", firewallID, err)
	}
	if resp.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to list business units for firewall %d: %s", firewallID, resp.Status)
	}
	return resp.Data, nil
}

// ListEnvironmentsByBusinessUnit returns environment IDs and names for a business unit.
//
// GET {SecurityServicePath}/environments-state/{businessUnitId}
func (c *Client) ListEnvironmentsByBusinessUnit(ctx context.Context, businessUnitID int64) ([]ResponseData, error) {
	path := fmt.Sprintf("%s/environments-state/%d", common.SecurityServicePath, businessUnitID)
	body, err := c.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list environments for business unit %d: %w", businessUnitID, err)
	}
	var resp ListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse environments for business unit %d: %w", businessUnitID, err)
	}
	if resp.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to list environments for business unit %d: %s", businessUnitID, resp.Status)
	}
	return resp.Data, nil
}

// GetFlavorsForPaasNew returns available flavors for a managed PaaS service type within an engagement.
func (c *Client) GetFlavorsForPaasNew(ctx context.Context, engagementID, endpointId int64, serviceType string) (ResponseData, error) {
	payload := map[string]any{
		"serviceType": serviceType,
		"endpointId":  endpointId,
	}
	body, err := c.DoRequest(ctx, http.MethodPost, fmt.Sprintf("paas/getFlavorsForMsService/%d", engagementID), payload)
	if err != nil {
		return ResponseData{}, fmt.Errorf("failed to get flavors for %s in engagement %d: %w", serviceType, engagementID, err)
	}
	var flavors ObjectResponse
	if err := json.Unmarshal(body, &flavors); err != nil {
		return ResponseData{}, fmt.Errorf("failed to parse flavors for %s in engagement %d: %w", serviceType, engagementID, err)
	}
	if flavors.Status != apiStatusSuccess {
		return ResponseData{}, fmt.Errorf("failed to get flavors for %s in engagement %d: %s", serviceType, engagementID, flavors.Status)
	}
	return flavors.Data, nil
}

// GetFlavorsForPaas returns available flavors for a managed PaaS service type within an engagement.
// When endpointID is greater than zero, it is sent as endpointId in the POST body.
func (c *Client) GetFlavorsForPaas(ctx context.Context, engagementID int64, serviceType string, endpointID int64) ([]ResponseData, error) {
	payload := map[string]any{
		"serviceType": serviceType,
	}
	if endpointID > 0 {
		payload["endpointId"] = endpointID
	}
	body, err := c.DoRequest(ctx, http.MethodPost, fmt.Sprintf("paas/getFlavorsForMsService/%d", engagementID), payload)
	if err != nil {
		return nil, fmt.Errorf("failed to get flavors for %s in engagement %d: %w", serviceType, engagementID, err)
	}
	var flavors ListResponse
	if err := json.Unmarshal(body, &flavors); err != nil {
		return nil, fmt.Errorf("failed to parse flavors for %s in engagement %d: %w", serviceType, engagementID, err)
	}
	if flavors.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get flavors for %s in engagement %d: %s", serviceType, engagementID, flavors.Status)
	}
	return flavors.Data, nil
}

// ListEngagementTags returns all tag records defined on a PaaS engagement.
func (c *Client) ListEngagementTags(ctx context.Context, engagementID int64) ([]ResponseData, error) {
	body, err := c.DoRequest(ctx, http.MethodGet, fmt.Sprintf("catalogs/engagement/tags?engagementId=%d", engagementID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags for engagement %d: %w", engagementID, err)
	}
	var tagsList ListResponse
	if err := json.Unmarshal(body, &tagsList); err != nil {
		return nil, fmt.Errorf("failed to parse tags for engagement %d: %w", engagementID, err)
	}
	if tagsList.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get tags for engagement %d: %s", engagementID, tagsList.Status)
	}
	return tagsList.Data, nil
}

// ListTagsForEngagement returns tag records whose names appear in tags.
// Every requested tag name must exist on the engagement.
func (c *Client) ListTagsForEngagement(ctx context.Context, engagementID int64, tags map[string]bool) ([]ResponseData, error) {
	engagementTags, err := c.ListEngagementTags(ctx, engagementID)
	if err != nil {
		return nil, err
	}

	tagResponse := make([]ResponseData, 0, len(tags))
	matched := make(map[string]bool, len(tags))
	for _, tag := range engagementTags {
		name := tag.Name
		if name == "" {
			name = tag.TagName
		}
		if tags[name] {
			tagResponse = append(tagResponse, tag)
			matched[name] = true
		}
	}
	if len(tagResponse) != len(tags) {
		missing := make([]string, 0, len(tags))
		for name := range tags {
			if !matched[name] {
				missing = append(missing, name)
			}
		}
		return nil, fmt.Errorf("tags not found on engagement %d: %s", engagementID, strings.Join(missing, ", "))
	}
	return tagResponse, nil
}

// GetClusterTemplateForPaas returns cluster template versions for a PaaS service.
func (c *Client) GetClusterTemplateForPaas(ctx context.Context, serviceID int64, serviceType string) ([]ResponseData, error) {
	body, err := c.DoRequest(ctx, http.MethodGet, fmt.Sprintf("paas-templates/clusterTemplate/%d", serviceID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve versions for %s: %w", serviceType, err)
	}
	var clusterTemplate ListResponse
	if err := json.Unmarshal(body, &clusterTemplate); err != nil {
		return nil, fmt.Errorf("failed to parse versions for %s: %w", serviceType, err)
	}
	if clusterTemplate.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get versions for %s: %s", serviceType, clusterTemplate.Status)
	}
	return clusterTemplate.Data, nil
}

// GetVKSFlavors returns VKS flavor details for the given request payload.
func (c *Client) GetVKSFlavors(ctx context.Context, payload map[string]any) ([]VKSFlavor, error) {
	body, err := c.DoRequest(ctx, http.MethodPost, "api/v1/vks/flavorDetails", payload)
	if err != nil {
		return nil, fmt.Errorf("failed to get VKS flavors: %w", err)
	}
	var flavors ObjectResponse
	if err := json.Unmarshal(body, &flavors); err != nil {
		return nil, fmt.Errorf("failed to parse VKS flavors: %w", err)
	}
	if flavors.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get VKS flavors: %s", flavors.Status)
	}
	return flavors.Data.VKSFlavors, nil
}

// GetTagsForPaasService returns tags associated with a PaaS CI master record.
func (c *Client) GetTagsForPaasService(ctx context.Context, ciMasterID string) ([]ResponseData, error) {
	body, err := c.DoRequest(ctx, http.MethodGet, fmt.Sprintf("catalogs/tags/%s", ciMasterID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get tags for PaaS service %s: %w", ciMasterID, err)
	}
	var tagsList ListResponse
	if err := json.Unmarshal(body, &tagsList); err != nil {
		return nil, fmt.Errorf("failed to parse tags for PaaS service %s: %w", ciMasterID, err)
	}
	if tagsList.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get tags for PaaS service %s: %s", ciMasterID, tagsList.Status)
	}
	return tagsList.Data, nil
}

// GetFirewallConfigRules returns all rules for a firewall from GET firewallconfig/rules/{firewallID}.
func (c *Client) GetFirewallConfigRules(ctx context.Context, firewallID string) ([]ResponseData, error) {
	path := fmt.Sprintf("network_operations/firewallrules-state/%s", firewallID)
	body, err := c.DoRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get firewall config rules for firewall %s: %w", firewallID, err)
	}
	var resp ListResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse firewall config rules for firewall %s: %w", firewallID, err)
	}
	if resp.Status != apiStatusSuccess {
		return nil, fmt.Errorf("failed to get firewall config rules for firewall %s: %s", firewallID, resp.Status)
	}
	return resp.Data, nil
}
