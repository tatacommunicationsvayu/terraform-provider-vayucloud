---
page_title: "vayucloud_jenkins Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed Vayu Jenkins Service instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_jenkins

## Overview

Lists managed **Vayu Jenkins Service** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All Jenkins Instances

```hcl
data "vayucloud_jenkins" "all" {}

output "jenkins_instances" {
  value = [
    for inst in data.vayucloud_jenkins.all.jenkins_data : {
      name        = inst.instance_name
      version     = inst.jenkins_version
      plugins     = inst.plugin_with_version
      ingress_url = inst.ingress_url
      backup      = inst.backup
    }
  ]
}
```

### Filter Jenkins Instances by Business Unit and Environment

```hcl
data "vayucloud_jenkins" "filtered" {
  filters = {
    endpoint_ids      = [var.endpoint_id]
    business_unit_ids = [var.business_unit_id] # Required whenever environment_ids is set
    environment_ids   = [var.environment_id]
  }
}
```

## Schema / Argument Reference

### Optional

- `filters` (Attributes) Optional filters to narrow results by endpoint, business unit, or environment. When `environment_ids` is set, `business_unit_ids` must also be provided. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `jenkins_data` (Attributes List) Managed Jenkins instances matching the engagement and filters. See [Nested Schema for `jenkins_data`](#nestedatt--jenkins_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--jenkins_data"></a>
### Nested Schema for `jenkins_data`

Read-Only:

- `backup` (String) Whether automated platform-managed (Commvault) backup is enabled (`true` or `false`).
- `business_unit` (String) Business unit display name.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `cluster` (String) Hosting Kubernetes cluster name.
- `cpu_limit` (String) Maximum CPU limit allocated to the instance.
- `engagement_name` (String) Engagement name.
- `environment` (String) Environment display name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `ingress_url` (String) Ingress VIP / URL exposed to access the Jenkins web dashboard.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `jenkins_version` (String) Deployed Jenkins software version.
- `memory_limit` (String) Maximum memory limit allocated to the instance.
- `plugin_with_version` (String) Installed Jenkins plugins returned as a raw comma-separated string (in `plugin:version` or catalog plugin name format).
- `storage_capacity` (Number) Persistent volume size in GB.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
- **Schema note**: Each entry in `jenkins_data` exposes `plugin_with_version` as a single string (rather than a list of strings as on the `vayucloud_jenkins` resource), and does not expose `id` or `audit_id`.
