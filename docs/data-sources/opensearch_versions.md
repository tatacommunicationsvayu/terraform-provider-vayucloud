---
page_title: "vayucloud_opensearch_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported OpenSearch engine versions supported on VayuCloud PaaS.
---

# vayucloud_opensearch_versions

## Overview

Lists the supported **OpenSearch** engine versions supported on VayuCloud PaaS for provisioning `vayucloud_opensearch` instances.

## Example Usage

```hcl
data "vayucloud_opensearch_versions" "available" {}

output "opensearch_versions" {
  value = [for v in data.vayucloud_opensearch_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported OpenSearch engine versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported OpenSearch version string (for example, `2.15.0`). Pass this value to `vayucloud_opensearch.opensearch_version`.
