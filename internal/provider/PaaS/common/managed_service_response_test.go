// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"encoding/json"
	"testing"
)

func TestDecodeManagedServiceDataArray_directHarborProjectBody(t *testing.T) {
	raw := []byte(`{
		"kind": "HarborProject",
		"cimasterid": 449497,
		"metadata": {"name": "saidq"},
		"spec": {"storageQuota": "10Gi"}
	}`)
	items, err := decodeManagedServiceDataArray[json.RawMessage](raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	if got := ciMasterIDFromJSON(items[0]); got != "449497" {
		t.Fatalf("cimasterid = %q, want 449497", got)
	}
}

func TestDecodeManagedServiceDataArray_standardDataEnvelope(t *testing.T) {
	raw := []byte(`{"data":[{"ciMasterId":"442116","name":"redis-1"}]}`)
	items, err := decodeManagedServiceDataArray[json.RawMessage](raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("items len = %d, want 1", len(items))
	}
	if got := ciMasterIDFromJSON(items[0]); got != "442116" {
		t.Fatalf("cimasterid = %q, want 442116", got)
	}
}

func TestDecodeManagedServiceDataArray_noDataNoResource(t *testing.T) {
	raw := []byte(`{"message":"ok"}`)
	items, err := decodeManagedServiceDataArray[json.RawMessage](raw)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("items len = %d, want 0", len(items))
	}
}

func TestDecodeResourceInfoManagedService_harborProject(t *testing.T) {
	raw := []byte(`{
		"kind": "HarborProject",
		"cimasterid": 449497,
		"firewallci": "418678",
		"metadata": {"name": "saidq"},
		"spec": {
			"storageQuota": "10Gi",
			"istioIngress": {"privateIP": "100.107.74.30", "publicIP": "115.112.207.143"}
		}
	}`)
	type probe struct {
		Cimasterid json.Number `json:"cimasterid"`
		Firewall   string      `json:"firewallci"`
	}
	entity, err := decodeResourceInfoManagedService[probe](raw, "449497")
	if err != nil {
		t.Fatalf("decodeResourceInfoManagedService: %v", err)
	}
	if entity.Cimasterid.String() != "449497" {
		t.Fatalf("cimasterid = %s, want 449497", entity.Cimasterid)
	}
	if entity.Firewall != "418678" {
		t.Fatalf("firewallci = %q", entity.Firewall)
	}
}
