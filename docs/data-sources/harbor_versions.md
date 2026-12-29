---
page_title: "vayucloud_harbor_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Harbor / Vayu Container Registry (VCR) versions supported on VayuCloud PaaS.
---

# vayucloud_harbor_versions

## Overview

Lists the supported **Harbor / Vayu Container Registry (VCR)** versions supported on VayuCloud PaaS for provisioning `vayucloud_container_registry` instances.

## Example Usage

```hcl
data "vayucloud_harbor_versions" "available" {}

output "harbor_versions" {
  value = [for v in data.vayucloud_harbor_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported Harbor / VCR versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported Harbor version string (for example, `v2.11.1`). Pass this value to `vayucloud_container_registry.registry_version`.
