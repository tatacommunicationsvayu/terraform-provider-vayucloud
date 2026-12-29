// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// SharedServiceAcceptedResponse is the async acknowledgement for shared-service create/update/delete.
type SharedServiceAcceptedResponse struct {
	AuditID *string `json:"auditId"`
	Status  string  `json:"status"`
	Message string  `json:"message,omitempty"`
}

// ParseSharedServiceAuditID extracts auditId from shared-service SUBMITTED responses.
func ParseSharedServiceAuditID(body []byte, responseHeaders http.Header) (string, error) {
	if len(body) == 0 {
		if auditID := PaasAuditIDFromHeaders(responseHeaders); auditID != "" {
			return auditID, nil
		}
		return "", fmt.Errorf("empty shared service response")
	}
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	payload := body
	if err := json.Unmarshal(body, &envelope); err == nil && len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		payload = envelope.Data
	}
	var accepted SharedServiceAcceptedResponse
	if err := json.Unmarshal(payload, &accepted); err == nil && accepted.AuditID != nil && *accepted.AuditID != "" {
		return *accepted.AuditID, nil
	}
	return ParseManagedServiceAuditID(body, responseHeaders)
}