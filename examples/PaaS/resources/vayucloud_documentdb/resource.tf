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
  description = "DocumentDB flavor. See data source vayucloud_documentdb_flavors."
  default     = "DB.DocumentDB.D4(4-16)"
}

variable "documentdb_version" {
  type        = string
  description = "DocumentDB version. See data source vayucloud_documentdb_versions."
  default     = "2.5.0"
}

variable "instance_username" {
  type        = string
  description = "Database admin username."
  default     = "docdb_admin"
}

variable "replicas" {
  type        = string
  description = "Number of replicas."
  default     = "1"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 20
}

# vayucloud_documentdb (IKSDocumentDB)
#
# Required: engagement_id, business_unit_id, environment_id, instance_name,
#   instance_flavor, username, password, replicas, storage_capacity, version
# Optional: enable_documentdb_backup, tags
# Computed: id, audit_id, disable_s3_backup

resource "vayucloud_documentdb" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = var.instance_flavor
  username         = var.instance_username
  password         = var.instance_password
  replicas         = var.replicas
  storage_capacity = var.storage_capacity
  version          = var.documentdb_version

  # enable_documentdb_backup = { ... } # set backup_access_id, backup_access_secret_key, backup_url, bucket_name, retention_days via tfvars
  disable_s3_backup = "true"
  tags = var.tags
}

output "documentdb" {
  value     = vayucloud_documentdb.example
  sensitive = true
}
