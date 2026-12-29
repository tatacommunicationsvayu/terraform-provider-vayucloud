---
page_title: "vayucloud_postgres Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed PostgreSQL instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_postgres

## Overview

Lists managed **PostgreSQL** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All PostgreSQL Instances in the Engagement

```hcl
data "vayucloud_postgres" "all" {}

output "postgres_instances" {
  value = [
    for inst in data.vayucloud_postgres.all.postgres_data : {
      id              = inst.id
      name            = inst.instance_name
      version         = inst.version
      ingress_url     = inst.ingress_url
      read_write_port = inst.read_write_port
      read_port       = inst.read_port
    }
  ]
}
```

### Filter PostgreSQL Instances by Business Unit and Environment

```hcl
data "vayucloud_postgres" "filtered" {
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

- `postgres_data` (Attributes List) Managed PostgreSQL instances matching the engagement and filters. See [Nested Schema for `postgres_data`](#nestedatt--postgres_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--postgres_data"></a>
### Nested Schema for `postgres_data`

Read-Only:

- `audit_id` (String) Platform audit identifier from instance creation.
- `business_unit` (String) Business unit display name.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `cluster` (String) Hosting Kubernetes cluster name.
- `cpu_limit` (String) Maximum CPU limit allocated to the instance.
- `enable_postgres_backup` (Attributes) External S3-compatible object-store backup configuration for the instance. See [Nested Schema for `postgres_data.enable_postgres_backup`](#nestedatt--postgres_data--enable_postgres_backup).
- `engagement_name` (String) Engagement name.
- `environment` (String) Environment display name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `id` (String) Unique platform identifier (`ciMasterId`) of the PostgreSQL instance.
- `ingress_url` (String) Ingress IP address or URL exposed for connecting to the PostgreSQL instance.
- `instance_flavor` (String) Compute flavor SKU code.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `memory_limit` (String) Maximum memory limit allocated to the instance.
- `read_port` (String) Service port for read-only PostgreSQL connections.
- `read_write_port` (String) Service port for read-write PostgreSQL connections.
- `replicas` (String) Number of PostgreSQL replicas.
- `storage_capacity` (Number) Persistent volume size in GB.
- `username` (String) Administrator username for the PostgreSQL instance.
- `version` (String) Deployed PostgreSQL software version.

<a id="nestedatt--postgres_data--enable_postgres_backup"></a>
### Nested Schema for `postgres_data.enable_postgres_backup`

Read-Only:

- `backup_access_id` (String) Access key ID for the backup object store.
- `backup_access_secret_key` (String, Sensitive) Secret access key for the backup object store.
- `backup_url` (String) Base URL of the backup object store.
- `bucket_name` (String) Name of the backup bucket.
- `retention_days` (String) Number of days backup objects are retained.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
- **Sensitive fields**: `enable_postgres_backup.backup_access_secret_key` is marked sensitive; if outputting the entire `postgres_data` object, mark the Terraform output `sensitive = true`.
