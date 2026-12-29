// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"encoding/json"
	"fmt"
)

func decodeManagedServiceDataArray[T any](raw []byte) ([]T, error) {
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}
	if len(envelope.Data) == 0 || envelope.Data[0] == 'n' {
		return decodeManagedServiceDirectBody[T](raw)
	}
	switch envelope.Data[0] {
	case '[':
		var items []T
		if err := json.Unmarshal(envelope.Data, &items); err != nil {
			return nil, err
		}
		return items, nil
	case '{':
		return decodeManagedServiceDataObject[T](envelope.Data)
	default:
		return nil, fmt.Errorf("unexpected managed service data envelope")
	}
}

func decodeManagedServiceDataObject[T any](raw json.RawMessage) ([]T, error) {
	var nested struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &nested); err != nil {
		return nil, fmt.Errorf("parse nested data: %w", err)
	}
	if len(nested.Data) > 0 {
		switch nested.Data[0] {
		case '[':
			var items []T
			if err := json.Unmarshal(nested.Data, &items); err != nil {
				return nil, fmt.Errorf("parse nested data array: %w", err)
			}
			return items, nil
		case '{':
			var one T
			if err := json.Unmarshal(nested.Data, &one); err != nil {
				return nil, fmt.Errorf("parse nested data object: %w", err)
			}
			return []T{one}, nil
		default:
			return nil, fmt.Errorf("unexpected nested data envelope")
		}
	}
	var one T
	if err := json.Unmarshal(raw, &one); err != nil {
		return nil, fmt.Errorf("parse data object: %w", err)
	}
	return []T{one}, nil
}

// decodeManagedServiceDirectBody handles /resources/info bodies that return a single
// resource object without a top-level "data" envelope (for example shared VCR HarborProject).
func decodeManagedServiceDirectBody[T any](raw []byte) ([]T, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if ciMasterIDFromJSON(raw) == "" {
		return nil, nil
	}
	var one T
	if err := json.Unmarshal(raw, &one); err != nil {
		return nil, fmt.Errorf("parse direct resource body: %w", err)
	}
	return []T{one}, nil
}
