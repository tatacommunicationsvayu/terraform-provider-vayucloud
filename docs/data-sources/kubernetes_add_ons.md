---
page_title: "vayucloud_kubernetes_add_ons Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Vayu Kubernetes Service (VKS) observability and cluster add-ons available for a zone and Kubernetes version.
---

# vayucloud_kubernetes_add_ons

## Overview

Lists the supported **Vayu Kubernetes Service (VKS)** observability and cluster add-ons available for application clusters in a specified `zone_id` and `k8s_version`.

Per the Vayu Kubernetes Service documentation, VKS observability add-ons provide integrated monitoring, logging, and distributed tracing capabilities (such as **Prometheus**, **Grafana**, **Loki**, **Tempo**, **Alertmanager**, **Metrics Server**, **Kubernetes Dashboard**, **NGINX Ingress**, and **Jaeger**). Pass returned names to `vayucloud_kubernetes_cluster.managed_services[].name`.

## Example Usage

```hcl
data "vayucloud_kubernetes_add_ons" "available" {
  zone_id          = var.zone_id
  k8s_version      = var.k8s_version
}

output "supported_vks_addons" {
  value = [for a in data.vayucloud_kubernetes_add_ons.available.add_ons : a.name]
}
```

## Schema / Argument Reference

### Required

- `k8s_version` (String) Kubernetes version string (for example, `v1.34.6`). Discover eligible versions with `vayucloud_kubernetes_versions`.
- `zone_id` (Number) Zone identifier. Discover valid zone IDs with `vayucloud_paas_zone_by_environment`.

### Read-Only

- `add_ons` (Attributes List) Supported VKS add-ons for the specified zone and Kubernetes version. See [Nested Schema for `add_ons`](#nestedatt--add_ons).

<a id="nestedatt--add_ons"></a>
### Nested Schema for `add_ons`

Read-Only:

- `name` (String) Name of the add-on. Pass supported names in `vayucloud_kubernetes_cluster.managed_services[].name`.
