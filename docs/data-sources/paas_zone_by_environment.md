---
page_title: "vayucloud_paas_zone_by_environment Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists network zones (gateways) available within a VayuCloud PaaS environment for configuring VKS clusters and zone-scoped lookups.
---

# vayucloud_paas_zone_by_environment

## Overview

Lists the PaaS network **zones** (gateways) belonging to a given `environment_id`.

Use `zones[].zone_id` when configuring:

- `vayucloud_kubernetes_cluster.zone_id`
- `vayucloud_paas_zone_os_lookup.zone_id`
- `vayucloud_kubernetes_add_ons.zone_id`

## Example Usage

```hcl
data "vayucloud_paas_zone_by_environment" "zones" {
  environment_id = var.environment_id
}

output "available_zones" {
  value = [
    for z in data.vayucloud_paas_zone_by_environment.zones.zones : {
      id   = z.zone_id
      name = z.zone_name
    }
  ]
}
```

## Schema / Argument Reference

### Required

- `environment_id` (Number) Numeric environment identifier. Discover valid IDs with `vayucloud_environments_per_engagement` (`environments[].environments[].id`).

### Read-Only

- `zones` (Attributes List) Zones available within the specified environment. See [Nested Schema for `zones`](#nestedatt--zones).

<a id="nestedatt--zones"></a>
### Nested Schema for `zones`

Read-Only:

- `zone_id` (Number) Numeric zone identifier.
- `zone_name` (String) Human-readable zone name.
