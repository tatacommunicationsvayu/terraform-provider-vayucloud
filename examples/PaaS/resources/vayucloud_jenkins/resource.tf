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
  description = "Jenkins flavor. See data source vayucloud_jenkins_flavors."
  default     = "VJS.WN.B16.OLU(16-32)"
}

variable "jenkins_version" {
  type        = string
  description = "Jenkins version. See data source vayucloud_jenkins_versions. Changing this forces replacement."
  default     = "2.541.3"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 4
}

variable "pricing_model" {
  type        = string
  description = "Pricing model. See data source vayucloud_jenkins_flavors. Changing this forces replacement."
  default     = "reserved_3m"
}

variable "storage_flavor" {
  type        = string
  description = "Storage flavor. See storage_options in data source vayucloud_jenkins_flavors. Changing this forces replacement."
  default     = "VJS.ST"
}

# vayucloud_jenkins (IKSJenkins) — jenkins_version, pricing_model, storage_flavor force replacement.
#
# Required: engagement_id, business_unit_id, environment_id, instance_name, instance_flavor,
#   jenkins_version, plugin_with_version, storage_capacity, pricing_model, storage_flavor
# Optional: jenkins_backup, tags
# Computed: id, audit_id, ingress_url, jenkins_backup

resource "vayucloud_jenkins" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = var.instance_flavor
  jenkins_version  = var.jenkins_version
  plugin_with_version = [
    "python",
  ]
  storage_capacity = var.storage_capacity
  pricing_model    = var.pricing_model
  storage_flavor   = var.storage_flavor
  jenkins_backup   = "false"

  tags = var.tags
}

output "jenkins" {
  value = vayucloud_jenkins.example
}
