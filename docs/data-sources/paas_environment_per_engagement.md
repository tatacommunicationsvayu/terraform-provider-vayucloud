---
page_title: "vayucloud_environments_per_engagement Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists environments grouped by business unit for the authenticated VayuCloud PaaS engagement, with optional filtering by endpoint IDs and business unit IDs.
---

# vayucloud_environments_per_engagement

## Overview

Lists the PaaS **environments** grouped by **business unit** for the authenticated VayuCloud PaaS engagement.

Use `environments[].environments[].id` to discover numeric `environment_id` values required by PaaS resources (`vayucloud_postgres`, `vayucloud_mysql`, `vayucloud_documentdb`, `vayucloud_redis`, `vayucloud_kafka`, `vayucloud_rabbitmq`, `vayucloud_opensearch`, `vayucloud_gitlab`, `vayucloud_jenkins`, `vayucloud_container_registry`, `vayucloud_kubernetes_cluster`), `vayucloud_paas_zone_by_environment`, and `filters.environment_ids` on PaaS list data sources.

## Example Usage

### List All Environments Grouped by Business Unit

```hcl
data "vayucloud_environments_per_engagement" "all" {}

output "environments_by_bu" {
  value = [
    for bu in data.vayucloud_environments_per_engagement.all.environments : {
      business_unit_id   = bu.id
      business_unit_name = bu.business_unit
      environments       = bu.environments
    }
  ]
}
```

### Filter by Endpoint ID and Business Unit ID

```hcl
data "vayucloud_environments_per_engagement" "filtered" {
  filters = {
    endpoint_ids      = [var.endpoint_id]
    business_unit_ids = [var.business_unit_id]
  }
}
```

## Schema / Argument Reference

### Optional

- `filters` (Attributes) Optional filter object to scope results by portal endpoint IDs and/or business unit IDs. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `environments` (Attributes List) Business units and their associated environments. See [Nested Schema for `environments`](#nestedatt--environments).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results to specific business unit IDs (discover with `vayucloud_business_unit_per_engagement`).
- `endpoint_ids` (List of Number) Filter results to specific portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted or empty, all endpoints in the engagement are queried.

<a id="nestedatt--environments"></a>
### Nested Schema for `environments`

Read-Only:

- `business_unit` (String) Name of the business unit.
- `environments` (Attributes List) Environments belonging to this business unit. See [Nested Schema for `environments.environments`](#nestedatt--environments--environments).
- `id` (Number) Numeric identifier of the business unit.

<a id="nestedatt--environments--environments"></a>
### Nested Schema for `environments.environments`

Read-Only:

- `id` (Number) Numeric environment identifier (`environment_id`). Pass this value to PaaS resources and `vayucloud_paas_zone_by_environment`.
- `name` (String) Display name of the environment (for example, `Development`, `Production`).
