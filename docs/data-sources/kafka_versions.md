---
page_title: "vayucloud_kafka_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Apache Kafka versions supported on VayuCloud PaaS.
---

# vayucloud_kafka_versions

## Overview

Lists the supported **Apache Kafka** versions supported on VayuCloud PaaS for provisioning `vayucloud_kafka` instances.

## Example Usage

```hcl
data "vayucloud_kafka_versions" "available" {}

output "kafka_versions" {
  value = [for v in data.vayucloud_kafka_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported Apache Kafka versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported Kafka version string (for example, `3.7.0`). Pass this value to `vayucloud_kafka.kafka_version`.
