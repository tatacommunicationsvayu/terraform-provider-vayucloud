// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// ManagedServiceAcceptedResponse is the VKS v2 managed-service async acknowledgement body.
type ManagedServiceAcceptedResponse struct {
	AuditID        *string `json:"auditId"`
	Status         string  `json:"status"`
	Message        string  `json:"message,omitempty"`
	DeploymentName string  `json:"deploymentName,omitempty"`
	Namespace      string  `json:"namespace,omitempty"`
}

// PaasAuditIDFromHeaders reads the async audit trace id from PaaS VKS v2 response headers.
func PaasAuditIDFromHeaders(h http.Header) string {
	if h == nil {
		return ""
	}
	if v := strings.TrimSpace(h.Get("auditid")); v != "" {
		return v
	}
	return strings.TrimSpace(h.Get("X-Audit-ID"))
}

// ParseManagedServiceAuditID extracts an audit trace ID from a managed-service POST/PATCH/DELETE response.
// It accepts either the v2 SUBMITTED envelope, the legacy maestro audit wrapper, or an auditid response header when the body is empty.
func ParseManagedServiceAuditID(body []byte, responseHeaders http.Header) (string, error) {
	if len(body) == 0 {
		if auditID := PaasAuditIDFromHeaders(responseHeaders); auditID != "" {
			return auditID, nil
		}
		return "", fmt.Errorf("empty managed service response")
	}

	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	payload := body
	if err := json.Unmarshal(body, &envelope); err == nil && len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		payload = envelope.Data
	}

	var accepted ManagedServiceAcceptedResponse
	if err := json.Unmarshal(payload, &accepted); err == nil && accepted.AuditID != nil && *accepted.AuditID != "" {
		return *accepted.AuditID, nil
	}

	auditID, err := ValidateResponse(body)
	if err != nil {
		return "", fmt.Errorf("managed service response did not include an audit id: %w", err)
	}
	if auditID == "" {
		return "", fmt.Errorf("managed service response did not include an audit id")
	}
	return auditID, nil
}
