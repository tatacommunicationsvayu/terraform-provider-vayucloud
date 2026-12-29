// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// CIMasterIDJSONValue formats ciMasterId for the resource info API (numeric when possible).
func CIMasterIDJSONValue(ciMasterID string) (any, error) {
	if ciMasterID == "" {
		return nil, fmt.Errorf("ciMasterId is required")
	}
	if n, err := strconv.ParseInt(ciMasterID, 10, 64); err == nil {
		return n, nil
	}
	return ciMasterID, nil
}

// ResourceInfoRequestBody builds the POST /resources/info request body.
func ResourceInfoRequestBody(serviceType, ciMasterID string) (map[string]any, error) {
	if err := validateCIMasterIDForResourceInfo(ciMasterID); err != nil {
		return nil, err
	}
	id, err := CIMasterIDJSONValue(ciMasterID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ciMasterId":  id,
		"serviceType": serviceType,
	}, nil
}

// GetResourceInfo posts to VKS v2 /resources/info and decodes one managed-service row.
func GetResourceInfo[T any](ctx context.Context, c *client.Client, serviceType, ciMasterID string) (T, error) {
	var zero T
	body, err := ResourceInfoRequestBody(serviceType, ciMasterID)
	if err != nil {
		return zero, err
	}
	tflog.Debug(ctx, "Fetching PaaS resource info", map[string]any{
		"service_type": serviceType,
		"ci_master_id": ciMasterID,
	})
	raw, err := c.DoRequest(ctx, http.MethodPost, PathResourceInfo, body)
	if err != nil {
		if isResourceInfoNotFound(err) {
			tflog.Debug(ctx, "PaaS resource info not found", map[string]any{
				"service_type": serviceType,
				"ci_master_id": ciMasterID,
			})
			return zero, fmt.Errorf("%w: %s ciMasterId %q", ErrManagedServiceNotFound, serviceType, ciMasterID)
		}
		tflog.Error(ctx, "Failed to fetch PaaS resource info", map[string]any{
			"service_type": serviceType,
			"ci_master_id": ciMasterID,
			"error":        err.Error(),
		})
		return zero, err
	}
	entity, err := decodeResourceInfoManagedService[T](raw, ciMasterID)
	if err != nil {
		return zero, err
	}
	return entity, nil
}

// ErrResourceIDRequired is returned by ReadManagedServiceEntity when Terraform state has no resource id.
var ErrResourceIDRequired = errors.New("resource id is required for read")

// ReadManagedServiceEntity loads state for Read via POST /resources/info (ciMasterId + serviceType).
func ReadManagedServiceEntity[T any](ctx context.Context, c *client.Client, ref ManagedServiceRef, resourceID types.String) (T, error) {
	var zero T
	if resourceID.IsNull() || resourceID.IsUnknown() || resourceID.ValueString() == "" {
		return zero, ErrResourceIDRequired
	}
	return GetResourceInfo[T](ctx, c, ref.ServiceType, resourceID.ValueString())
}

func isResourceInfoNotFound(err error) bool {
	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound
	}
	return false
}

func decodeResourceInfoManagedService[T any](raw []byte, ciMasterID string) (T, error) {
	var zero T
	items, err := decodeManagedServiceDataArray[json.RawMessage](raw)
	if err != nil {
		return zero, fmt.Errorf("parse resource info response: %w", err)
	}
	if len(items) == 0 {
		return zero, fmt.Errorf("%w: managed service", ErrManagedServiceNotFound)
	}
	itemRaw, err := pickResourceInfoItemRaw(items, ciMasterID)
	if err != nil {
		return zero, err
	}
	return unmarshalResourceInfoEntity[T](itemRaw, ciMasterID)
}

func unmarshalResourceInfoEntity[T any](itemRaw json.RawMessage, ciMasterID string) (T, error) {
	var zero T
	if err := json.Unmarshal(itemRaw, &zero); err != nil {
		return zero, fmt.Errorf("parse resource info item: %w", err)
	}
	id := ciMasterIDFromJSON(itemRaw)
	if id == "" {
		id = ciMasterID
	}
	patchEntityCIMasterID(&zero, id)
	if match, ok := entityMatchesCIMasterID(zero, ciMasterID); ok && !match {
		return zero, fmt.Errorf("%w: managed service ciMasterId %q", ErrManagedServiceNotFound, ciMasterID)
	}
	return zero, nil
}

func pickResourceInfoItemRaw(items []json.RawMessage, ciMasterID string) (json.RawMessage, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: managed service", ErrManagedServiceNotFound)
	}
	if ciMasterID == "" {
		return items[0], nil
	}
	for _, item := range items {
		if id := ciMasterIDFromJSON(item); id == ciMasterID {
			return item, nil
		}
	}
	return nil, fmt.Errorf("%w: managed service ciMasterId %q", ErrManagedServiceNotFound, ciMasterID)
}

func ciMasterIDFromJSON(raw json.RawMessage) string {
	var probe struct {
		CiMasterID string      `json:"ciMasterID"`
		CiMasterId string      `json:"ciMasterId"`
		Cimasterid json.Number `json:"cimasterid"`
		Cimaster   json.Number `json:"cimaster"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return ""
	}
	if probe.CiMasterID != "" {
		return probe.CiMasterID
	}
	if probe.CiMasterId != "" {
		return probe.CiMasterId
	}
	if id := strings.TrimSpace(probe.Cimasterid.String()); id != "" {
		return id
	}
	if id := strings.TrimSpace(probe.Cimaster.String()); id != "" {
		return id
	}
	return ""
}

func patchEntityCIMasterID(v any, id string) {
	if id == "" {
		return
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	f := rv.Elem().FieldByName("CiMasterID")
	if f.IsValid() && f.CanSet() && f.Kind() == reflect.String && f.String() == "" {
		f.SetString(id)
	}
}

func entityMatchesCIMasterID[T any](entity T, ciMasterID string) (match bool, known bool) {
	if ciMasterID == "" {
		return true, true
	}
	b, err := json.Marshal(entity)
	if err != nil {
		return false, false
	}
	id := ciMasterIDFromJSON(b)
	if id == "" {
		return false, false
	}
	return id == ciMasterID, true
}
