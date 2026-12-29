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

# Required: engagement_id
# Optional: filters.business_unit_ids

data "vayucloud_environments_per_engagement" "example" {

  # optional
  filters = {
    business_unit_ids = [var.business_unit_id]
  }
}

output "business_units" {
  value = data.vayucloud_environments_per_engagement.example.environments
}
