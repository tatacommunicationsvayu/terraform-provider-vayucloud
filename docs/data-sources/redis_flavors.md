---
page_title: "vayucloud_redis_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported compute flavor SKU names for managed Redis instances in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_redis_flavors

## Overview

Lists the supported compute flavor SKU codes available for provisioning or resizing managed **Redis** (`vayucloud_redis`) instances within the authenticated VayuCloud PaaS engagement.

## Example Usage

```hcl
data "vayucloud_redis_flavors" "available" {}

output "redis_flavor_names" {
  value = [for f in data.vayucloud_redis_flavors.available.flavors : f.name]
}
```

## Schema / Argument Reference

This data source takes no arguments. The engagement is resolved automatically from the configured provider credentials.

### Read-Only

- `flavors` (Attributes List) Supported Redis compute flavors. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported flavor SKU name (for example, `DP.Redis.B4(4-8)`). Pass this value to `vayucloud_redis.configuration_and_storage_capacity.redis_flavor`.
