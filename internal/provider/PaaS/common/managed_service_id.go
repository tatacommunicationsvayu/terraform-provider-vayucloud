// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// CIMasterIDStringFromJSON extracts a trimmed string CI Master ID from a raw JSON number or string field.
func CIMasterIDStringFromJSON(raw json.RawMessage) types.String {
	if len(raw) == 0 || string(raw) == "null" {
		return types.StringNull()
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err != nil {
		return types.StringNull()
	}
	s := strings.TrimSpace(n.String())
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}

// ErrInvalidCIMasterID is returned when state id is an audit trace id or otherwise not a ciMasterId.
var ErrInvalidCIMasterID = errors.New("resource id must be ciMasterId (numeric platform id), not an audit trace id")

// IsAuditTraceID reports whether id is an IPC- audit identifier (not valid for /resources/info).
func IsAuditTraceID(id string) bool {
	return strings.HasPrefix(strings.TrimSpace(id), "IPC-")
}

func validateCIMasterIDForResourceInfo(ciMasterID string) error {
	id := strings.TrimSpace(ciMasterID)
	if id == "" {
		return ErrResourceIDRequired
	}
	if IsAuditTraceID(id) {
		return fmt.Errorf("%w: got %q (use terraform import %s <ciMasterId>)", ErrInvalidCIMasterID, id, CIMasterImportIDFormat)
	}
	return nil
}

// CreatedResourceID returns ciMasterId from a completed create audit when present.
func CreatedResourceID(auditLog *client.AuditLogResponse) string {
	return ciMasterIDFromAuditLog(auditLog)
}

// ResolveManagedServiceCIMasterID resolves ciMasterId after create (audit log, then list by deployment).
func ResolveManagedServiceCIMasterID(ctx context.Context, c *client.Client, serviceType string, createBody map[string]any, auditLog *client.AuditLogResponse) (string, error) {
	if id := ciMasterIDFromAuditLog(auditLog); id != "" {
		return id, nil
	}
	deploymentName, _ := createBody["deploymentName"].(string)
	namespace, _ := createBody["namespace"].(string)
	if deploymentName == "" || namespace == "" {
		return "", fmt.Errorf("audit completed but ciMasterId was not returned; create body missing deploymentName or namespace")
	}
	items, err := ListManagedServices[json.RawMessage](ctx, c, serviceType, map[string]any{
		"deploymentName": deploymentName,
		"namespace":      namespace,
		"serviceType":    serviceType,
	})
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "", fmt.Errorf("audit completed but managed service %q not found in namespace %s", deploymentName, namespace)
	}
	id := ciMasterIDFromJSON(items[0])
	if id == "" {
		return "", fmt.Errorf("audit completed but list response had no ciMasterId for %q", deploymentName)
	}
	return id, nil
}

func ciMasterIDFromAuditLog(auditLog *client.AuditLogResponse) string {
	if auditLog == nil {
		return ""
	}
	if id := auditLog.ResourceID.String(); id != "" && !IsAuditTraceID(id) {
		return id
	}
	for _, raw := range []string{auditLog.Output, auditLog.Input} {
		if id := extractCIMasterIDFromJSONText(raw); id != "" {
			return id
		}
	}
	return ""
}

func extractCIMasterIDFromJSONText(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if id := ciMasterIDFromJSON([]byte(raw)); id != "" {
		return id
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &probe); err != nil {
		return ""
	}
	for _, key := range []string{"data", "resource", "result"} {
		if nested, ok := probe[key]; ok {
			if id := ciMasterIDFromJSON(nested); id != "" {
				return id
			}
		}
	}
	return ""
}
