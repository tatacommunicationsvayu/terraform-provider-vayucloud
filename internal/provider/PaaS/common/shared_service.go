// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// SharedServiceQuery builds optional query parameters for VKS v2 shared services.
func SharedServiceQuery(engagementID int64, endpointID int64, auditID string, extra url.Values) url.Values {
	q := url.Values{}
	q.Set("engagementId", strconv.FormatInt(engagementID, 10))
	if endpointID > 0 {
		q.Set("endpointId", strconv.FormatInt(endpointID, 10))
	}
	if auditID != "" {
		q.Set("auditId", auditID)
	}
	for k, vals := range extra {
		for _, v := range vals {
			q.Add(k, v)
		}
	}
	return q
}

func sharedServiceURL(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}

// SubmitSharedService sends POST/PATCH/DELETE to a VKS v2 shared-service path.
func SubmitSharedService(ctx context.Context, c *client.Client, method, path string, body map[string]any, query url.Values) ([]byte, error) {
	tflog.Debug(ctx, "Submitting shared service request", map[string]any{
		"method": method,
		"path":   path,
	})
	endpoint := sharedServiceURL(path, query)
	raw, err := c.DoRequest(ctx, method, endpoint, body)
	if err != nil {
		tflog.Error(ctx, "Shared service request failed", map[string]any{
			"method": method,
			"path":   path,
			"error":  err.Error(),
		})
		return nil, err
	}
	return raw, nil
}

// CreateSharedService posts a shared-service create request and returns the audit id when present.
func CreateSharedService(ctx context.Context, c *client.Client, path string, body map[string]any, query url.Values) (string, error) {
	tflog.Debug(ctx, "Submitting shared service create request", map[string]any{
		"method": http.MethodPost,
		"path":   path,
	})
	endpoint := sharedServiceURL(path, query)
	result, err := c.DoRequestWithResponseHeaders(ctx, http.MethodPost, endpoint, body)
	if err != nil {
		tflog.Error(ctx, "Shared service create request failed", map[string]any{
			"path":  path,
			"error": err.Error(),
		})
		return "", err
	}
	auditID, err := client.ParseSharedServiceAuditID(result.Body, result.Header)
	if err != nil {
		return "", err
	}
	tflog.Debug(ctx, "Shared service create request accepted", map[string]any{
		"path":     path,
		"audit_id": auditID,
	})
	return auditID, nil
}

// PatchSharedService posts a shared-service patch request and returns the raw response body.
func PatchSharedService(ctx context.Context, c *client.Client, path string, body map[string]any, query url.Values) ([]byte, error) {
	return SubmitSharedService(ctx, c, http.MethodPatch, path, body, query)
}

// DeleteSharedService posts a shared-service delete request (body may be nil for query-only deletes).
func DeleteSharedService(ctx context.Context, c *client.Client, path string, body map[string]any, query url.Values) (string, error) {
	tflog.Debug(ctx, "Submitting shared service delete request", map[string]any{
		"method": http.MethodDelete,
		"path":   path,
	})
	endpoint := sharedServiceURL(path, query)
	result, err := c.DoRequestWithResponseHeaders(ctx, http.MethodDelete, endpoint, body)
	if err != nil {
		tflog.Error(ctx, "Shared service delete request failed", map[string]any{
			"path":  path,
			"error": err.Error(),
		})
		return "", err
	}
	auditID, err := client.ParseSharedServiceAuditID(result.Body, result.Header)
	if err != nil {
		return "", err
	}
	tflog.Debug(ctx, "Shared service delete request accepted", map[string]any{
		"path":     path,
		"audit_id": auditID,
	})
	return auditID, nil
}

// ProvisionSharedService submits create and waits on PaaS audit when an audit id is returned.
func ProvisionSharedService(ctx context.Context, c *client.Client, path, auditModule string, body map[string]any, query url.Values) (*client.AuditLogResponse, error) {
	auditID, err := CreateSharedService(ctx, c, path, body, query)
	if err != nil {
		return nil, err
	}
	if auditID == "" {
		return &client.AuditLogResponse{}, nil
	}
	auditLog, err := c.PaasAudit(ctx, auditID, "create", auditModule, body)
	if err != nil {
		tflog.Error(ctx, "Shared service create audit failed", map[string]any{
			"module":   auditModule,
			"audit_id": auditID,
			"error":    err.Error(),
		})
		return nil, fmt.Errorf("waiting for audit %s to complete: %w", auditID, err)
	}
	return auditLog, nil
}

// WaitSharedServiceAudit polls PaaS audit for update/delete when the API returns an audit id.
func WaitSharedServiceAudit(ctx context.Context, c *client.Client, auditID, action, module string, requestBody any) error {
	if auditID == "" {
		return nil
	}
	tflog.Debug(ctx, "Waiting for shared service audit", map[string]any{
		"module":   module,
		"action":   action,
		"audit_id": auditID,
	})
	if _, err := c.PaasAudit(ctx, auditID, action, module, requestBody); err != nil {
		tflog.Error(ctx, "Shared service audit failed", map[string]any{
			"module":   module,
			"action":   action,
			"audit_id": auditID,
			"error":    err.Error(),
		})
		return err
	}
	return nil
}
