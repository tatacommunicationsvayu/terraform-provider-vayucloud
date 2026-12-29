---
page_title: "vayucloud_mysql Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed MySQL instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_mysql

## Overview

Lists managed **MySQL** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All MySQL Instances

```hcl
data "vayucloud_mysql" "all" {}

output "mysql_endpoints" {
  value = [
    for inst in data.vayucloud_mysql.all.mysql_data : {
      id              = inst.id
      name            = inst.instance_name
      version         = inst.version
      ingress_url     = inst.ingress_url
      read_write_port = inst.read_write_port
      ports           = inst.ports
    }
  ]
}
```

### Filter MySQL Instances by Business Unit and Environment

```hcl
data "vayucloud_mysql" "filtered" {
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

- `mysql_data` (Attributes List) Managed MySQL instances matching the engagement and filters. See [Nested Schema for `mysql_data`](#nestedatt--mysql_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--mysql_data"></a>
### Nested Schema for `mysql_data`

Read-Only:

- `audit_id` (String) Platform audit identifier from instance creation.
- `business_unit` (String) Business unit display name.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `cluster` (String) Hosting Kubernetes cluster name.
- `cpu_limit` (String) Maximum CPU limit allocated to the instance.
- `enable_mysql_backup` (Attributes) External S3-compatible object-store backup configuration for the instance. See [Nested Schema for `mysql_data.enable_mysql_backup`](#nestedatt--mysql_data--enable_mysql_backup).
- `engagement_name` (String) Engagement name.
- `environment` (String) Environment display name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `id` (String) Unique platform identifier (`ciMasterId`) of the MySQL instance.
- `ingress_url` (String) Ingress IP address or URL exposed for connecting to the MySQL instance.
- `instance_flavor` (String) Compute flavor SKU code.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `memory_limit` (String) Maximum memory limit allocated to the instance.
- `ports` (List of String) Service port numbers exposed by the MySQL instance.
- `read_write_port` (String) Service port for MySQL read-write connections (falls back to the first entry in `ports` if `readWritePort` is absent).
- `replicas` (String) Number of MySQL replicas.
- `storage_capacity` (Number) Persistent volume size in GB.
- `username` (String) Administrator username for the MySQL instance.
- `version` (String) Deployed MySQL software version.

<a id="nestedatt--mysql_data--enable_mysql_backup"></a>
### Nested Schema for `mysql_data.enable_mysql_backup`

Read-Only:

- `backup_access_id` (String) Access key ID for the backup object store.
- `backup_access_secret_key` (String, Sensitive) Secret access key for the backup object store.
- `backup_url` (String) Base URL of the backup object store.
- `bucket_name` (String) Name of the backup bucket.
- `retention_days` (String) Number of days backup objects are retained.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
- **Sensitive fields**: `enable_mysql_backup.backup_access_secret_key` is marked sensitive; mark any output exporting the full `mysql_data` list with `sensitive = true`.
