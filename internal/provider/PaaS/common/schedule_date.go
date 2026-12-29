// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const paasAPIScheduleLayout = "15:04 2006/01/02"

var (
	paasAPIScheduleRegex = regexp.MustCompile(`^\d{1,2}:\d{2}\s+\d{4}/\d{2}/\d{2}$`)
	calendarDateRegex    = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// CanonicalScheduleRFC3339 normalizes PaaS schedule strings for Terraform state and API payloads.
// Accepts UTC RFC3339/RFC3339Nano, calendar dates (YYYY-MM-DD, midnight UTC), and API form "HH:MM YYYY/MM/DD".
func CanonicalScheduleRFC3339(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, value); err == nil {
			return t.UTC().Format(time.RFC3339), nil
		}
	}
	if paasAPIScheduleRegex.MatchString(value) {
		t, err := time.ParseInLocation(paasAPIScheduleLayout, value, time.UTC)
		if err != nil {
			return "", fmt.Errorf("invalid schedule date %q: %w", value, err)
		}
		return t.UTC().Format(time.RFC3339), nil
	}
	if calendarDateRegex.MatchString(value) {
		t, err := time.ParseInLocation("2006-01-02", value, time.UTC)
		if err != nil {
			return "", fmt.Errorf("invalid schedule date %q: %w", value, err)
		}
		return t.UTC().Format(time.RFC3339), nil
	}
	return "", fmt.Errorf("unsupported schedule date %q (use RFC3339 UTC or YYYY-MM-DD)", value)
}
