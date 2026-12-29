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

variable "instance_flavor" {
  type        = string
  description = "MySQL flavor. See data source vayucloud_mysql_flavors."
  default     = "MySQL.B2(2-4)"
}

variable "mysql_version" {
  type        = string
  description = "MySQL version. See data source vayucloud_mysql_versions."
  default     = "8.4"
}

variable "instance_username" {
  type        = string
  description = "Database admin username."
  default     = "admin"
}

variable "replicas" {
  type        = string
  description = "Number of replicas."
  default     = "2"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 30
}

# vayucloud_mysql (IKSMySql) — aligned with imported state (ciMasterId 444186)

resource "vayucloud_mysql" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = var.instance_flavor
  username         = var.instance_username
  password         = var.instance_password
  replicas         = var.replicas
  storage_capacity = var.storage_capacity
  version          = var.mysql_version

  disable_s3_backup = true

  # enable_mysql_backup = { ... } # set backup_access_id, backup_access_secret_key, backup_url, bucket_name, retention_days via tfvars
}

output "mysql" {
  value     = vayucloud_mysql.example
  sensitive = true
}
