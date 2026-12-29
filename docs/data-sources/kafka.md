---
page_title: "vayucloud_kafka Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed Apache Kafka instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_kafka

## Overview

Lists managed **Apache Kafka** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All Kafka Instances

```hcl
data "vayucloud_kafka" "all" {}

output "kafka_brokers" {
  value = [
    for inst in data.vayucloud_kafka.all.kafka_data : {
      name        = inst.instance_name
      mode        = inst.mode
      version     = inst.kafka_version
      replicas    = inst.replicas
      ingress_url = inst.ingress_url
      ports       = inst.ports
    }
  ]
}
```

### Filter Kafka Instances by Business Unit and Environment

```hcl
data "vayucloud_kafka" "filtered" {
  filters = {
    endpoint_ids      = [var.endpoint_id]
    business_unit_ids = [var.business_unit_id] # Required whenever environment_ids is set
    environment_ids   = [var.environment_id]
  }
}
```

## Schema / Argument Reference

### Optional

- `filters` (Attributes) Optional filters to narrow results by endpoint, business unit, or environment. When `environment_ids` is set, `business_unit_ids` must also be provided. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `kafka_data` (Attributes List) Managed Kafka instances matching the engagement and filters. See [Nested Schema for `kafka_data`](#nestedatt--kafka_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--kafka_data"></a>
### Nested Schema for `kafka_data`

Read-Only:

- `backup` (String) Whether platform-managed (Commvault) backup is enabled (`true` or `false`).
- `business_unit` (String) Business unit display name.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `cluster` (String) Hosting Kubernetes cluster name.
- `cpu_limit` (String) Maximum CPU limit allocated to the instance.
- `engagement_name` (String) Engagement name.
- `environment` (String) Environment display name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `ingress_url` (String) Ingress IP address or URL exposed for connecting to the Kafka brokers.
- `instance_flavor` (String) Compute flavor SKU code.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `kafka_version` (String) Deployed Apache Kafka software version.
- `memory_limit` (String) Maximum memory limit allocated to the instance.
- `mode` (String) Kafka deployment mode (for example, `HA` or `standalone`).
- `ports` (List of String) Service port numbers exposed by the Kafka instance.
- `replicas` (String) Replica count as a string.
- `storage_capacity` (Number) Persistent volume size in GB.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
- **Schema note**: Each entry in `kafka_data` is identified by `instance_name` together with `business_unit_id` and `environment_id`; this data source schema does not expose `id` or `audit_id`.
