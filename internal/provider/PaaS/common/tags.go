// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// TagsEqual compares two tag model slices for semantic equality.
func TagsEqual(a, b []TagModel) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].ID.Equal(b[i].ID) ||
			!a[i].Name.Equal(b[i].Name) ||
			!a[i].Description.Equal(b[i].Description) {
			return false
		}
	}
	return true
}

// ReconcileTags returns fromAPI, except that an empty API result keeps prior when prior is an explicit empty list.
// When the association API omits id, matching prior entries by name restore configured ids.
func ReconcileTags(prior, fromAPI []TagModel) []TagModel {
	if len(fromAPI) == 0 && prior != nil && len(prior) == 0 {
		return prior
	}
	if len(fromAPI) == 0 {
		return fromAPI
	}
	out := make([]TagModel, len(fromAPI))
	copy(out, fromAPI)
	for i := range out {
		if out[i].ID.ValueInt64() != 0 || prior == nil {
			continue
		}
		wantName := out[i].Name.ValueString()
		for _, p := range prior {
			if p.ID.ValueInt64() == 0 {
				continue
			}
			if p.Name.ValueString() != wantName {
				continue
			}
			if !p.Description.Equal(out[i].Description) {
				continue
			}
			out[i].ID = p.ID
			break
		}
	}
	return out
}

func listItemTagName(item client.ResponseData) string {
	if item.Name != "" {
		return item.Name
	}
	return item.TagName
}

// TagsFromListItems maps PaaS tag list API entries to Terraform tag models. It returns nil when there are no tags.
func TagsFromListItems(items []client.ResponseData) []TagModel {
	if len(items) == 0 {
		return nil
	}
	out := make([]TagModel, 0, len(items))
	for _, item := range items {
		out = append(out, TagModel{
			ID:          types.Int64Value(item.AssociatedTagID()),
			Name:        types.StringValue(listItemTagName(item)),
			Description: types.StringValue(item.Description),
		})
	}
	return out
}

// TagsFromAPI maps OpenAPI tagSpec objects to Terraform tag models. It returns nil when there are no tags.
func TagsFromAPI(tags []ApiClusterTag) []TagModel {
	if len(tags) == 0 {
		return nil
	}
	out := make([]TagModel, 0, len(tags))
	for _, tag := range tags {
		out = append(out, TagModel{
			ID:          types.Int64Value(tag.ID),
			Name:        types.StringValue(tag.Name),
			Description: types.StringValue(tag.Description),
		})
	}
	return out
}

// ValidateEngagementTags checks configured tags against the engagement tag catalog when tags are non-empty.
func ValidateEngagementTags(ctx context.Context, c *client.Client, engagementID int64, tags []TagModel) error {
	if len(tags) == 0 {
		return nil
	}
	if c == nil {
		return fmt.Errorf("tags: API client is not configured")
	}
	if _, err := TagsFromState(tags); err != nil {
		return err
	}
	catalog, err := c.ListEngagementTags(ctx, engagementID)
	if err != nil {
		return err
	}
	byID := make(map[int64]client.ResponseData, len(catalog))
	for _, item := range catalog {
		id := item.AssociatedTagID()
		if id == 0 {
			continue
		}
		byID[id] = item
	}
	for i, tag := range tags {
		id := tag.ID.ValueInt64()
		item, ok := byID[id]
		if !ok {
			return fmt.Errorf("tags[%d]: id %d not found on engagement %d", i, id, engagementID)
		}
		wantName := tag.Name.ValueString()
		gotName := listItemTagName(item)
		if wantName != gotName {
			return fmt.Errorf("tags[%d]: name %q does not match engagement tag id %d (expected %q)", i, wantName, id, gotName)
		}
	}
	return nil
}

// PrepareTagsForAPI validates tags on the engagement and converts them to OpenAPI tagSpec objects.
func PrepareTagsForAPI(ctx context.Context, c *client.Client, engagementID int64, tags []TagModel) ([]ApiClusterTag, error) {
	if len(tags) == 0 {
		return nil, nil
	}
	if err := ValidateEngagementTags(ctx, c, engagementID, tags); err != nil {
		return nil, err
	}
	return TagsFromState(tags)
}

func resolveTagIDsFromCatalog(ctx context.Context, c *client.Client, engagementID int64, tags []TagModel) ([]TagModel, error) {
	if engagementID == 0 || len(tags) == 0 {
		return tags, nil
	}
	needsLookup := false
	for _, t := range tags {
		if t.ID.ValueInt64() == 0 && t.Name.ValueString() != "" {
			needsLookup = true
			break
		}
	}
	if !needsLookup {
		return tags, nil
	}
	catalog, err := c.ListEngagementTags(ctx, engagementID)
	if err != nil {
		return nil, err
	}
	byName := make(map[string]int64, len(catalog))
	for _, item := range catalog {
		id := item.AssociatedTagID()
		if id == 0 {
			continue
		}
		name := listItemTagName(item)
		if name != "" {
			byName[name] = id
		}
	}
	out := make([]TagModel, len(tags))
	copy(out, tags)
	for i := range out {
		if out[i].ID.ValueInt64() != 0 {
			continue
		}
		if id, ok := byName[out[i].Name.ValueString()]; ok {
			out[i].ID = types.Int64Value(id)
		}
	}
	return out, nil
}

// ReadServiceTags fetches the tags associated with a managed service and reconciles them with prior state.
func ReadServiceTags(ctx context.Context, c *client.Client, ciMasterID string, engagementID int64, prior []TagModel) ([]TagModel, error) {
	items, err := c.GetTagsForPaasService(ctx, ciMasterID)
	if err != nil {
		return nil, err
	}
	tags := ReconcileTags(prior, TagsFromListItems(items))
	return resolveTagIDsFromCatalog(ctx, c, engagementID, tags)
}
