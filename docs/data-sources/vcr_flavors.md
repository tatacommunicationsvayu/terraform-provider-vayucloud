---
page_title: "vayucloud_vcr_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Vayu Container Registry (VCR) storage catalog entries, IOPS tiers, and pricing models for a data center endpoint in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_vcr_flavors

## Overview

Lists supported **Vayu Container Registry (VCR)** storage catalog entries, storage SKUs, IOPS tiers, and pricing models for a specified data center `endpoint_id` within the authenticated VayuCloud PaaS engagement.

Use this data source when selecting a storage class for `vayucloud_vayu_container_registry`.

## Example Usage

```hcl
data "vayucloud_vcr_flavors" "available" {
  endpoint_id = var.endpoint_id
}

output "vcr_storage_catalog" {
  value = [
    for f in data.vayucloud_vcr_flavors.available.flavors : {
      name            = f.name
      pricing_models  = [for p in f.pricing_model : p.name]
      storage_options = f.storage_options
    }
  ]
}
```

## Schema / Argument Reference

### Required

- `endpoint_id` (Number) Portal endpoint / data center identifier. Discover valid IDs with `vayucloud_paas_datacenter_per_engagement` (`datacenters[].id`).

### Read-Only

- `flavors` (Attributes List) Supported VCR storage catalog entries and pricing models. When the platform returns storage options without separate compute flavors, each storage option is mapped into a `flavors` entry. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Storage catalog SKU or display name.
- `pricing_model` (Attributes List) Supported pricing models for this entry. See [Nested Schema for `flavors.pricing_model`](#nestedatt--flavors--pricing_model).
- `storage_options` (Attributes List) Detailed storage option entries including IOPS tier and SKU name. See [Nested Schema for `flavors.storage_options`](#nestedatt--flavors--storage_options).

<a id="nestedatt--flavors--pricing_model"></a>
### Nested Schema for `flavors.pricing_model`

Read-Only:

- `description` (String) Human-readable label for the pricing model.
- `name` (String) Pricing model value.

<a id="nestedatt--flavors--storage_options"></a>
### Nested Schema for `flavors.storage_options`

Read-Only:

- `description` (String) Storage option display name (for example, `IOPS 1`).
- `iops` (String) IOPS tier string associated with the storage option.
- `name` (String) Storage SKU code.
- `pricing_model` (Attributes List) Supported pricing models for this storage option. See [Nested Schema for `flavors.storage_options.pricing_model`](#nestedatt--flavors--storage_options--pricing_model).

<a id="nestedatt--flavors--storage_options--pricing_model"></a>
### Nested Schema for `flavors.storage_options.pricing_model`

Read-Only:

- `description` (String) Human-readable label for the pricing model.
- `name` (String) Pricing model value.
