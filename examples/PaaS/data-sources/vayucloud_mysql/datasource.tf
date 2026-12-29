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

# Required: engagement_id
# Optional: filters
# Computed: mysql_data

data "vayucloud_mysql" "example" {

  # optional
  # filters = {
  #   endpoint_ids   = [3001, 3002]
  #   business_unit_ids = [var.business_unit_id]
  #   environment_ids   = [var.environment_id]
  # }
}

output "mysql_data" {
  value     = data.vayucloud_mysql.example.mysql_data
  sensitive = true
}
