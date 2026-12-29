---
page_title: "vayucloud_jenkins_plugins Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists available Jenkins plugins supported on VayuCloud PaaS for configuring vayucloud_jenkins.
---

# vayucloud_jenkins_plugins

## Overview

Lists the available **Jenkins** plugins supported on VayuCloud PaaS.

Per the Vayu Jenkins Service documentation, plugins extend Jenkins capabilities across version control, build automation, testing, container orchestration, notifications, and authentication. When configuring `vayucloud_jenkins.plugin_with_version`, combine a plugin name from this data source with a version using the `plugin:version` format (for example, `git:5.2.1`).

## Example Usage

```hcl
data "vayucloud_jenkins_plugins" "available" {}

output "jenkins_plugin_names" {
  value = [for p in data.vayucloud_jenkins_plugins.available.plugins : p.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `plugins` (Attributes List) Available Jenkins plugins. See [Nested Schema for `plugins`](#nestedatt--plugins).

<a id="nestedatt--plugins"></a>
### Nested Schema for `plugins`

Read-Only:

- `name` (String) Jenkins plugin identifier name (for example, `git`, `docker-workflow`, `kubernetes`). Combine with a version string (`name:version`) when setting `vayucloud_jenkins.plugin_with_version`.
