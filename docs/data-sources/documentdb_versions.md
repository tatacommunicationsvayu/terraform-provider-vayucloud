---
page_title: "vayucloud_documentdb_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported DocumentDB engine versions supported on VayuCloud PaaS.
---

# vayucloud_documentdb_versions

## Overview

Lists the supported **DocumentDB** engine versions supported on VayuCloud PaaS for provisioning `vayucloud_documentdb` instances.

## Example Usage

```hcl
data "vayucloud_documentdb_versions" "available" {}

output "documentdb_versions" {
  value = [for v in data.vayucloud_documentdb_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported DocumentDB engine versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported DocumentDB version string (for example, `1.14.0`). Pass this value to `vayucloud_documentdb.version`.
