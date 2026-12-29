---
page_title: "vayucloud_redis Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed Redis instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_redis

## Overview

Lists managed **Redis** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All Redis Instances

```hcl
data "vayucloud_redis" "all" {}

output "redis_instances" {
  value = [
    for inst in data.vayucloud_redis.all.redis_data : {
      id         = inst.id
      name       = inst.instance_name
      type       = inst.redis_type
      version    = inst.redis_version
      access_url = inst.access_url
      ports      = inst.ports
    }
  ]
}
```

### Filter Redis Instances by Business Unit and Environment

```hcl
data "vayucloud_redis" "filtered" {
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

- `redis_data` (Attributes List) Managed Redis instances matching the engagement and filters. See [Nested Schema for `redis_data`](#nestedatt--redis_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--redis_data"></a>
### Nested Schema for `redis_data`

Read-Only:

- `access_url` (String) Redis access URL / ingress endpoint exposed for external connections.
- `audit_id` (String) Platform audit identifier from instance creation.
- `business_unit` (String) Business unit display name.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `cluster` (String) Hosting Kubernetes cluster name.
- `configuration_and_storage_capacity` (Attributes) Sizing, flavor, and replica configuration of the Redis instance. See [Nested Schema for `redis_data.configuration_and_storage_capacity`](#nestedatt--redis_data--configuration_and_storage_capacity).
- `engagement_name` (String) Engagement name.
- `environment` (String) Environment display name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `id` (String) Unique platform identifier (`ciMasterId`) of the Redis instance.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `ports` (List of String) Service port numbers exposed by the Redis instance.
- `redis_type` (String) Redis deployment mode (for example, `standalone` or `cluster`).
- `redis_version` (String) Deployed Redis software version.

<a id="nestedatt--redis_data--configuration_and_storage_capacity"></a>
### Nested Schema for `redis_data.configuration_and_storage_capacity`

Read-Only:

- `redis_flavor` (String) Compute flavor SKU code.
- `redis_replica` (Number) Number of Redis replicas.
- `storage_capacity` (Number) Persistent volume size in GB.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
- **Credentials omitted**: Administrator passwords are never returned by the list API and are not exposed on this data source.
