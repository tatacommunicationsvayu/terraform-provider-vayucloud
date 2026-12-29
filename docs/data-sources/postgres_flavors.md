---
page_title: "vayucloud_postgres_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported compute flavor SKU names for managed PostgreSQL instances in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_postgres_flavors

## Overview

Lists the supported compute flavor SKU codes available for provisioning or resizing managed **PostgreSQL** (`vayucloud_postgres`) instances within the authenticated VayuCloud PaaS engagement.

## Example Usage

```hcl
data "vayucloud_postgres_flavors" "available" {}

output "postgres_flavor_names" {
  value = [for f in data.vayucloud_postgres_flavors.available.flavors : f.name]
}
```

## Schema / Argument Reference

This data source takes no arguments. The engagement is resolved automatically from the configured provider credentials.

### Read-Only

- `flavors` (Attributes List) Supported PostgreSQL compute flavors. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported flavor SKU name (for example, `PostgreSQL.B2(2-4)`). Pass this value to `vayucloud_postgres.instance_flavor`.
