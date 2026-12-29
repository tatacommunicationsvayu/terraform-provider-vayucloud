// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ComputedStringFromAPI maps an optional API string to a Terraform computed string (null when absent).
func ComputedStringFromAPI(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
}

// IngressURLFromAPI maps API ingressUrl to a Terraform string attribute.
func IngressURLFromAPI(ingressURL string) types.String {
	return ComputedStringFromAPI(ingressURL)
}

// FlexibleAPIString unmarshals JSON string or number fields from the PaaS API into a string.
// Missing or null JSON values map to an empty string (then null in Terraform state).
type FlexibleAPIString string

// String returns the underlying API value.
func (f FlexibleAPIString) String() string {
	return string(f)
}

// TerraformString maps the API value to a computed Terraform string attribute.
func (f FlexibleAPIString) TerraformString() types.String {
	return ComputedStringFromAPI(f.String())
}

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexibleAPIString) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*f = ""
		return nil
	}
	var asString string
	if err := json.Unmarshal(data, &asString); err == nil {
		*f = FlexibleAPIString(asString)
		return nil
	}
	var asNumber json.Number
	if err := json.Unmarshal(data, &asNumber); err == nil {
		*f = FlexibleAPIString(asNumber.String())
		return nil
	}
	return fmt.Errorf("flexible API string: unsupported JSON value %s", string(data))
}

// FlexibleAPIStringSlice unmarshals a JSON array of string or number port values.
type FlexibleAPIStringSlice []string

// UnmarshalJSON implements json.Unmarshaler.
func (s *FlexibleAPIStringSlice) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		*s = nil
		return nil
	}
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		item = bytes.TrimSpace(item)
		if bytes.Equal(item, []byte("null")) {
			continue
		}
		var str string
		if err := json.Unmarshal(item, &str); err == nil {
			if str != "" {
				out = append(out, str)
			}
			continue
		}
		var num json.Number
		if err := json.Unmarshal(item, &num); err == nil {
			out = append(out, num.String())
			continue
		}
		var asInt int64
		if err := json.Unmarshal(item, &asInt); err == nil {
			out = append(out, strconv.FormatInt(asInt, 10))
			continue
		}
		return fmt.Errorf("flexible API string slice: unsupported element %s", string(item))
	}
	*s = out
	return nil
}

// PortsListFromAPI maps API ports to a Terraform list of strings (null when absent).
func PortsListFromAPI(ports FlexibleAPIStringSlice) (types.List, error) {
	return portsListFromSlice([]string(ports))
}

func portsListFromSlice(ports []string) (types.List, error) {
	if len(ports) == 0 {
		return types.ListNull(types.StringType), nil
	}
	list, diags := types.ListValueFrom(context.Background(), types.StringType, ports)
	if diags.HasError() {
		return types.ListNull(types.StringType), errors.New(diags.Errors()[0].Summary())
	}
	return list, nil
}
