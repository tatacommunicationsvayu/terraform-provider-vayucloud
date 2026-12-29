---
page_title: "vayucloud_mysql_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported MySQL engine versions supported on VayuCloud PaaS.
---

# vayucloud_mysql_versions

## Overview

Lists the supported **MySQL** engine versions supported on VayuCloud PaaS for provisioning `vayucloud_mysql` instances.

## Example Usage

```hcl
data "vayucloud_mysql_versions" "available" {}

output "mysql_versions" {
  value = [for v in data.vayucloud_mysql_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported MySQL engine versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported MySQL version string (for example, `8.0.35`). Pass this value to `vayucloud_mysql.version`.
