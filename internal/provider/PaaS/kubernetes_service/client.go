// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kubernetes_cluster

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

// ClusterListSSEEndpointPayload is unmarshaled from the JSON in an SSE event of type "endpoint".
//
// Purpose: Represent one endpoint block and its clusters from the cluster list SSE stream.
// Description: Holds endpoint identity fields and the nested cluster records emitted for that endpoint.
// Parameters: N/A (struct fields: EndpointID, EndpointName, Clusters).
// Returns: N/A.
// Side effects: None.
// Assumptions: JSON field names match the cluster list stream API schema.
type ClusterListSSEEndpointPayload struct {
	EndpointID   int64                   `json:"endpointId"`
	EndpointName string                  `json:"endpointName"`
	Clusters     []ClusterListSSECluster `json:"clusters"`
}

// ClusterListSSECluster is one cluster object inside ClusterListSSEEndpointPayload.
//
// Purpose: Capture cluster-level fields from a single SSE endpoint event payload.
// Description: Maps cluster metadata including name, status, Kubernetes version, and backup flag as returned by the stream API.
// Parameters: N/A (struct fields mirror API JSON keys).
// Returns: N/A.
// Side effects: None.
// Assumptions: String-typed numeric fields (e.g. NodesCount) reflect API encoding, not normalized types.
type ClusterListSSECluster struct {
	NodesCount          string `json:"nodescount"`
	ClusterName         string `json:"clusterName"`
	DisplayNameEndpoint string `json:"displayNameEndpoint"`
	IsIksBackupEnabled  string `json:"isIksBackupEnabled"`
	CreatedTime         string `json:"createdTime"`
	Type                string `json:"type"`
	Status              string `json:"status"`
	KubernetesVersion   string `json:"kubernetesVersion"`
	ClusterId           int64  `json:"clusterId"`
	CiMasterId          int64  `json:"ciMasterId"`
}

// ParseClusterListStreamSSE parses the full response body.
//
// Purpose: Convert a Server-Sent Events cluster list response into structured endpoint payloads.
// Description: Normalizes line endings, splits SSE blocks, parses each block for event type and data, skips non-endpoint events, repairs malformed createdTime JSON, and unmarshals endpoint data into ClusterListSSEEndpointPayload values.
// Parameters: body — raw HTTP response body from the cluster list stream endpoint.
// Returns: A slice of parsed endpoint payloads (one per "endpoint" SSE event).
// Errors: Returns errors from block parsing or JSON unmarshaling of endpoint event data.
// Side effects: None.
// Assumptions: Events use blank-line delimiters; only "endpoint" events with non-empty data are collected; "keepalive" and "complete" events are ignored.
func ParseClusterListStreamSSE(body []byte) ([]ClusterListSSEEndpointPayload, error) {
	var payloads []ClusterListSSEEndpointPayload
	for _, block := range common.SplitSSEBlocks(body) {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}

		eventName, dataJSON, err := common.ParseSSEEventBlock(block)
		if err != nil {
			return nil, err
		}
		if eventName != "endpoint" || dataJSON == "" {
			continue
		}

		// The stream API sometimes emits invalid JSON:
		//   "createdTime":2026-03-18 16:37:05.0
		// (unquoted date/time). Std json.Unmarshal rejects the '-' following the numeric year fragment.
		dataJSON = quoteMalformedAPICreatedTimes(dataJSON)

		var payload ClusterListSSEEndpointPayload
		if err := json.Unmarshal([]byte(dataJSON), &payload); err != nil {
			return nil, fmt.Errorf("unmarshal SSE endpoint event data: %w", err)
		}
		payloads = append(payloads, payload)
	}
	return payloads, nil
}

// malformedCreatedTimeRx matches `"createdTime":YYYY-MM-DD...` without a quoted value (invalid JSON).
//
// Purpose: Detect unquoted createdTime values in stream API JSON before unmarshaling.
// Description: Compiled regular expression matching createdTime keys followed by a bare date/time token.
// Parameters: N/A.
// Returns: N/A.
// Side effects: None.
// Assumptions: Malformed values begin with a four-digit year and contain date/time characters until , or }.
var malformedCreatedTimeRx = regexp.MustCompile(`"createdTime"\s*:\s*([0-9]{4}-[0-9]{2}-[0-9]{2}[^,\}]*)`)

// quoteMalformedAPICreatedTimes wraps unquoted createdTime values in JSON string quotes.
//
// Purpose: Repair stream payloads so standard json.Unmarshal can parse createdTime fields.
// Description: Finds malformed createdTime matches via malformedCreatedTimeRx and replaces each with a properly JSON-escaped quoted string value.
// Parameters: s — raw JSON fragment from an SSE data line.
// Returns: s with malformed createdTime values quoted, or unchanged when no match or marshal fails.
// Errors: None; on json.Marshal failure the original match is preserved.
// Side effects: None.
// Assumptions: Only createdTime fields use the malformed unquoted date/time pattern targeted by malformedCreatedTimeRx.
func quoteMalformedAPICreatedTimes(s string) string {
	return malformedCreatedTimeRx.ReplaceAllStringFunc(s, func(match string) string {
		sub := malformedCreatedTimeRx.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		val := strings.TrimSpace(sub[1])
		escaped, err := json.Marshal(val)
		if err != nil {
			return match
		}
		return `"createdTime":` + string(escaped)
	})
}
