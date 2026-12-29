---
page_title: "vayucloud_gitlab_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Vayu GitLab Service compute flavors, pricing models, and persistent storage options for a data center endpoint in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_gitlab_flavors

## Overview

Lists supported **Vayu GitLab Service** (`vayucloud_gitlab`) compute flavors, pricing models, and persistent storage SKU options for a specified data center `endpoint_id` within the authenticated VayuCloud PaaS engagement.

Use this data source to discover valid values for `vayucloud_gitlab.instance_flavor`, `vayucloud_gitlab.pricing_model`, and `vayucloud_gitlab.storage_flavor`.

## Example Usage

```hcl
data "vayucloud_gitlab_flavors" "available" {
  endpoint_id = var.endpoint_id
}

output "gitlab_catalog" {
  value = [
    for f in data.vayucloud_gitlab_flavors.available.flavors : {
      flavor          = f.name
      pricing_models  = [for p in f.pricing_model : p.name]
      storage_flavors = [for s in f.storage_options : s.name]
    }
  ]
}
```

## Schema / Argument Reference

### Required

- `endpoint_id` (Number) Portal endpoint / data center identifier. Discover valid IDs with `vayucloud_paas_datacenter_per_engagement` (`datacenters[].id`).

### Read-Only

- `flavors` (Attributes List) Supported GitLab compute flavors with pricing models and storage options. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported compute flavor SKU name (for example, `VGS.B16(16-32)`). Pass to `vayucloud_gitlab.instance_flavor`.
- `pricing_model` (Attributes List) Supported billing / pricing models for this compute flavor. See [Nested Schema for `flavors.pricing_model`](#nestedatt--flavors--pricing_model).
- `storage_options` (Attributes List) Supported persistent volume storage SKUs and pricing models. See [Nested Schema for `flavors.storage_options`](#nestedatt--flavors--storage_options).

<a id="nestedatt--flavors--pricing_model"></a>
### Nested Schema for `flavors.pricing_model`

Read-Only:

- `description` (String) Human-readable label for the pricing model.
- `name` (String) Pricing model value (for example, `hourly`, `reserved_1`). Pass to `vayucloud_gitlab.pricing_model`.

<a id="nestedatt--flavors--storage_options"></a>
### Nested Schema for `flavors.storage_options`

Read-Only:

- `description` (String) Storage option display name.
- `iops` (String) IOPS tier associated with the storage SKU.
- `name` (String) Storage SKU code (for example, `VGS.ST`). Pass to `vayucloud_gitlab.storage_flavor`.
- `pricing_model` (Attributes List) Supported pricing models for this storage option. See [Nested Schema for `flavors.storage_options.pricing_model`](#nestedatt--flavors--storage_options--pricing_model).

<a id="nestedatt--flavors--storage_options--pricing_model"></a>
### Nested Schema for `flavors.storage_options.pricing_model`

Read-Only:

- `description` (String) Human-readable label for the pricing model.
- `name` (String) Pricing model value.
