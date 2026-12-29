---
page_title: "vayucloud_kafka Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a managed Apache Kafka cluster on VayuCloud PaaS, supporting standalone and High Availability (HA) modes, flavor and storage scaling, platform backups, and engagement tags.
---

# vayucloud_kafka

## Overview

Manages a managed Apache Kafka service on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`). Supports both `standalone` and High Availability (`HA`) deployment modes.

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `configuration_and_storage_capacity.kafka_flavor` (flavor resize)
- `configuration_and_storage_capacity.kafka_type` (upgrade from `standalone` to `HA`; downgrading from `HA` is rejected)
- `configuration_and_storage_capacity.replicas` (replica scaling within mode constraints)
- `configuration_and_storage_capacity.storage_capacity` (persistent disk resize)
- `enable_kafka_backup` (platform-managed backup toggle)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, or `kafka_version` forces resource replacement.

## Example Usage

### High Availability (HA) Kafka Cluster

```hcl
data "vayucloud_kafka_versions" "available" {}
data "vayucloud_kafka_flavors" "available" {}

resource "vayucloud_kafka" "ha" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  kafka_version    = data.vayucloud_kafka_versions.available.versions[0].name # e.g., "4.0.0"

  configuration_and_storage_capacity = {
    kafka_type       = "HA" # Supported values: "HA" or "standalone"
    kafka_flavor     = data.vayucloud_kafka_flavors.available.flavors[0].name # e.g., "DP.Kafka.B4(4-8)"
    password         = var.kafka_password # 8-50 chars: uppercase, lowercase, digit, special char
    replicas         = 3                  # Must be 3 or 5 when kafka_type = "HA"
    storage_capacity = 50
  }

  enable_kafka_backup = "true"

  tags = var.tags
}
```

### Standalone Kafka Instance

```hcl
resource "vayucloud_kafka" "standalone" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  kafka_version    = "4.0.0"

  configuration_and_storage_capacity = {
    kafka_type       = "standalone"
    kafka_flavor     = "DP.Kafka.B4(4-8)"
    password         = var.kafka_password
    replicas         = 1 # Must be 1 for standalone mode (default when omitted)
    storage_capacity = 10
  }

  enable_kafka_backup = "false"
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `configuration_and_storage_capacity` (Attributes) Deployment mode, compute flavor, password, replica count, and persistent storage capacity for Kafka. See [Nested Schema for `configuration_and_storage_capacity`](#nestedatt--configuration_and_storage_capacity).
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_name` (String) Unique deployment name for the Kafka instance within the PaaS namespace. Changing forces replacement.
- `kafka_version` (String) Apache Kafka version to deploy (for example, `4.0.0`). Use `vayucloud_kafka_versions` to list supported versions. Changing forces replacement.

### Optional

- `enable_kafka_backup` (String) Whether platform-managed backup is enabled (`"true"` or `"false"`). Optional and computed; defaults to `"false"` at create when omitted. Can be toggled in place on update.
- `tags` (Attributes List) Engagement tags to associate with the Kafka instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the Kafka instance (`ciMasterId`).
- `ingress_url` (String) Ingress IP address or URL exposed for connecting to the Kafka brokers.
- `ports` (List of String) Service port numbers exposed by the Kafka instance.

<a id="nestedatt--configuration_and_storage_capacity"></a>
### Nested Schema for `configuration_and_storage_capacity`

Required:

- `kafka_flavor` (String) Compute flavor SKU code for the Kafka brokers (for example, `DP.Kafka.B4(4-8)`). Use `vayucloud_kafka_flavors` to list supported values. Can be updated in place.
- `kafka_type` (String) Kafka deployment mode. Supported values are `standalone` and `HA` (case-sensitive). Upgrading from `standalone` to `HA` is supported in place; downgrading from `HA` is rejected.
- `password` (String, Sensitive) Administrator password for the Kafka instance (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and preserved in state across refreshes.

Optional:

- `replicas` (Number) Number of Kafka broker replicas. Optional and computed. Validation rules enforced by the provider:
  - When `kafka_type = "standalone"`: must be `1` (defaults to `1` if omitted).
  - When `kafka_type = "HA"`: must be `3` or `5` when specified (if omitted, the provider sends `1`).
- `storage_capacity` (Number) Persistent volume size in GB. Optional and computed; defaults to `1` at create when `0` or omitted. Can be updated in place.

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Mode and replica dependencies**: `kafka_type` and `replicas` are validated together on both create and update. Explicitly set `replicas = 3` or `replicas = 5` whenever deploying `kafka_type = "HA"`.
- **No HA downgrade**: Transitioning `kafka_type` from `HA` to any other mode is blocked by the provider on update with an error (`Downgrade not allowed from High Availability`).
- **Platform backup cleanup on delete**: On delete, associated platform-managed backup configuration is automatically cleaned up alongside the Kafka instance.
- **Write-only credentials**: `configuration_and_storage_capacity.password` is sent only on create and never returned by the read API. Store it in a sensitive Terraform variable and keep it in configuration after import.

## Import

Existing Kafka instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_kafka.ha 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Because `configuration_and_storage_capacity.password` is write-only, you must provide `password` in your Terraform configuration after importing.

## Additional Notes

- Tags must already exist in the engagement catalog before associating them with a Kafka instance.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
