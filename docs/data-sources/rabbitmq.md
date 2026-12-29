---
page_title: "vayucloud_rabbitmq Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed RabbitMQ instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_rabbitmq

## Overview

Lists managed **RabbitMQ** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All RabbitMQ Instances

```hcl
data "vayucloud_rabbitmq" "all" {}

output "rabbitmq_instances" {
  value = [
    for inst in data.vayucloud_rabbitmq.all.rabbitmq_data : {
      id              = inst.id
      name            = inst.instance_name
      deployment_type = inst.deployment_type
      version         = inst.rabbitmq_version
      ingress_url     = inst.ingress_url
      dashboard_url   = inst.url
      ports           = inst.ports
    }
  ]
}
```

### Filter RabbitMQ Instances by Business Unit and Environment

```hcl
data "vayucloud_rabbitmq" "filtered" {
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

- `rabbitmq_data` (Attributes List) Managed RabbitMQ instances matching the engagement and filters. See [Nested Schema for `rabbitmq_data`](#nestedatt--rabbitmq_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--rabbitmq_data"></a>
### Nested Schema for `rabbitmq_data`

Read-Only:

- `audit_id` (String) Platform audit identifier from instance creation.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `deployment_type` (String) RabbitMQ deployment topology (`Standalone` or `HA`).
- `engagement_name` (String) Engagement name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `id` (String) Unique platform identifier (`ciMasterId`) of the RabbitMQ instance.
- `ingress_url` (String) Ingress IP address or URL exposed for RabbitMQ client connections.
- `instance_flavor` (String) Compute flavor SKU code.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `ports` (List of String) Service port numbers exposed by the RabbitMQ instance.
- `rabbitmq_backup` (String) Normalized platform backup flag (`true` or `false`).
- `rabbitmq_version` (String) Deployed RabbitMQ software version.
- `replicas` (Number) Number of RabbitMQ replicas.
- `storage_capacity` (Number) Persistent volume size in GB.
- `url` (String) RabbitMQ management dashboard URL returned by the platform.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
