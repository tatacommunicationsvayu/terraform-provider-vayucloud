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

variable "redis_version" {
  type        = string
  description = "Redis version. See data source vayucloud_redis_versions."
  default     = "7.0.5"
}

variable "redis_flavor" {
  type        = string
  description = "Redis flavor. See data source vayucloud_redis_flavors."
  default     = "DP.Redis.B4(4-8)"
}

variable "redis_replica" {
  type        = number
  description = "Number of Redis replicas."
  default     = 3
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 20
}

# vayucloud_redis (IKSRedis)
#
# Required: engagement_id, business_unit_id, environment_id, instance_name,
#   redis_type, redis_version, configuration_and_storage_capacity (redis_flavor, password required)
# Optional: redis_backup, tags; configuration_and_storage_capacity.replicas, storage_capacity (optional/computed at create)
# Computed: id, audit_id, access_url, ports, redis_backup, redis_replica, storage_capacity

resource "vayucloud_redis" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  redis_type       = "standalone"
  redis_version    = var.redis_version

  configuration_and_storage_capacity = {
    redis_flavor     = var.redis_flavor
    password         = var.instance_password
    redis_replica    = var.redis_replica
    storage_capacity = var.storage_capacity
  }

  redis_backup = "false"

  tags = var.tags
}

output "redis" {
  value     = vayucloud_redis.example
  sensitive = true
}
