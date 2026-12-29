---
page_title: "vayucloud_opensearch_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported compute flavor SKU names for managed OpenSearch instances in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_opensearch_flavors

## Overview

Lists the supported compute flavor SKU codes available for provisioning or resizing managed **OpenSearch** (`vayucloud_opensearch`) instances within the authenticated VayuCloud PaaS engagement.

## Example Usage

```hcl
data "vayucloud_opensearch_flavors" "available" {}

output "opensearch_flavor_names" {
  value = [for f in data.vayucloud_opensearch_flavors.available.flavors : f.name]
}
```

## Schema / Argument Reference

This data source takes no arguments. The engagement is resolved automatically from the configured provider credentials.

### Read-Only

- `flavors` (Attributes List) Supported OpenSearch compute flavors. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported flavor SKU name (for example, `VJS.A8`). Pass this value to `vayucloud_opensearch.instance_flavor`.
