// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kubernetes_cluster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

func doVKSRequest(ctx context.Context, c *client.Client, method, path string, body any) (*vksHTTPResult, error) {
	token, err := c.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get authentication token: %w", err)
	}

	var bodyReader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	url := client.APIURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.GetHTTPClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	result := &vksHTTPResult{
		StatusCode: resp.StatusCode,
		Body:       respBody,
		AuditID:    vksAuditIDFromHeaders(resp.Header),
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return result, nil
	}
	return result, &vksHTTPError{StatusCode: resp.StatusCode, Body: respBody, AuditID: result.AuditID}
}

func isVKSNotFound(err error) bool {
	var vksErr *vksHTTPError
	return errors.As(err, &vksErr) && vksErr.StatusCode == http.StatusNotFound
}

func (r *ResourceKubernetesCluster) getClusterByResourceInfo(ctx context.Context, ciMasterID string) (*apiClusterDetailResponse, error) {
	body, err := common.ResourceInfoRequestBody(common.VKSResourceInfoServiceTypeCluster, ciMasterID)
	if err != nil {
		return nil, err
	}
	result, err := doVKSRequest(ctx, r.client, http.MethodPost, common.PathResourceInfo, body)
	if err != nil {
		return nil, err
	}
	return parseClusterDetailResponse(result.Body)
}

func parseClusterDetailResponse(body []byte) (*apiClusterDetailResponse, error) {
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("failed to parse cluster detail response: %w", err)
	}
	if len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		if envelope.Data[0] == '[' {
			var items []json.RawMessage
			if err := json.Unmarshal(envelope.Data, &items); err != nil {
				return nil, fmt.Errorf("failed to parse cluster detail data array: %w", err)
			}
			if len(items) == 0 {
				return nil, fmt.Errorf("cluster detail data array is empty")
			}
			var detail apiClusterDetailResponse
			if err := json.Unmarshal(items[0], &detail); err != nil {
				return nil, fmt.Errorf("failed to parse cluster detail data: %w", err)
			}
			return &detail, nil
		}
		var detail apiClusterDetailResponse
		if err := json.Unmarshal(envelope.Data, &detail); err != nil {
			return nil, fmt.Errorf("failed to parse cluster detail data: %w", err)
		}
		return &detail, nil
	}

	var detail apiClusterDetailResponse
	if err := json.Unmarshal(body, &detail); err != nil {
		return nil, fmt.Errorf("failed to parse cluster detail response: %w", err)
	}
	return &detail, nil
}

func parseClusterProvisioningResponse(body []byte) (*apiClusterProvisioningResponse, error) {
	if len(body) == 0 {
		return &apiClusterProvisioningResponse{}, nil
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("failed to parse cluster provisioning response: %w", err)
	}
	if len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		var provision apiClusterProvisioningResponse
		if err := json.Unmarshal(envelope.Data, &provision); err != nil {
			return nil, fmt.Errorf("failed to parse cluster provisioning data: %w", err)
		}
		return &provision, nil
	}

	var provision apiClusterProvisioningResponse
	if err := json.Unmarshal(body, &provision); err != nil {
		return nil, fmt.Errorf("failed to parse cluster provisioning response: %w", err)
	}
	return &provision, nil
}

// auditIDFromVKSResult resolves the audit ID from the X-Audit-ID header or response body.
func auditIDFromVKSResult(result *vksHTTPResult) (string, error) {
	if result == nil {
		return "", fmt.Errorf("missing VKS response")
	}
	if result.AuditID != "" {
		return result.AuditID, nil
	}
	provision, err := parseClusterProvisioningResponse(result.Body)
	if err != nil {
		return "", err
	}
	if provision.AuditID != "" {
		return provision.AuditID, nil
	}
	return "", fmt.Errorf("audit ID not found in VKS response (check X-Audit-ID header and response body)")
}

// auditIDFromVKSHeader resolves the audit ID from the X-Audit-ID response header only.
// Delete returns HTTP 204 with no body; the audit trace ID is provided in that header.
func auditIDFromVKSHeader(result *vksHTTPResult) (string, error) {
	if result == nil {
		return "", fmt.Errorf("missing VKS response")
	}
	if result.AuditID != "" {
		return result.AuditID, nil
	}
	return "", fmt.Errorf("X-Audit-ID header not found in delete response")
}

func vksAuditIDFromHeaders(h http.Header) string {
	return strings.TrimSpace(h.Get("auditid"))
}
