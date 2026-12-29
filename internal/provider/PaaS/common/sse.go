// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import "strings"

// ParseSSEEventBlock extracts the event name and concatenated data lines from one SSE block.
func ParseSSEEventBlock(block string) (eventName string, data string, err error) {
	var dataLines []string
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			eventName = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}
		if strings.HasPrefix(line, "id:") {
			continue
		}
		if strings.HasPrefix(line, "data:") {
			dataLines = append(dataLines, strings.TrimPrefix(line, "data:"))
		}
	}
	if len(dataLines) == 0 {
		return eventName, "", nil
	}
	return eventName, strings.Join(dataLines, "\n"), nil
}

// SplitSSEBlocks normalizes CRLF and splits an SSE response body into event blocks.
func SplitSSEBlocks(body []byte) []string {
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	return strings.Split(text, "\n\n")
}
