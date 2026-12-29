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

variable "instance_name" {
  type = string
}

variable "instance_password" {
  type      = string
  sensitive = true
}

variable "tags" {
  type = list(object({
    id          = number
    name        = string
    description = string
  }))
  default = []
}

variable "instance_flavor" {
  type        = string
  description = "PostgreSQL flavor. See data source vayucloud_postgres_flavors."
  default     = "PostgreSQL.B2(2-4)"
}

variable "postgres_version" {
  type        = string
  description = "PostgreSQL version. See data source vayucloud_postgres_versions."
  default     = "17"
}

variable "instance_username" {
  type        = string
  description = "Database admin username."
  default     = "postgres_admin"
}

variable "replicas" {
  type        = string
  description = "Number of replicas."
  default     = "1"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 21
}

# vayucloud_postgres (IKSPostgres)
#
# Required: engagement_id, business_unit_id, environment_id, instance_name,
#   instance_flavor, username, password, replicas, storage_capacity, version
# Optional: enable_postgres_backup (nested backup fields required when block set), tags
# Computed: id, audit_id, ingress_url, read_write_port, read_port, disable_s3_backup

resource "vayucloud_postgres" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = var.instance_flavor
  username         = var.instance_username
  password         = var.instance_password
  replicas         = var.replicas
  storage_capacity = var.storage_capacity
  version          = var.postgres_version

  enable_postgres_backup = {
    backup_access_id         = var.backup_access_id
    backup_access_secret_key = var.backup_access_secret_key
    backup_url               = "https://s3.example.com"
    bucket_name              = "postgres-backup-bucket-example"
    retention_days           = "7"
  }
  tags = var.tags
}

output "postgres" {
  value     = vayucloud_postgres.example
  sensitive = true
}
