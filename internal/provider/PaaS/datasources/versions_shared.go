// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// DataVersionsDataModel represents a single version name within a service-specific list.
type DataVersionsDataModel struct {
	Name types.String `tfsdk:"name"`
}

// PaasVersionServiceSpec identifies a cluster-template form control for one managed service.
type PaasVersionServiceSpec struct {
	FormControlName string
	ServiceID       int64
}

var paasVersionServiceSpecs = map[string]PaasVersionServiceSpec{
	"Postgres Version":   {FormControlName: "Postgres Version", ServiceID: 8},
	"jenkinsVersion":     {FormControlName: "jenkinsVersion", ServiceID: 4},
	"DocumentDB Version": {FormControlName: "DocumentDB Version", ServiceID: 9},
	"kafkaVersions":      {FormControlName: "kafkaVersions", ServiceID: 6},
	"GitlabVersions":     {FormControlName: "GitlabVersions", ServiceID: 5},
	"rabbitmqVersions":   {FormControlName: "rabbitmqVersions", ServiceID: 14},
	"opensearchVersions": {FormControlName: "opensearchVersions", ServiceID: 15},
	"harborVersion":      {FormControlName: "harborVersion", ServiceID: 7},
	"RedisVersion":       {FormControlName: "RedisVersion", ServiceID: 10},
	"mysqlVersions":      {FormControlName: "mysqlVersions", ServiceID: 12},
}

func readPaasVersionsForService(ctx context.Context, c *client.Client, spec PaasVersionServiceSpec) ([]*DataVersionsDataModel, error) {
	tflog.Debug(ctx, "Fetching PaaS cluster template versions", map[string]any{
		"form_control_name": spec.FormControlName,
		"service_id":        spec.ServiceID,
	})
	clusterTemplates, err := c.GetClusterTemplateForPaas(ctx, spec.ServiceID, spec.FormControlName)
	if err != nil {
		tflog.Error(ctx, "Failed to fetch PaaS versions from cluster template", map[string]any{
			"form_control_name": spec.FormControlName,
			"service_id":        spec.ServiceID,
			"error":             err.Error(),
		})
		return nil, fmt.Errorf("%q (service id %d): %w", spec.FormControlName, spec.ServiceID, err)
	}
	out := make([]*DataVersionsDataModel, 0)
	for _, clusterTemplate := range clusterTemplates {
		for _, formControl := range clusterTemplate.FormControls {
			if formControl.Name != spec.FormControlName {
				continue
			}
			for _, option := range formControl.Options {
				out = append(out, &DataVersionsDataModel{
					Name: types.StringValue(option.ItemName),
				})
			}
		}
	}
	return out, nil
}
