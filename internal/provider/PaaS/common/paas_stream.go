// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// PostPAASStream POSTs to a PaaS path with Accept: text/event-stream (SSE list endpoints).
func PostPAASStream(ctx context.Context, c *client.Client, path string, body any) ([]byte, error) {
	roundTrip := func() (respBody []byte, statusCode int, err error) {
		token, err := c.GetToken(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to get authentication token: %w", err)
		}
		var bodyReader io.Reader
		if body != nil {
			bodyBytes, err := json.Marshal(body)
			if err != nil {
				return nil, 0, fmt.Errorf("failed to marshal request body: %w", err)
			}
			bodyReader = bytes.NewReader(bodyBytes)
		}
		url := client.APIURL + path
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bodyReader)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "text/event-stream")
		req.Header.Set("X-Vayu-Client-Id", "vayu_iac")

		resp, err := c.GetHTTPClient().Do(req)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to execute request: %w", err)
		}
		defer resp.Body.Close()
		respBody, err = io.ReadAll(resp.Body)
		if err != nil {
			return nil, resp.StatusCode, fmt.Errorf("failed to read response body: %w", err)
		}
		return respBody, resp.StatusCode, nil
	}

	respBody, status, err := roundTrip()
	if err != nil {
		return nil, err
	}
	if status == http.StatusUnauthorized {
		if err := c.Authenticate(ctx); err != nil {
			return nil, fmt.Errorf("re-authentication failed: %w", err)
		}
		respBody, status, err = roundTrip()
		if err != nil {
			return nil, err
		}
	}
	if status < 200 || status >= 300 {
		var apiErr client.APIError
		if json.Unmarshal(respBody, &apiErr) == nil && (apiErr.Message != "" || apiErr.Code != "") {
			apiErr.StatusCode = status
			return nil, &apiErr
		}
		return nil, fmt.Errorf("API request failed with status %d: %s", status, string(respBody))
	}
	return respBody, nil
}
