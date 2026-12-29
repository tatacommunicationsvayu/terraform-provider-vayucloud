---
page_title: "vayucloud_documentdb_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported compute flavor SKU names for managed DocumentDB instances in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_documentdb_flavors

## Overview

Lists the supported compute flavor SKU codes available for provisioning or resizing managed **DocumentDB** (`vayucloud_documentdb`) instances within the authenticated VayuCloud PaaS engagement.

## Example Usage

```hcl
data "vayucloud_documentdb_flavors" "available" {}

output "documentdb_flavor_names" {
  value = [for f in data.vayucloud_documentdb_flavors.available.flavors : f.name]
}
```

## Schema / Argument Reference

This data source takes no arguments. The engagement is resolved automatically from the configured provider credentials.

### Read-Only

- `flavors` (Attributes List) Supported DocumentDB compute flavors. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported flavor SKU name (for example, `DB.DocumentDB.D4(4-16)`). Pass this value to `vayucloud_documentdb.instance_flavor`.
