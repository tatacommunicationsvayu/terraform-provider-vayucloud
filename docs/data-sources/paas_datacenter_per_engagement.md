---
page_title: "vayucloud_paas_datacenter_per_engagement Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists data centers (portal endpoints) available for the authenticated VayuCloud PaaS engagement, with optional filtering by endpoint_id.
---

# vayucloud_paas_datacenter_per_engagement

## Overview

Lists the data centers (portal endpoints) available to the authenticated VayuCloud PaaS engagement.

Use this data source to discover:

- `datacenters[].id` — numeric portal `endpoint_id` used by PaaS flavor/version/CNI data sources (`vayucloud_gitlab_flavors`, `vayucloud_jenkins_flavors`, `vayucloud_vcr_flavors`, `vayucloud_kubernetes_flavors`, `vayucloud_mysql_flavors`, `vayucloud_kubernetes_versions`, `vayucloud_kubernetes_cni`), and `filters.endpoint_ids` on PaaS list data sources.
- `datacenters[].endpoint_code` — endpoint code string (for example, `EP_V2_BL`) used on `vayucloud_vayu_container_registry.endpoint_code`.

## Example Usage

### List All Data Centers for the Engagement

```hcl
data "vayucloud_paas_datacenter_per_engagement" "all" {}

output "available_datacenters" {
  value = [
    for dc in data.vayucloud_paas_datacenter_per_engagement.all.datacenters : {
      id           = dc.id
      display_name = dc.endpoint_display_name
      code         = dc.endpoint_code
    }
  ]
}
```

### Filter by Endpoint ID

```hcl
data "vayucloud_paas_datacenter_per_engagement" "filtered" {
  filters = {
    endpoint_id = var.endpoint_id
  }
}
```

## Schema / Argument Reference

### Optional

- `filters` (Attributes) Optional filter object to narrow the returned data centers. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `datacenters` (Attributes List) Data centers (endpoints) available for the engagement. See [Nested Schema for `datacenters`](#nestedatt--datacenters).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `endpoint_id` (Number) Numeric portal endpoint ID to filter by. When specified (and non-zero), only the matching data center is returned.

<a id="nestedatt--datacenters"></a>
### Nested Schema for `datacenters`

Read-Only:

- `endpoint_code` (String) Portal endpoint code (for example, `EP_V2_BL`). Use as `endpoint_code` on `vayucloud_vayu_container_registry`.
- `endpoint_display_name` (String) Human-readable display name of the data center / endpoint.
- `id` (Number) Numeric portal endpoint / data center identifier (`endpoint_id`).
