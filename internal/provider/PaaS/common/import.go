// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// CIMasterImportIDFormat documents import by platform resource id (ciMasterId).
const CIMasterImportIDFormat = "ci_master_id"

// ImportEngagementScopedInstance implements terraform import for PaaS resources that Read via POST /resources/info.
//
// Import ID must be the ciMasterId only. Scope, name, and other attributes must be present in configuration
// (Read fills them from the API). Write-only attributes (for example password) are not imported.
func ImportEngagementScopedInstance(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ciMasterID := strings.TrimSpace(req.ID)
	if ciMasterID == "" {
		resp.Diagnostics.AddError("Invalid Import Identifier", "ci_master_id must not be empty")
		return
	}
	if strings.ContainsAny(ciMasterID, ",/") {
		resp.Diagnostics.AddError(
			"Invalid Import Identifier",
			fmt.Sprintf("Import accepts only %q (for example \"500456\"), got %q.", CIMasterImportIDFormat, req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), ciMasterID)...)
}
