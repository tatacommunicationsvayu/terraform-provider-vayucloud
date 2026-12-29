---
page_title: "vayucloud_jenkins Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a Vayu Jenkins Service instance on VayuCloud PaaS, including Jenkins version, plugin configuration, compute flavor, persistent storage, platform backups, and engagement tags.
---

# vayucloud_jenkins

## Overview

Manages a **Vayu Jenkins Service** instance on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`). Vayu Jenkins provides a fully managed Jenkins-as-a-Service environment for automated CI/CD pipelines, distributed builds, credential storage, plugin extensibility, and built-in Prometheus/Grafana observability.

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `instance_flavor` (compute flavor resize)
- `storage_capacity` (persistent storage expansion)
- `plugin_with_version` (adding or removing Jenkins plugins)
- `jenkins_backup` (platform-managed backup toggle for jobs, configurations, and plugins)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, `jenkins_version`, `pricing_model`, or `storage_flavor` forces resource replacement.

## Example Usage

### Managed Jenkins Instance with Plugins and Backup

```hcl
data "vayucloud_jenkins_versions" "available" {}

data "vayucloud_jenkins_flavors" "available" {
  endpoint_id = var.endpoint_id
}

data "vayucloud_jenkins_plugins" "available" {}

resource "vayucloud_jenkins" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  jenkins_version  = data.vayucloud_jenkins_versions.available.versions[0].name # e.g., "2.541.3"

  # Discover valid compute flavors, pricing models, and storage SKUs with vayucloud_jenkins_flavors
  instance_flavor  = data.vayucloud_jenkins_flavors.available.flavors[0].name # e.g., "VJS.WN.B16.OLU(16-32)"
  pricing_model    = "reserved_3m"                                                     # e.g., "hourly", "reserved_1", "reserved_3m"
  storage_flavor   = "VJS.ST"
  storage_capacity = 20 # Persistent volume size in GB

  # Discover supported plugin entries using vayucloud_jenkins_plugins
  plugin_with_version = [
    "python",
  ]

  # Enable automated backup for Jenkins jobs, configurations, and plugins
  jenkins_backup = "true"

  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `environment_id` (Number) Environment identifier within the business unit (for example, Dev, UAT, Prod). Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_flavor` (String) Compute flavor SKU code defining CPU and memory resources for the Jenkins controller (for example, `VJS.WN.B16.OLU(16-32)`). Use `vayucloud_jenkins_flavors` to list supported values. Can be updated in place.
- `instance_name` (String) Unique deployment name for the Jenkins instance within the PaaS namespace. Changing forces replacement.
- `jenkins_version` (String) Jenkins software version to deploy (for example, `2.541.3`). Use `vayucloud_jenkins_versions` to list supported versions. Changing forces replacement.
- `plugin_with_version` (List of String) List of Jenkins plugins to install (typically in `plugin:version` format or catalog plugin name as returned by `vayucloud_jenkins_plugins`). Sent as a comma-separated list to the platform API and can be updated in place.
- `pricing_model` (String) Pricing model for compute and persistent storage (for example, `reserved_1` or `reserved_3m`). Discover supported values from `vayucloud_jenkins_flavors` (`pricing_model[].name`). Create-only; applied to both compute and persistent storage. Changing forces replacement.
- `storage_capacity` (Number) Persistent volume size in GB for storing Jenkins configurations, job history, build artifacts, and logs. Can be updated in place.
- `storage_flavor` (String) Storage SKU for the Jenkins persistent volume (for example, `VJS.ST`). Discover supported values from `vayucloud_jenkins_flavors` (`storage_options[].name`). Create-only. Changing forces replacement.

### Optional

- `jenkins_backup` (String) Whether automated platform-managed backup is enabled (`"true"` or `"false"`) for Jenkins jobs, configurations, and plugins. Optional and computed; defaults to `"false"` at create when omitted. Can be toggled in place on update.
- `tags` (Attributes List) Engagement tags to associate with the Jenkins instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the Jenkins instance (`ciMasterId`).
- `ingress_url` (String) Ingress VIP / URL exposed to access the Jenkins web dashboard over the network.

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Pre-installed default plugins**: Per Vayu Jenkins documentation, managed Jenkins instances come pre-configured with essential plugins including `workflow-job`, `workflow-aggregator`, `job-dsl`, `git`, `kubernetes`, `docker-plugin`, `kubernetes-credentials-provider`, `configuration-as-code` (JCasC), `prometheus`, and `thinBackup`. Use `plugin_with_version` (backed by `vayucloud_jenkins_plugins`) to install and manage additional plugins.
- **Single-replica deployment**: On create, the provider always provisions Jenkins with `replicas = "1"`.
- **Pricing and storage SKU discovery**: Query `vayucloud_jenkins_flavors` for your target `endpoint_id` to retrieve valid `instance_flavor`, `pricing_model`, and `storage_flavor` values. `pricing_model` and `storage_flavor` cannot be changed in place and force replacement.
- **Backup cleanup on delete**: On delete, associated platform-managed backup resources are automatically cleaned up alongside the Jenkins instance.

## Import

Existing Jenkins instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_jenkins.example 500456
```

Import sets `id` and refreshes all attributes from the platform API.

## Additional Notes

- Use the computed `ingress_url` to access the Jenkins dashboard and manage jobs, pipelines, and credentials.
- Instance metrics and pipeline build performance can be monitored via Prometheus/Grafana under the Jenkins instance **Observability** tab in the Vayu Cloud portal.
- Tags must already exist in the engagement tag catalog before associating them with a Jenkins instance.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
