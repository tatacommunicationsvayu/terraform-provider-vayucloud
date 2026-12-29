# Copyright (c) TATA Communications
# SPDX-License-Identifier: Apache-2.0

terraform {
  required_providers {
    vayucloud = {
      source = "tatacommunicationsvayu/vayucloud"
    }
  }
}

provider "vayucloud" {
  username = var.vayucloud_username
  password = var.vayucloud_password
}

variable "vayucloud_username" {
  type = string
}

variable "vayucloud_password" {
  type      = string
  sensitive = true
}

variable "business_unit_id" {
  type = number
}

variable "environment_id" {
  type = number
}

variable "zone_id" {
  type = number
}

variable "k8s_version" {
  type = string
}

variable "cluster_name" {
  type = string
}

variable "tags" {
  type = list(object({
    id          = number
    name        = string
    description = string
  }))
  default = []
}

variable "os_make" {
  type        = string
  description = "Node OS distribution. See data source vayucloud_paas_zone_os_lookup."
  default     = "Ubuntu"
}

variable "os_version" {
  type        = string
  description = "Node OS version. See data source vayucloud_paas_zone_os_lookup."
  default     = "24.04 LTS"
}

variable "cni_name" {
  type        = string
  description = "CNI plugin name. See data source vayucloud_kubernetes_cni."
  default     = "calico-v3.31.3"
}

variable "worker_flavor" {
  type        = string
  description = "Worker node flavor. See data source vayucloud_kubernetes_flavors."
  default     = "VKS.WN.D2.OLU"
}

# vayucloud_kubernetes_cluster — all attributes you can set at CREATE time.
#
# Required: engagement_id, business_unit_id, environment_id, cluster_name, zone_id,
#   k8s_version, image_details, networking_driver (exactly one), worker_node_configuration (≥1 pool).
# Optional: pvcs, backup_management, managed_services, tags.
# Update-only on create: disable_backup. After read it mirrors backupState; false + backup_management re-enables when Disabled; true disables on change.
# Computed after apply (do not set): id, audit_id, namespace, status, message,
#   created_at, updated_at; pvcs[].name, pvcs[].status; managed_services[].status.

resource "vayucloud_kubernetes_cluster" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  cluster_name     = var.cluster_name
  zone_id          = var.zone_id
  k8s_version      = var.k8s_version

  image_details = {
    os_make    = var.os_make
    os_version = var.os_version
  }

  networking_driver = [
    {
      name = var.cni_name
    },
  ]

  worker_node_configuration = [
    {
      name                = "w1"
      flavor              = var.worker_flavor
      fixed_replica_count = 1
      labels_n_taints     = "no"
      additional_disk = {
        size = 0
      }
    }
  ]

  pvcs = [
    {
      size = "20"
      iops = 1
    },
  ]

  backup_management = {
    backup_type    = "chooseNamespaces"
    capacity       = 1
    labels         = "env=prod"
    namespaces     = ["default","kube-public"]
    s3_access_key  = var.s3_access_key
    s3_domain_name = "s3.example.com"
    s3_secret_key  = var.s3_secret_key
    bucket_name    = "vks-backup-bucket-example"
    backup_non_namespace = true

    daily = {
      start_time       = "22:00"
      retention_window = "7"
      runs_every       = "1"
      backup_type      = "INCREMENTAL"
    }
    weekly = {
      start_time       = "22:00"
      retention_window = "30"
      runs_every       = "1"
      backup_day       = "SUNDAY"
    }
    monthly = {
      start_time       = "22:00"
      retention_window = "90"
      runs_every       = "1"
      backup_date      = "28"
    }
    yearly = {
      start_time       = "22:00"
      retention_window = "730"
      backup_date      = "31"
      backup_month     = "DECEMBER"
    }
  }

  tags = var.tags
}

output "kubernetes_cluster" {
  value = vayucloud_kubernetes_cluster.example
  sensitive = true
}
