---
page_title: "vayucloud_redis_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Redis engine versions supported on VayuCloud PaaS.
---

# vayucloud_redis_versions

## Overview

Lists the supported **Redis** engine versions supported on VayuCloud PaaS for provisioning `vayucloud_redis` instances.

## Example Usage

```hcl
data "vayucloud_redis_versions" "available" {}

output "redis_versions" {
  value = [for v in data.vayucloud_redis_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported Redis engine versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported Redis version string (for example, `7.2.4`). Pass this value to `vayucloud_redis.redis_version`.
