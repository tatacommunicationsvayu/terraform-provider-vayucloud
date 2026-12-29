---
page_title: "vayucloud_opensearch Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists managed OpenSearch instances in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint, business unit, and environment.
---

# vayucloud_opensearch

## Overview

Lists managed **OpenSearch** instances within the authenticated VayuCloud PaaS engagement. You can query all instances across the engagement or narrow results using optional `filters` (`endpoint_ids`, `business_unit_ids`, and `environment_ids`).

## Example Usage

### List All OpenSearch Instances

```hcl
data "vayucloud_opensearch" "all" {}

output "opensearch_instances" {
  value = [
    for inst in data.vayucloud_opensearch.all.opensearch_data : {
      id          = inst.id
      name        = inst.instance_name
      version     = inst.opensearch_version
      replicas    = inst.replicas
      ingress_url = inst.ingress_url
      ports       = inst.ports
    }
  ]
}
```

### Filter OpenSearch Instances by Business Unit and Environment

```hcl
data "vayucloud_opensearch" "filtered" {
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

- `opensearch_data` (Attributes List) Managed OpenSearch instances matching the engagement and filters. See [Nested Schema for `opensearch_data`](#nestedatt--opensearch_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`). **Required whenever `environment_ids` is specified.**
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`). Requires `business_unit_ids` to be set.

<a id="nestedatt--opensearch_data"></a>
### Nested Schema for `opensearch_data`

Read-Only:

- `audit_id` (String) Platform audit identifier from instance creation.
- `business_unit_id` (Number) Business unit identifier parsed from the instance namespace.
- `engagement_name` (String) Engagement name.
- `environment_id` (Number) Environment identifier parsed from the instance namespace.
- `id` (String) Unique platform identifier (`ciMasterId`) of the OpenSearch instance.
- `ingress_url` (String) Ingress IP address or URL exposed for connecting to the OpenSearch cluster.
- `instance_flavor` (String) Compute flavor SKU code.
- `instance_name` (String) Unique deployment name within the PaaS namespace.
- `opensearch_version` (String) Deployed OpenSearch software version.
- `ports` (List of String) Service port numbers exposed by the OpenSearch instance.
- `replicas` (Number) Number of OpenSearch replicas.
- `storage_capacity` (Number) Persistent volume size in GB.

## Attribute Details

- **Filter dependency**: Specifying `filters.environment_ids` without `filters.business_unit_ids` returns a validation error.
