---
page_title: "vayucloud_postgres_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported PostgreSQL engine versions supported on VayuCloud PaaS.
---

# vayucloud_postgres_versions

## Overview

Lists the supported **PostgreSQL** engine versions supported on VayuCloud PaaS for provisioning `vayucloud_postgres` instances.

## Example Usage

```hcl
data "vayucloud_postgres_versions" "available" {}

output "postgres_versions" {
  value = [for v in data.vayucloud_postgres_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported PostgreSQL engine versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported PostgreSQL version string (for example, `16`, `15`). Pass this value to `vayucloud_postgres.version`.
