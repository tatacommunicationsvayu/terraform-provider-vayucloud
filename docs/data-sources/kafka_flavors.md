---
page_title: "vayucloud_kafka_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported compute flavor SKU names for managed Apache Kafka instances in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_kafka_flavors

## Overview

Lists the supported compute flavor SKU codes available for provisioning or resizing managed **Apache Kafka** (`vayucloud_kafka`) instances within the authenticated VayuCloud PaaS engagement.

## Example Usage

```hcl
data "vayucloud_kafka_flavors" "available" {}

output "kafka_flavor_names" {
  value = [for f in data.vayucloud_kafka_flavors.available.flavors : f.name]
}
```

## Schema / Argument Reference

This data source takes no arguments. The engagement is resolved automatically from the configured provider credentials.

### Read-Only

- `flavors` (Attributes List) Supported Apache Kafka compute flavors. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `name` (String) Supported flavor SKU name (for example, `DP.Kafka.B4(4-8)`). Pass this value to `vayucloud_kafka.configuration_and_storage_capacity.kafka_flavor`.
