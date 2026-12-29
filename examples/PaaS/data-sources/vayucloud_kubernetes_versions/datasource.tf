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

variable "endpoint_id" {
  type = number
}

# Required: engagement_id, endpoint_id
# Computed: k8s_versions (newest first, at most six)
#
# Templates are loaded from getTemplatesByEngagement for the engagement.
# Endpoint 204 (Chennai-AMB) applies KVM worker + GPU pairing rules.
data "vayucloud_kubernetes_versions" "example" {
  endpoint_id = var.endpoint_id
}

output "k8s_versions" {
  value = data.vayucloud_kubernetes_versions.example.k8s_versions
}
