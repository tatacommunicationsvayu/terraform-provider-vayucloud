---
page_title: "vayucloud_kubernetes_cluster Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists Vayu Kubernetes Service (VKS) application clusters in the authenticated VayuCloud PaaS engagement, with optional filtering by endpoint, business unit, environment, or zone.
---

# vayucloud_kubernetes_cluster

## Overview

Lists **Vayu Kubernetes Service (VKS)** application clusters for the authenticated VayuCloud PaaS engagement. You can list all clusters across the engagement or narrow results by `endpoint_ids`, `business_unit_ids`, `environment_ids`, or `zone_ids`.

## Example Usage

### List All VKS Clusters

```hcl
data "vayucloud_kubernetes_cluster" "all" {}

output "vks_clusters" {
  value = [
    for c in data.vayucloud_kubernetes_cluster.all.kubernetes_data : {
      id                 = c.id
      cluster            = c.cluster
      location           = c.location
      kubernetes_version = c.kubernetes_version
      node_count         = c.node_count
      status             = c.status
      backup             = c.backup
    }
  ]
}
```

### Filter VKS Clusters by Endpoint and Zone

```hcl
data "vayucloud_kubernetes_cluster" "filtered" {
  filters = {
    endpoint_ids      = [var.endpoint_id]
    zone_ids          = [var.zone_id]
  }
}
```

## Schema / Argument Reference

### Optional

- `filters` (Attributes) Optional filters to narrow cluster results by endpoint, business unit, environment, or zone. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `kubernetes_data` (Attributes List) VKS application clusters matching the engagement and filters. See [Nested Schema for `kubernetes_data`](#nestedatt--kubernetes_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `business_unit_ids` (List of Number) Filter results by business unit IDs (discover with `vayucloud_business_unit_per_engagement`).
- `endpoint_ids` (List of Number) Filter results by portal endpoint / data center IDs (discover with `vayucloud_paas_datacenter_per_engagement`). When omitted, all endpoints on the engagement are queried.
- `environment_ids` (List of Number) Filter results by environment IDs (discover with `vayucloud_environments_per_engagement`).
- `zone_ids` (List of Number) Filter results by PaaS zone IDs (discover with `vayucloud_paas_zone_by_environment`).

<a id="nestedatt--kubernetes_data"></a>
### Nested Schema for `kubernetes_data`

Read-Only:

- `backup` (String) Whether automated IKS backup is enabled for the cluster.
- `cluster` (String) Cluster name.
- `cluster_type` (String) Cluster type label (for example, `Application`). Management clusters are excluded from results.
- `create_time` (String) Timestamp when the cluster was created.
- `id` (String) Unique platform identifier (`ciMasterId`) of the cluster.
- `kubernetes_version` (String) Deployed Kubernetes version.
- `location` (String) Data center display name / endpoint label.
- `node_count` (String) Worker node count reported by the platform.
- `status` (String) Cluster lifecycle status.

## Attribute Details

- **Scope filter precedence**: When multiple scope lists are set inside `filters`, the provider sends the most specific non-empty scope in the API request body using the precedence: `zone_ids` > `environment_ids` > `business_unit_ids`. `endpoint_ids` is applied independently to select which data centers are queried.
- **Application clusters only**: Internal management clusters are skipped automatically so `kubernetes_data` contains only tenant application clusters.
