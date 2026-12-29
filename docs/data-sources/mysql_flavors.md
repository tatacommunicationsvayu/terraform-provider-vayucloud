---
page_title: "vayucloud_mysql_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported compute flavor SKU names for managed MySQL instances in the authenticated VayuCloud PaaS engagement, with an optional endpoint_id filter.
---

# vayucloud_mysql_flavors

## Overview

Lists the supported compute flavor SKU codes available for provisioning or resizing managed **MySQL** (`vayucloud_mysql`) instances within the authenticated VayuCloud PaaS engagement. Optionally accepts `endpoint_id` to scope flavor lookup to a specific data center.

## Example Usage

### List MySQL Flavors for the Engagement

```hcl
data "vayucloud_mysql_flavors" "available" {}

output "mysql_flavor_names" {
  value = [for f in data.vayucloud_mysql_flavors.available.flavors : f.name]
}
```

### List MySQL Flavors for a Specific Endpoint

```hcl
data "vayucloud_mysql_flavors" "by_endpoint" {
  endpoint_id = var.endpoint_id
}
```

## Schema / Argument Reference

### Optional

- `endpoint_id` (Number) Optional portal endpoint / data center ID (discover with `vayucloud_paas_datacenter_per_engagement`) to scope flavor lookup to a specific data center.

### Read-Only

- `flavors` (Attributes List) Supported MySQL compute flavors. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported flavor SKU name (for example, `MySQL.B2(2-4)`). Pass this value to `vayucloud_mysql.instance_flavor`.
