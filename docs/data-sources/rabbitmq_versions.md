---
page_title: "vayucloud_rabbitmq_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported RabbitMQ versions supported on VayuCloud PaaS.
---

# vayucloud_rabbitmq_versions

## Overview

Lists the supported **RabbitMQ** versions supported on VayuCloud PaaS for provisioning `vayucloud_rabbitmq` instances.

## Example Usage

```hcl
data "vayucloud_rabbitmq_versions" "available" {}

output "rabbitmq_versions" {
  value = [for v in data.vayucloud_rabbitmq_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported RabbitMQ versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported RabbitMQ version string (for example, `3.13.7`). Pass this value to `vayucloud_rabbitmq.rabbitmq_version`.
