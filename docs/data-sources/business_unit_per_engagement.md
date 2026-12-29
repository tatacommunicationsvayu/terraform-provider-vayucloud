---
page_title: "vayucloud_business_unit_per_engagement Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists business units available for the authenticated VayuCloud PaaS engagement, with optional filtering by portal endpoint IDs.
---

# vayucloud_business_unit_per_engagement

## Overview

Lists the **business units** available for the authenticated VayuCloud PaaS engagement across its data center endpoints.

Use `business_units[].id` to discover numeric `business_unit_id` values required by PaaS resources (`vayucloud_postgres`, `vayucloud_mysql`, `vayucloud_documentdb`, `vayucloud_redis`, `vayucloud_kafka`, `vayucloud_rabbitmq`, `vayucloud_opensearch`, `vayucloud_gitlab`, `vayucloud_jenkins`, `vayucloud_container_registry`, `vayucloud_kubernetes_cluster`) and by `filters.business_unit_ids` on PaaS list data sources and `vayucloud_environments_per_engagement`.

## Example Usage

### List All Business Units for the Engagement

```hcl
data "vayucloud_business_unit_per_engagement" "all" {}

output "business_units" {
  value = [
    for bu in data.vayucloud_business_unit_per_engagement.all.business_units : {
      id          = bu.id
      name        = bu.name
      endpoint_id = bu.endpoint_id
    }
  ]
}
```

### Filter by Endpoint ID

```hcl
data "vayucloud_business_unit_per_engagement" "by_endpoint" {
  filters = {
    endpoint_ids      = [var.endpoint_id]
  }
}
```

## Schema / Argument Reference

### Optional

- `filters` (Attributes) Optional filter object to narrow business units by portal endpoint IDs. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `business_units` (Attributes List) Business units available for the engagement. See [Nested Schema for `business_units`](#nestedatt--business_units).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `endpoint_ids` (List of Number) Portal endpoint / data center IDs to query (same numeric IDs as `vayucloud_paas_datacenter_per_engagement` `datacenters[].id`). When omitted or empty, all endpoints in the engagement are queried.

<a id="nestedatt--business_units"></a>
### Nested Schema for `business_units`

Read-Only:

- `endpoint_id` (Number) Numeric portal endpoint / data center ID associated with this business unit.
- `id` (Number) Numeric business unit identifier (`business_unit_id`). Pass this value to PaaS resources and data source filters.
- `name` (String) Human-readable display name of the business unit.
