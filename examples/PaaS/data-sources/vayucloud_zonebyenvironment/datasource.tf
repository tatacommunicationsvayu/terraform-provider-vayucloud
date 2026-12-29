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

variable "environment_id" {
  type = number
}

# Required: environment_id
# Computed: zones

data "vayucloud_paas_zone_by_environment" "example" {
  environment_id   = var.environment_id
}

output "zones" {
  value = data.vayucloud_paas_zone_by_environment.example.zones
}
