---
page_title: "vayucloud_kubernetes_cluster Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a Vayu Kubernetes Service (VKS) cluster on VayuCloud PaaS, including control plane version, CNI networking driver, worker node pools, persistent volume claims, scheduled backups, add-on services, and tags.
---

# vayucloud_kubernetes_cluster

## Overview

Manages a CNCF-conformant **Vayu Kubernetes Service (VKS)** cluster on VayuCloud PaaS via the VKS v2 `/clusters` API. VKS handles control plane provisioning and lifecycle while letting you configure:

- Kubernetes version (in-place version upgrades/updates supported)
- Worker node OS image (`image_details`)
- Container Network Interface (`networking_driver`, such as Calico or Cilium)
- One or more worker node pools (`worker_node_configuration`) with optional autoscaling, secondary data disks, and node labels/taints
- Persistent Volume Claims (`pvcs`) with configurable IOPS tiers (`1` or `5`)
- Automated S3-backed cluster or namespace backups (`backup_management`) with Daily, Weekly, Monthly, and Yearly schedules, plus backup disable/re-enable (`disable_backup`)
- Platform-managed add-on services (`managed_services`, append-only on update)
- Engagement tags (`tags`)

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

Changing `business_unit_id`, `environment_id`, `cluster_name`, `zone_id`, or `networking_driver` forces resource replacement.

## Example Usage

### Basic VKS Cluster with Worker Node Pool and PVCs

```hcl
data "vayucloud_kubernetes_versions" "available" {
  endpoint_id = var.endpoint_id
}

data "vayucloud_kubernetes_cni" "available" {
  endpoint_id = var.endpoint_id
  k8s_version = var.k8s_version
}

data "vayucloud_paas_zone_os_lookup" "os" {
  zone_id          = var.zone_id
}

data "vayucloud_kubernetes_flavors" "flavors" {
  endpoint_id = var.endpoint_id
}

resource "vayucloud_kubernetes_cluster" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  cluster_name     = var.cluster_name # Lowercase DNS label, max 63 chars
  zone_id          = var.zone_id
  k8s_version      = var.k8s_version          # Pattern: vMAJOR.MINOR.PATCH (recommend N-1 for production)

  image_details = {
    os_make    = "Ubuntu"
    os_version = "24.04 LTS"
  }

  # Exactly one CNI driver is required (discover via vayucloud_kubernetes_cni)
  networking_driver = [
    {
      name = "calico-v3.31.3"
    },
  ]

  worker_node_configuration = [
    {
      name                 = "pool-general"
      flavor               = "VKS.WN.D2.OLU"
      fixed_replica_count  = 2
      scaled_replica_count = 4 # Optional autoscaling upper bound; omit to disable autoscaling
      labels_n_taints      = "no"
      additional_disk = {
        size = 50 # Secondary data disk size in GiB (0 = no additional disk)
      }
    },
    {
      name                = "pool-tainted"
      flavor              = "VKS.WN.D2.OLU"
      fixed_replica_count = 1
      labels_n_taints     = "yes"
      taint_effect        = "NoSchedule" # Required when labels_n_taints = "yes"
    },
  ]

  # At most one PVC per IOPS tier (1 = standard IOPS, 5 = high IOPS)
  pvcs = [
    {
      size = "100" # Size in GiB as a numeric string (max 7000 GB per platform docs)
      iops = 1
    },
    {
      size = "200"
      iops = 5
    },
  ]

  tags = var.tags
}
```

### VKS Cluster with Automated Backup Management and Add-Ons

```hcl
resource "vayucloud_kubernetes_cluster" "production" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  cluster_name     = var.cluster_name
  zone_id          = var.zone_id
  k8s_version      = var.k8s_version

  image_details = {
    os_make    = "Ubuntu"
    os_version = "24.04 LTS"
  }

  networking_driver = [
    {
      name = "calico-v3.31.3"
    },
  ]

  worker_node_configuration = [
    {
      name                = "workers-primary"
      flavor              = "VKS.WN.D2.OLU"
      fixed_replica_count = 3
      labels_n_taints     = "no"
    },
  ]

  # Backup target (s3_access_key, s3_secret_key, s3_domain_name, bucket_name) is immutable after initial setup.
  # The S3 bucket must already exist before enabling backup.
  backup_management = {
    backup_type          = "chooseNamespaces" # "fullClusterBackup" (namespaces = ["ALL"]) or "chooseNamespaces"
    capacity             = 1                  # Allocated backup capacity in TB (>= 1)
    labels               = "env=prod,tier=app" # For chooseNamespaces: set labels OR namespaces (mutually exclusive)
    s3_access_key        = var.vks_backup_s3_access_key
    s3_secret_key        = var.vks_backup_s3_secret_key
    s3_domain_name       = "domain1.ipstorage.tatacommunications.com"
    bucket_name          = "vks-prod-backups"
    backup_non_namespace = true # Include cluster-scoped resources (CRDs, ClusterRoles, etc.)

    daily = {
      start_time       = "22:00"       # 24-hour HH:MM format
      retention_window = "7"           # Retention in days
      runs_every       = "1"           # Interval in days
      backup_type      = "INCREMENTAL" # "FULL" or "INCREMENTAL"
    }
    weekly = {
      start_time       = "22:00"
      retention_window = "30"
      runs_every       = "1"
      backup_day       = "SUNDAY" # MONDAY..SUNDAY
    }
    monthly = {
      start_time       = "22:00"
      retention_window = "90"
      runs_every       = "1"
      backup_date      = "28" # Day of month
    }
    yearly = {
      start_time       = "22:00"
      retention_window = "730"
      backup_date      = "31"
      backup_month     = "DECEMBER" # JANUARY..DECEMBER
    }
  }

  # Optional add-on services (discover catalog names via vayucloud_kubernetes_add_ons). Append-only on update.
  managed_services = [
    {
      name = "nfs-csi-v4.12.1"
      parameters = {
        SHARENAME = "/exports/k8s"
        NFSIP     = "10.0.0.5"
      }
    },
  ]
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `cluster_name` (String) Unique cluster name within the tenant namespace. Must be a lowercase DNS label (`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`), maximum 63 characters. Changing forces replacement.
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `image_details` (Attributes) Operating system image selection for cluster worker nodes. Discover supported OS images for a zone with `vayucloud_paas_zone_os_lookup`. See [Nested Schema for `image_details`](#nestedatt--image_details).
- `k8s_version` (String) Kubernetes version to deploy (for example, `v1.34.2` or `v1.35.6`). Must match `vMAJOR.MINOR.PATCH` and be at most 16 characters. Use `vayucloud_kubernetes_versions` to list supported versions. Can be updated in place.
- `networking_driver` (Attributes List) CNI networking plugin for pod-to-pod connectivity and network policy enforcement (for example, Calico or Cilium). **Exactly 1 entry is required.** Discover available drivers with `vayucloud_kubernetes_cni`. Changing forces replacement. See [Nested Schema for `networking_driver`](#nestedatt--networking_driver).
- `worker_node_configuration` (Attributes List) Worker node pool definitions (**at least 1 pool required**). Control plane pools are managed automatically by VKS and must not be included. Pools can be added, edited, scaled, or removed in place. See [Nested Schema for `worker_node_configuration`](#nestedatt--worker_node_configuration).
- `zone_id` (Number) Logical network zone (VLAN) identifier where the cluster will be created. Discover valid zone IDs with `vayucloud_paas_zone_by_environment`. Changing forces replacement.

### Optional

- `backup_management` (Attributes) Optional automated backup configuration for the cluster backed by an existing S3-compatible bucket. Can be added during creation or configured later on update. See [Nested Schema for `backup_management`](#nestedatt--backup_management).
- `disable_backup` (Boolean) Optional and computed backup disable toggle. **Not allowed on initial create** (fails plan validation if set at create). On read, reflects the inverse of `iksBackupDetails.enabled` (`false` when backups are enabled; `true` when backups are disabled or unconfigured). On update:
  - Set `disable_backup = true` to disable backup (`retainAfterRetire: true`).
  - Set `disable_backup = false` together with `backup_management` while backup is disabled to re-enable backups.
  - Cannot disable backup and modify `backup_management` in the same apply.
- `managed_services` (Attributes List) Platform-managed add-on services (for example, Grafana, OpenSearch, Kubernetes Dashboard, `cert-manager`, or `nfs-csi`). Discover catalog entries with `vayucloud_kubernetes_add_ons`. **Append-only on update**: you may append new add-on entries, but existing entries cannot be removed and their `version` or `parameters` cannot be modified once installed. See [Nested Schema for `managed_services`](#nestedatt--managed_services).
- `pvcs` (Attributes List) Persistent Volume Claims to provision alongside the cluster. Configure `size` and optional `iops`; `name` and `status` are computed by the platform. At most one PVC per IOPS tier is allowed. See [Nested Schema for `pvcs`](#nestedatt--pvcs).
- `tags` (Attributes List) Engagement tags to associate with the Kubernetes cluster. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state across reads and updates.
- `created_at` (String) Timestamp when the cluster was first provisioned.
- `id` (String) Unique platform identifier of the Kubernetes cluster (`ciMasterId`).
- `message` (String) Human-readable cluster lifecycle status detail.
- `namespace` (String) Tenant namespace assigned to the cluster (`{engagement_id}-{business_unit_id}-{environment_id}`).
- `status` (String) Cluster lifecycle status reported by the platform.
- `updated_at` (String) Timestamp of the last successful update.

<a id="nestedatt--image_details"></a>
### Nested Schema for `image_details`

Required:

- `os_make` (String) Worker node OS distribution name (for example, `Ubuntu`).
- `os_version` (String) Worker node OS version string (for example, `24.04 LTS`).

<a id="nestedatt--networking_driver"></a>
### Nested Schema for `networking_driver`

Required:

- `name` (String) CNI plugin name and version (for example, `calico-v3.31.3` or a Cilium entry returned by `vayucloud_kubernetes_cni`).

<a id="nestedatt--worker_node_configuration"></a>
### Nested Schema for `worker_node_configuration`

Required:

- `fixed_replica_count` (Number) Initial (minimum) number of worker nodes in the pool. Must be `>= 1`.
- `flavor` (String) Compute flavor for worker nodes (for example, `VKS.WN.D2.OLU`). Discover CPU-based (Compute Optimized, General Purpose, Memory Optimized) and GPU-based flavors using `vayucloud_kubernetes_flavors`.
- `labels_n_taints` (String) Whether Kubernetes node labels and taints are enabled for this pool. Supported values: `"yes"` or `"no"`.
- `name` (String) Unique worker node pool name within the cluster. Must be a lowercase DNS label, maximum 63 characters.

Optional:

- `additional_disk` (Attributes) Optional secondary data disk attached to each worker node in this pool. See [Nested Schema for `worker_node_configuration.additional_disk`](#nestedatt--worker_node_configuration--additional_disk).
- `scaled_replica_count` (Number) Optional autoscaling upper bound (maximum worker nodes). Must be `>= 1` when specified. Omit to disable autoscaling.
- `taint_effect` (String) Kubernetes taint effect applied to worker nodes in this pool. Supported values: `NoSchedule`, `PreferNoSchedule`, or `NoExecute`. **Required when `labels_n_taints = "yes"`; must be omitted when `labels_n_taints = "no"`.**

<a id="nestedatt--worker_node_configuration--additional_disk"></a>
### Nested Schema for `worker_node_configuration.additional_disk`

Optional:

- `size` (Number) Secondary disk size in GiB (`>= 0`; `0` indicates no additional disk).

<a id="nestedatt--pvcs"></a>
### Nested Schema for `pvcs`

Required:

- `size` (String) Volume capacity in GiB as a numeric string (for example, `"20"` or `"100"`). Per VKS documentation, maximum supported PVC capacity is `7000` GB. Can be expanded in place.

Optional:

- `iops` (Number) Storage performance tier in IOPS/GB. Supported values: `1` (standard IOPS) or `5` (high I/O intensive workloads). Omit for standard storage. At most one PVC per IOPS tier is allowed.

Read-Only:

- `name` (String) Platform-assigned PVC name (for example, `pvc-5kiops-v1`).
- `status` (String) PVC binding state reported by the platform (for example, `Bound`).

<a id="nestedatt--backup_management"></a>
### Nested Schema for `backup_management`

Required:

- `backup_type` (String) Backup scope mode. Supported values:
  - `fullClusterBackup` — backs up all namespaces; requires `namespaces = ["ALL"]` and forbids `labels`.
  - `chooseNamespaces` — backs up selected namespaces; requires **either** `namespaces` **or** `labels` (mutually exclusive).
- `bucket_name` (String) Destination S3 bucket name (`bucketName`). The bucket must already exist. **Immutable** once configured on the cluster.
- `capacity` (Number) Allocated backup capacity in TB. Must be `>= 1`.
- `daily` (Attributes) Daily backup schedule configuration. See [Nested Schema for `backup_management.daily`](#nestedatt--backup_management--daily).
- `monthly` (Attributes) Monthly backup schedule configuration. See [Nested Schema for `backup_management.monthly`](#nestedatt--backup_management--monthly).
- `s3_access_key` (String, Sensitive) S3 access key for the backup storage target (`s3AccessKey`). **Immutable** once configured on the cluster.
- `s3_domain_name` (String) S3 endpoint / domain name for the backup storage target (`s3DomainName`). **Immutable** once configured on the cluster.
- `s3_secret_key` (String, Sensitive) S3 secret key for the backup storage target (`s3SecretKey`). **Immutable** once configured on the cluster.
- `weekly` (Attributes) Weekly backup schedule configuration. See [Nested Schema for `backup_management.weekly`](#nestedatt--backup_management--weekly).
- `yearly` (Attributes) Yearly backup schedule configuration. See [Nested Schema for `backup_management.yearly`](#nestedatt--backup_management--yearly).

Optional:

- `backup_non_namespace` (Boolean) When `true`, also backs up cluster-scoped (non-namespaced) resources such as CRDs and ClusterRoles.
- `labels` (String) Comma-separated `key=value` namespace label selector (for example, `env=prod,tier=app`). Valid only when `backup_type = "chooseNamespaces"` and mutually exclusive with `namespaces`.
- `namespaces` (List of String) Explicit list of Kubernetes namespace names to back up (at least 1 entry). Must be `["ALL"]` when `backup_type = "fullClusterBackup"`. Mutually exclusive with `labels` when `backup_type = "chooseNamespaces"`.

<a id="nestedatt--backup_management--daily"></a>
### Nested Schema for `backup_management.daily`

Required:

- `backup_type` (String) Daily backup mode. Supported values: `FULL` (complete backup) or `INCREMENTAL` (changes since the last backup).
- `retention_window` (String) Number of days to retain daily backups as a numeric string (for example, `"7"`).
- `runs_every` (String) Recurrence interval in days as a numeric string (for example, `"1"`).
- `start_time` (String) Scheduled backup start time in 24-hour `HH:MM` format (for example, `"22:00"`).

<a id="nestedatt--backup_management--weekly"></a>
### Nested Schema for `backup_management.weekly`

Required:

- `backup_day` (String) Day of the week to execute weekly backups. Supported values: `MONDAY`, `TUESDAY`, `WEDNESDAY`, `THURSDAY`, `FRIDAY`, `SATURDAY`, `SUNDAY`.
- `retention_window` (String) Number of days to retain weekly backups as a numeric string (for example, `"30"`).
- `runs_every` (String) Recurrence interval in weeks as a numeric string (for example, `"1"`).
- `start_time` (String) Scheduled backup start time in 24-hour `HH:MM` format (for example, `"22:00"`).

<a id="nestedatt--backup_management--monthly"></a>
### Nested Schema for `backup_management.monthly`

Required:

- `backup_date` (String) Day of the month on which monthly backups run (for example, `"28"`).
- `retention_window` (String) Number of days to retain monthly backups as a numeric string (for example, `"90"`).
- `runs_every` (String) Recurrence interval in months as a numeric string (for example, `"1"`).
- `start_time` (String) Scheduled backup start time in 24-hour `HH:MM` format (for example, `"22:00"`).

<a id="nestedatt--backup_management--yearly"></a>
### Nested Schema for `backup_management.yearly`

Required:

- `backup_date` (String) Day of the month on which yearly backups run (for example, `"31"`).
- `backup_month` (String) Month of the year to execute yearly backups. Supported values: `JANUARY`, `FEBRUARY`, `MARCH`, `APRIL`, `MAY`, `JUNE`, `JULY`, `AUGUST`, `SEPTEMBER`, `OCTOBER`, `NOVEMBER`, `DECEMBER`.
- `retention_window` (String) Number of days to retain yearly backups as a numeric string (for example, `"730"`).
- `start_time` (String) Scheduled backup start time in 24-hour `HH:MM` format (for example, `"22:00"`).

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

<a id="nestedatt--managed_services"></a>
### Nested Schema for `managed_services`

Required:

- `name` (String) Catalog name of the add-on service (for example, `cert-manager` or `nfs-csi-v4.12.1`). Discover valid names with `vayucloud_kubernetes_add_ons`.

Optional:

- `parameters` (Map of String) Optional service-specific configuration parameters (for example, `installCRDs` for `cert-manager`, or `SHARENAME` and `NFSIP` for `nfs-csi`).
- `version` (String) Target service version when required by the catalog entry (for example, `v1.14.0`).

Read-Only:

- `status` (String) Runtime status of the installed add-on service reported by the platform.

## Attribute Details

- **Kubernetes version guidance**: VKS supports versions from `N-1` through `N-5` (where `N` is the latest supported Kubernetes release). As a production best practice, VKS recommends deploying `N-1`.
- **CNI selection**: Choose `Calico` for standard IP-based routing and strict Kubernetes NetworkPolicy enforcement, or `Cilium` for eBPF-powered observability, load balancing, and zero-trust microservices networking. `networking_driver` cannot be changed in place.
- **Backup immutability and scheduling**: Once `backup_management` has been configured on a cluster, the S3 target attributes (`s3_access_key`, `s3_secret_key`, `s3_domain_name`, `bucket_name`) cannot be modified. All four schedule blocks (`daily`, `weekly`, `monthly`, `yearly`) are required whenever `backup_management` is present.
- **Geo-resilient backups**: To restore backups into a different region later, ensure the destination S3 bucket supports Geo-Resilient replication targeting your desired restore region.
- **Managed services append-only rule**: On update, you can append new entries to `managed_services`, but removing existing entries or mutating `version` / `parameters` of already-installed entries is rejected during plan validation.

## Import

Existing VKS clusters can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_kubernetes_cluster.example 434471
```

Import sets `id` and refreshes cluster details from the platform API. Ensure sensitive backup credentials (`s3_access_key`, `s3_secret_key`) are supplied in configuration if `backup_management` is enabled.

## Additional Notes

- Day-2 operations such as kubeconfig download, public API Server VIP / Ingress VIP assignment, RBAC role bindings (`Admin`, `Readonly`, `Exceptdelete`), security scans (Trivy, Kube-Bench, Kube-Hunter), image signature validation, and manual/scheduled restores can be managed via the Vayu Cloud portal.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
