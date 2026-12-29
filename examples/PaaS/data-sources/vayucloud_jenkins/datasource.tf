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

variable "endpoint_id" {
  type = number
}

# Required: engagement_id
# Optional: filters (endpoint_ids, business_unit_ids, environment_ids)
data "vayucloud_jenkins" "example" {

  # optional
  filters = {
    # endpoint_ids      = [var.endpoint_id]
    business_unit_ids = [var.business_unit_id]
    environment_ids   = [var.environment_id]
  }
}

output "jenkins_data" {
  value = data.vayucloud_jenkins.example.jenkins_data
}
