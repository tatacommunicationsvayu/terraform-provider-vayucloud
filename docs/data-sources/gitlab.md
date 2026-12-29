---
page_title: "vayucloud_gitlab Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed Vayu GitLab Service instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_gitlab

## Overview

Lists managed **Vayu GitLab Service** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All GitLab Instances

```hcl
data "vayucloud_gitlab" "all" {}

output "gitlab_instances" {
  value = [
    for inst in data.vayucloud_gitlab.all.gitlab_data : {
      id          = inst.id
      name        = inst.instance_name
      version     = inst.gitlab_version
      flavor      = inst.instance_flavor
      ingress_url = inst.ingress_url
      backup      = inst.gitlab_backup
    }
  ]
}
```

### Filter GitLab Instances by Business Unit and Environment

```hcl
data "vayucloud_gitlab" "filtered" {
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

- `gitlab_data` (Attributes List) Managed GitLab instances matching the engagement and filters. See [Nested Schema for `gitlab_data`](#nestedatt--gitlab_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--gitlab_data"></a>
### Nested Schema for `gitlab_data`

Read-Only:

- `audit_id` (String) Platform audit identifier from instance creation.
- `business_unit` (String) Business unit display name.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `cluster` (String) Hosting Kubernetes cluster name.
- `cpu_limit` (String) Maximum CPU limit allocated to the instance.
- `engagement_name` (String) Engagement name.
- `environment` (String) Environment display name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `gitlab_backup` (String) Whether automated platform-managed (Commvault) backup is enabled.
- `gitlab_version` (String) Deployed GitLab software version.
- `id` (String) Unique platform identifier (`ciMasterId`) of the GitLab instance.
- `ingress_url` (String) Ingress VIP / URL exposed to access the GitLab web UI and Git endpoints.
- `instance_flavor` (String) Compute flavor SKU code.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `memory_limit` (String) Maximum memory limit allocated to the instance.
- `storage_capacity` (Number) Persistent volume size in GB.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
