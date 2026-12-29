// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// RequirePaasEngagementID resolves the authenticated user's PaaS engagement from the engagements API.
func RequirePaasEngagementID(ctx context.Context, c *client.Client, diags *diag.Diagnostics) (int64, bool) {
	if !RequireClient(c, diags) {
		return 0, false
	}
	id, err := c.ResolvePaasEngagementID(ctx)
	if err != nil {
		diags.AddError("Error Resolving PaaS Engagement", err.Error())
		return 0, false
	}
	return id, true
}
