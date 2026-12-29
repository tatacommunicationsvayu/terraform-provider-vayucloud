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

variable "gitlab_version" {
  type        = string
  description = "GitLab version. See data source vayucloud_gitlab_versions. Changing this forces replacement."
  default     = "17.6.2"
}

variable "pricing_model" {
  type        = string
  description = "Pricing model. See data source vayucloud_gitlab_flavors. Changing this forces replacement."
  default     = "hourly"
}

variable "storage_flavor" {
  type        = string
  description = "Storage flavor. See storage_options in data source vayucloud_gitlab_flavors. Changing this forces replacement."
  default     = "VGS.ST"
}

variable "instance_flavor" {
  type        = string
  description = "GitLab flavor. See data source vayucloud_gitlab_flavors."
  default     = "VGS.B16(16-32)"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 2
}

# vayucloud_gitlab (IKSGitlab) — gitlab_version, pricing_model, storage_flavor force replacement.
#
# Required: engagement_id, business_unit_id, environment_id, instance_name, gitlab_version,
#   password, pricing_model, storage_flavor
# Optional: gitlab_backup, instance_flavor, storage_capacity, tags
# Computed: id, audit_id, ingress_url, gitlab_backup, storage_capacity

resource "vayucloud_gitlab" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  gitlab_version   = var.gitlab_version
  password         = var.instance_password
  pricing_model    = var.pricing_model
  storage_flavor   = var.storage_flavor
  instance_flavor  = var.instance_flavor
  storage_capacity = var.storage_capacity
  gitlab_backup    = "false"

  tags = var.tags
}

output "gitlab" {
  value     = vayucloud_gitlab.example
  sensitive = true
}
