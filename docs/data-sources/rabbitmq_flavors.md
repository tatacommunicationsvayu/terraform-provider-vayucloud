---
page_title: "vayucloud_rabbitmq_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported compute flavor SKU names for managed RabbitMQ instances in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_rabbitmq_flavors

## Overview

Lists the supported compute flavor SKU codes available for provisioning or resizing managed **RabbitMQ** (`vayucloud_rabbitmq`) instances within the authenticated VayuCloud PaaS engagement.

## Example Usage

```hcl
data "vayucloud_rabbitmq_flavors" "available" {}

output "rabbitmq_flavor_names" {
  value = [for f in data.vayucloud_rabbitmq_flavors.available.flavors : f.name]
}
```

## Schema / Argument Reference

This data source takes no arguments. The engagement is resolved automatically from the configured provider credentials.

### Read-Only

- `flavors` (Attributes List) Supported RabbitMQ compute flavors. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported flavor SKU name (for example, `VJS.A8(8-8)`). Pass this value to `vayucloud_rabbitmq.instance_flavor`.
