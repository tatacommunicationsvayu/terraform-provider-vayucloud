// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package client

import (
	"net/http"
	"testing"
)

func TestParseManagedServiceAuditID_emptyBodyWithAuditidHeader(t *testing.T) {
	h := http.Header{}
	h.Set("auditid", "trace-123")
	got, err := ParseManagedServiceAuditID(nil, h)
	if err != nil {
		t.Fatalf("ParseManagedServiceAuditID: %v", err)
	}
	if got != "trace-123" {
		t.Fatalf("audit id = %q, want trace-123", got)
	}
}

func TestParseManagedServiceAuditID_emptyBodyNoHeader(t *testing.T) {
	_, err := ParseManagedServiceAuditID(nil, nil)
	if err == nil {
		t.Fatal("expected error for empty body without header")
	}
}