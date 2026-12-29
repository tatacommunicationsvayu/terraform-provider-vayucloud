---
page_title: "vayucloud_container_registry Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists dedicated cluster-hosted Harbor Container Registry instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_container_registry

## Overview

Lists dedicated, cluster-hosted **Container Registry** instances (powered by Harbor) within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

> **Note:** To list shared multi-tenant Vayu Container Registry (VCR) Harbor projects instead, use the `vayucloud_vayu_container_registry` data source.

## Example Usage

### List All Dedicated Container Registry Instances

```hcl
data "vayucloud_container_registry" "all" {}

output "container_registries" {
  value = [
    for inst in data.vayucloud_container_registry.all.container_registry_data : {
      id               = inst.id
      name             = inst.instance_name
      version          = inst.registry_version
      storage_capacity = inst.storage_capacity
      backup           = inst.container_registry_backup
    }
  ]
}
```

### Filter Container Registry Instances by Business Unit and Environment

```hcl
data "vayucloud_container_registry" "filtered" {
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

- `container_registry_data` (Attributes List) Managed container registry instances matching the engagement and filters. See [Nested Schema for `container_registry_data`](#nestedatt--container_registry_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--container_registry_data"></a>
### Nested Schema for `container_registry_data`

Read-Only:

- `audit_id` (String) Platform audit identifier from instance creation.
- `business_unit` (String) Business unit display name.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `cluster` (String) Hosting Kubernetes cluster name.
- `container_registry_backup` (String) Whether automated platform-managed (Commvault) backup is enabled (`true` or `false`).
- `cpu_limit` (String) Maximum CPU limit allocated to the instance.
- `engagement_name` (String) Engagement name.
- `environment` (String) Environment display name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `id` (String) Unique platform identifier (`ciMasterId`) of the container registry instance.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `memory_limit` (String) Maximum memory limit allocated to the instance.
- `registry_version` (String) Deployed Harbor container registry version.
- `storage_capacity` (Number) Persistent volume size in GB.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
