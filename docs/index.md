---
page_title: "VayuCloud Provider"
subcategory: ""
description: |-
  Use the VayuCloud provider to provision and manage VayuCloud infrastructure with Terraform or OpenTofu. Configure authentication, resources, and data sources from your IaC configuration.
---

# VayuCloud Provider

The VayuCloud provider is used to interact with the resources supported by the VayuCloud platform. Use it to manage **infrastructure (IaaS)**—network firewalls and firewall rules, load balancers and virtual services, resource groups (business units and environments), network zones, public IP associations, virtual machines, security groups, NAS file storage, S3 (VCS) object storage, and VM power operations—and **managed platform services (PaaS)**—databases, messaging, GitLab/Jenkins, Vayu Kubernetes Service (VKS), and container registries within your authenticated PaaS engagement.

The provider authenticates against the TATA Communications identity provider and uses a Bearer token for API requests. Long-running operations are handled by polling audit logs until completion, so applies can span several minutes for resources such as firewalls, virtual machines, and PaaS managed services (including VKS).

> Documentation version: maintained with the provider source. Last reviewed: 2026-12-29.

## Contents

- [Getting Started / Quick Start](#getting-started--quick-start)
- [Core Concepts and Best Practices](#core-concepts-and-best-practices)
- [Resource and data-source reference](#resource-and-data-source-reference)
- [Security Best Practices](#security-best-practices)
- [Appendices](#appendices)
- [Workflow guides](#guides)

## Getting Started / Quick Start

### Who should use this guide

This guide is for platform engineers, application teams, and operators managing VayuCloud infrastructure with Terraform or OpenTofu.

### Prerequisites

- A VayuCloud account with access to the required engagement and endpoint.
- Terraform 1.0 or later, or OpenTofu.
- Network access to the VayuCloud APIs.
- Credentials supplied through an approved secret mechanism.

### Install the provider

Declare the provider in `required_providers`, then run `terraform init` or `tofu init`. For local provider development, see the installation instructions in the repository [README](../README.md).

### Configure authentication

Use `VAYU_USERNAME` and `VAYU_PASSWORD`, or provider arguments. Provider arguments take precedence when both are supplied. See [Security Best Practices](#security-best-practices) before placing credentials in files or CI variables.

### Create your first resource

Start with an existing network zone, or follow the dependency flow in [Core Concepts](#core-concepts-and-best-practices). A first VM normally uses image and flavor data sources:

```hcl
data "vayucloud_virtualmachine_image" "selected" {
  zone_id = var.zone_id
}

data "vayucloud_virtualmachine_flavor" "selected" {
  zone_id = var.zone_id
}

resource "vayucloud_virtualmachine" "example" {
  name       = "example-vm"
  vm_purpose = "WEB"
  image_id   = data.vayucloud_virtualmachine_image.selected.images[0].id
  flavor_id  = data.vayucloud_virtualmachine_flavor.selected.flavors[0].id
  zone_id    = var.zone_id
  iops       = 1
  is_kdump_or_page_enabled = "No"
}
```

### Managed PaaS (optional)

PaaS resources use engagement-scoped identifiers (`business_unit_id`, `environment_id`, `endpoint_id`, or `zone_id` for VKS). Discover values with data sources, then provision a service or cluster:

```hcl
data "vayucloud_paas_datacenter_per_engagement" "dc" {}
data "vayucloud_business_unit_per_engagement" "bu" {}
data "vayucloud_environments_per_engagement" "env" {}

data "vayucloud_postgres_flavors" "flavors" {}
data "vayucloud_postgres_versions" "versions" {}

resource "vayucloud_postgres" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = data.vayucloud_postgres_flavors.flavors.flavors[0].name
  version          = data.vayucloud_postgres_versions.versions.versions[0].name
  username         = "postgres_admin"
  password         = var.instance_password
  replicas         = "1"
  storage_capacity = 20
}
```

For VKS, use `vayucloud_kubernetes_versions`, `vayucloud_kubernetes_flavors`, `vayucloud_kubernetes_cni`, and `vayucloud_kubernetes_add_ons` with [`vayucloud_kubernetes_cluster`](resources/kubernetes_cluster.md). See [PaaS and managed services](reference/paas.md) and `examples/PaaS/`.

### Run init, plan, and apply

```shell
terraform init
terraform plan
terraform apply
```

Use `tofu` instead of `terraform` for OpenTofu. Review replacement actions, public-IP changes, and sensitive values in the plan before approval.

### Understand resources versus data sources

Resources manage lifecycle. Data sources discover existing objects and catalog values. Use a data source when the platform object already exists or when a catalog identifier should be selected by a stable filter.

### Use the detailed reference

The [resource and data-source reference](#resource-and-data-source-reference) groups each resource with its related data sources. The linked pages under each family retain the complete argument and attribute documentation.

## Core Concepts and Best Practices

Use this section to understand how the VayuCloud provider maps Terraform or OpenTofu configuration to platform resources.

### Resources and data sources

Resources create, update, and destroy infrastructure. Data sources read infrastructure that already exists and expose its attributes to configuration. A data source never creates or changes the object it reads.

Names ending in `_list` return collections. The corresponding singular data source normally reads one object by identifier. List data sources may support a `filter` block; check the linked reference page for the exact filter names.

### Build from the platform dependencies

Most configurations follow this order:

1. Firewall and account context
2. Business unit and environment
3. Network zone
4. Virtual machine, storage, or network service
5. Optional load balancer, VPN, security group, NAS, or S3 resources
6. Public IP associations and firewall rules

Use data sources when an earlier object already exists. Terraform references create implicit dependencies; use `depends_on` only when an API-side dependency is not represented by an attribute reference.

### Asynchronous operations

The provider waits for platform audit completion for long-running operations. Applies that create firewalls, virtual machines, load balancers, NAS resources, or similar services can take several minutes. Do not add shell sleeps or separate polling resources.

Plan pipeline timeouts and change windows accordingly. A failed audit is reported as a Terraform diagnostic and should be investigated before retrying.

#### Status fields

`status` usually describes the last provider-tracked audit operation. Resource-specific fields such as `power_status`, `vpn_status`, or `ci_status` describe the platform object's current state. Do not treat these fields as interchangeable or duplicate them in module outputs without naming the distinction.

#### Response codes

`response_code` is returned by the underlying API envelope and is not a universal HTTP status field. Some action-state APIs use `0` for success, while account APIs may return an HTTP-style success code such as `200`. Use the resource or data-source page for the relevant endpoint and rely on provider diagnostics for failures.

### Replacement and in-place updates

Each reference page identifies arguments that force replacement and arguments that can be updated in place. Treat identifiers, parent relationships, and platform identity fields as replacement-sensitive unless the page explicitly says otherwise.

For grow-only storage, increasing a size is supported but shrinking is not. For load balancers and virtual services, pin the assigned VIP before attaching a dependent public IP when the platform or provider version requires a stable address.

### Imports and drift

Import existing objects using the identifier documented on the resource page, then run `plan`. Some platform values are not returned by read APIs and must remain in configuration after import. Review the import notes before accepting a plan.

### Terraform and OpenTofu

The provider uses the same resource and data-source names with both tools. Replace `terraform` with `tofu` in command examples when using OpenTofu.

Recommended workflow:

```shell
terraform fmt
terraform init
terraform validate
terraform plan
terraform apply
```

For OpenTofu:

```shell
tofu fmt
tofu init
tofu validate
tofu plan
tofu apply
```

### Configuration practices

- Pin provider versions in release and production configurations.
- Keep environment-specific values in variables or approved variable files.
- Prefer data sources over copied platform identifiers where discovery is available.
- Keep resource names stable; changing a Terraform address can cause replacement.
- Review generated plans for replacement and public-IP dissociation before applying.
- Do not commit credentials, private keys, or state files.

## Resource and data-source reference

Start with a family page, then open the linked resource or data-source detail:

- [Account and resource groups](reference/account.md)
- [Network and connectivity](reference/network.md)
- [Virtual machines and compute](reference/compute.md)
- [NAS file storage](reference/storage.md)
- [S3 and VCS object storage](reference/object-storage.md)
- [Security groups](reference/security-groups.md)
- [PaaS and managed services](reference/paas.md)

For dependency order and asynchronous-operation coverage, see [Resources and data sources overview](resourcesAndDatasource.md).

## Complete inventory

The family pages above are the recommended navigation path. This compact inventory is retained for search and quick lookup; open the linked page for complete documentation.

PaaS managed services, VKS, and engagement-scoped data sources are **not** duplicated in the tables below. See [PaaS and managed services](reference/paas.md) and [Resources and data sources overview](resourcesAndDatasource.md).

- **Single-object data sources** resolve one resource by identifier.
- **List data sources** (names ending in `_list`) return collections and often support optional `filter` blocks for client-side narrowing.

### Resources

| Resource | Description |
|----------|-------------|
| [`vayucloud_network_firewall`](resources/network_firewall.md) | Network firewall appliance (throughput and bandwidth) |
| [`vayucloud_network_firewall_rule`](resources/network_firewall_rule.md) | Firewall allow/deny rule (internet, zone, NAS, VCS, load balancer) |
| [`vayucloud_network_lb`](resources/network_lb.md) | Load balancer on a firewall (enable, bandwidth, disable); requires `zone_id` for VS/pool preflight |
| [`vayucloud_network_lb_virtualservice`](resources/network_lb_virtualservice.md) | HAProxy virtual service (listener, pool, monitors) |
| [`vayucloud_network_lb_ssl_profile`](resources/network_lb_ssl_profile.md) | SSL client certificate upload for HTTPS virtual services |
| [`vayucloud_network_c2s_vpn`](resources/network_c2s_vpn.md) | C2S VPN on a firewall (pricing model and users) |
| [`vayucloud_network_c2s_vpn_user`](resources/network_c2s_vpn_user.md) | C2S VPN users only (add, remove, password reset) |
| [`vayucloud_resource_group_business_unit`](resources/resource_group_business_unit.md) | Business unit under a firewall (`firewall_id` and name only) |
| [`vayucloud_resource_group_environment`](resources/resource_group_environment.md) | Environment within a business unit |
| [`vayucloud_network_zone`](resources/network_zone.md) | Network zone for virtual machine placement |
| [`vayucloud_network_public_ip`](resources/network_public_ip.md) | Associate a public IP with a zone, VM, firewall, bare metal, or load balancer |
| [`vayucloud_file_server`](resources/file_server.md) | NAS file server (vserver) |
| [`vayucloud_file_storage_volume`](resources/file_storage_volume.md) | NAS file storage volume |
| [`vayucloud_file_storage_export_policy`](resources/file_storage_export_policy.md) | NAS export client IP attachment |
| [`vayucloud_extend_nas_zone`](resources/extend_nas_zone.md) | Extend NAS VLAN zone for a vserver |
| [`vayucloud_s3_domain`](resources/s3_domain.md) | S3 (VCS) domain on a firewall |
| [`vayucloud_s3_bucket`](resources/s3_bucket.md) | S3 bucket in a domain |
| [`vayucloud_s3_user`](resources/s3_user.md) | S3 service user |
| [`vayucloud_s3_token`](resources/s3_token.md) | S3 access token |
| [`vayucloud_virtualmachine`](resources/virtualmachine.md) | Virtual machine |
| [`vayucloud_virtualmachine_blockstorage`](resources/virtualmachine_blockstorage.md) | Extra block volume attached to a virtual machine |
| [`vayucloud_virtualmachine_state`](resources/virtualmachine_state.md) | Power actions for an existing virtual machine |
| [`vayucloud_security_group`](resources/security_group.md) | Security group and rules on a firewall |
| [`vayucloud_virtualmachine_security_group_association`](resources/virtualmachine_security_group_association.md) | Attach security groups to a virtual machine |

### Data sources

| Data source | Description |
|-------------|-------------|
| [`vayucloud_account_engagement`](data-sources/account_engagement.md) | Engagements (by name or filter) |
| [`vayucloud_account_location`](data-sources/account_location.md) | Endpoints for an engagement |
| [`vayucloud_network_firewall`](data-sources/network_firewall.md) | Single firewall by ID |
| [`vayucloud_network_firewall_list`](data-sources/network_firewall_list.md) | Firewalls for an engagement and endpoint |
| [`vayucloud_network_firewall_rule`](data-sources/network_firewall_rule.md) | Single firewall rule by firewall ID and rule ID |
| [`vayucloud_network_firewall_rule_list`](data-sources/network_firewall_rule_list.md) | Firewall rules on a firewall |
| [`vayucloud_network_lb`](data-sources/network_lb.md) | Single load balancer by ID |
| [`vayucloud_network_lb_list`](data-sources/network_lb_list.md) | Load balancers for an engagement and endpoint |
| [`vayucloud_network_lb_virtualservice_options`](data-sources/network_lb_virtualservice_options.md) | Virtual service wizard options (zones, protocols, monitors) |
| [`vayucloud_network_lb_ssl_profiles`](data-sources/network_lb_ssl_profiles.md) | Uploaded SSL certificate profiles on a load balancer |
| [`vayucloud_network_c2s_vpn`](data-sources/network_c2s_vpn.md) | C2S VPN details for a firewall |
| [`vayucloud_network_c2s_vpn_users`](data-sources/network_c2s_vpn_users.md) | C2S VPN usernames for a firewall |
| [`vayucloud_network_zone`](data-sources/network_zone.md) | Single zone by ID |
| [`vayucloud_network_zone_list`](data-sources/network_zone_list.md) | Zones in an environment |
| [`vayucloud_network_public_ips`](data-sources/network_public_ips.md) | Public IP inventory for a firewall or engagement |
| [`vayucloud_file_server`](data-sources/file_server.md) | Single NAS vserver by ID |
| [`vayucloud_file_server_list`](data-sources/file_server_list.md) | NAS vservers for an engagement and endpoint |
| [`vayucloud_file_storage`](data-sources/file_storage.md) | Single NAS volume by name |
| [`vayucloud_nas_vlan_zone`](data-sources/nas_vlan_zone.md) | Whether a NAS VLAN zone exists for engagement/endpoint |
| [`vayucloud_s3_domain`](data-sources/s3_domain.md) | Single S3 domain |
| [`vayucloud_s3_domain_list`](data-sources/s3_domain_list.md) | S3 domains for engagement/endpoint |
| [`vayucloud_s3_bucket`](data-sources/s3_bucket.md) | Single S3 bucket |
| [`vayucloud_s3_bucket_list`](data-sources/s3_bucket_list.md) | Buckets in a domain |
| [`vayucloud_s3_object`](data-sources/s3_object.md) | S3 object metadata |
| [`vayucloud_s3_object_list`](data-sources/s3_object_list.md) | Objects in a bucket |
| [`vayucloud_s3_user`](data-sources/s3_user.md) | Single S3 user |
| [`vayucloud_s3_user_list`](data-sources/s3_user_list.md) | Users in a domain |
| [`vayucloud_s3_token`](data-sources/s3_token.md) | S3 token metadata |
| [`vayucloud_s3_token_list`](data-sources/s3_token_list.md) | Tokens in a domain |
| [`vayucloud_resource_group_business_unit`](data-sources/resource_group_business_unit.md) | Single business unit by ID (name; no users) |
| [`vayucloud_resource_group_business_unit_list`](data-sources/resource_group_business_unit_list.md) | Business units on a firewall (ID and name) |
| [`vayucloud_resource_group_environment`](data-sources/resource_group_environment.md) | Single environment by ID |
| [`vayucloud_resource_group_environment_list`](data-sources/resource_group_environment_list.md) | Environments in a business unit |
| [`vayucloud_virtualmachine`](data-sources/virtualmachine.md) | Single virtual machine by instance ID |
| [`vayucloud_virtualmachine_blockstorage`](data-sources/virtualmachine_blockstorage.md) | One attached volume on a VM by instance and volume ID |
| [`vayucloud_virtualmachine_list`](data-sources/virtualmachine_list.md) | Virtual machines in a zone |
| [`vayucloud_virtualmachine_image`](data-sources/virtualmachine_image.md) | Image catalog for a zone |
| [`vayucloud_virtualmachine_flavor`](data-sources/virtualmachine_flavor.md) | Flavor catalog for a zone |
| [`vayucloud_account_engagement_auditlog`](data-sources/account_engagement_auditlog.md) | Audit log entries |
| [`vayucloud_auditlog_details`](data-sources/auditlog_details.md) | Detailed audit log entry |
| [`vayucloud_list_security_group`](data-sources/list_security_group.md) | Security groups on a firewall |
| [`vayucloud_list_security_group_rules`](data-sources/list_security_group_rules.md) | Rules for a security group |
| [`vayucloud_virtualmachine_list_security_group_rules`](data-sources/virtualmachine_list_security_group_rules.md) | Security groups and rules on a VM, grouped by port |

For a dependency-oriented walkthrough and consolidated reference, see [Resources and data sources overview](resourcesAndDatasource.md).

### Guides

| Guide | Description |
|-------|-------------|
| [Load balancer (HAProxy)](guides/load_balancer.md) | End-to-end LB → SSL → virtual service → public IP; imports, VIP pinning, and operations |
| [Firewall to VM](guides/firewall_to_vm.md) | Firewall → zone → VM; firewall rules, C2S VPN, and security groups |
| [NAS operations](guides/nas_operations.md) | File server, volumes, export policies, extend NAS zone, zone↔NAS rules |
| [S3 operations](guides/s3_operations.md) | VCS domain, buckets, users, tokens, objects, public IP, and `ill_to_vcs` |

## Security Best Practices

Treat provider configuration, state, plans, logs, and certificate material as sensitive operational data.

### Credential handling

Prefer `VAYU_USERNAME` and `VAYU_PASSWORD` environment variables or a CI secret store over literal credentials in `.tf` files. Provider arguments override environment variables when both are set.

Supply resource secrets (for example C2S VPN `vpn_user_initial_password`) through an approved secrets mechanism or `TF_VAR_*` environment variables. Do not commit `.tfvars` files containing credentials. If a local `.tfvars` file is used, ensure that it is excluded from source control, restrict its permissions, and rotate credentials if they are exposed.

### CI/CD

- Store credentials in the CI platform's encrypted secret store.
- Mask username, password, tokens, and API responses in job logs.
- Use short-lived or least-privilege identities where the platform supports them.
- Separate plan and apply permissions.
- Restrict who can approve applies affecting production engagements.

### Certificates and private keys

`vayucloud_network_lb_ssl_profile` reads PEM content with `file()` and uploads it to the load balancer. Keep certificate and private-key files outside the repository or inject them into the runner just before apply.

Never commit private keys, use them as ordinary output values, or print their contents during troubleshooting. Remove temporary copies after the run and rotate a key if it reaches source control, logs, plans, or shared state.

### State and plan protection

Terraform/OpenTofu state can contain passwords, tokens, assigned IPs, and other sensitive values even when the schema marks them sensitive. Protect state as if it were a credential:

- Use an encrypted remote backend with access control and versioning.
- Enable locking where supported.
- Restrict state readers and writers to the smallest required group.
- Encrypt state backups and remove obsolete copies.
- Do not upload `.terraform`, `terraform.tfstate`, `*.tfplan`, or debug logs to public artifacts.
- Review plan storage and CI retention policies.

Use a backend appropriate for your organization's security and recovery requirements. Local state is suitable only for controlled, temporary development.

### Troubleshooting safely

Use debug logging only for the shortest practical interval. Review logs before sharing them externally; authorization headers, request bodies, passwords, and platform response data may be sensitive.

When requesting support, provide the resource type, operation, audit identifier, timestamp, and sanitized diagnostic message. Do not send credentials, private keys, complete state files, or unredacted plans.

## Appendices

### Terminology and abbreviations

- **VayuCloud** — the cloud platform managed by this provider.
- **Virtual machine (VM)** — a compute instance placed in a network zone.
- **Asynchronous operation** — an API operation completed through an audit workflow; the provider polls until completion.
- **C2S VPN** — client-to-site VPN.
- **VCS** — the VayuCloud S3-compatible object-storage service.
- **VIP** — virtual IP address used by a load-balancer virtual service.
- **IOPS** — storage performance tier expressed as **1**, **3**, or **5** IOPS/GB in Terraform configuration (not an absolute IOPS count such as a fixed baseline). The platform derives effective throughput from tier and volume size. Do not use legacy absolute-IOPS values in examples until that model is available in production.
- **Certificate** — PEM-encoded certificate material; use “certificate” consistently rather than “cert” in configuration documentation.

### Naming conventions

Use lowercase snake case for Terraform addresses and provider arguments. Use stable, descriptive names for Terraform blocks, and include the environment when the same service exists more than once.

Provider type names always use the `vayucloud_` prefix. List data sources use a `_list` suffix; collection attributes use plural names such as `virtual_machines`, `images`, or `flavors`.

### Known limitations

- Platform operations can take minutes and may require long CI job timeouts.
- Some read APIs do not return every create-time argument; imported resources may need those arguments retained in configuration.
- Storage expansion is generally grow-only.
- Load-balancer virtual-service VIPs should be retained before creating dependent public-IP associations.
- Secrets returned only during creation cannot be recovered from a later read; retain them in an approved secret system when needed.

### Security considerations

See [Security Best Practices](#security-best-practices) for credential handling, certificate files, state protection, and safe troubleshooting.

### Change history

This documentation set is maintained with the provider source. Record user-visible changes here when resource behavior, supported attributes, examples, or security guidance changes.

### Support and escalation path

1. Validate the configuration and review the resource-specific behavior notes.
2. Check the audit identifier and sanitized error diagnostic.
3. Reproduce with the smallest configuration that still fails.
4. Escalate through the VayuCloud support process with provider version, Terraform/OpenTofu version, resource type, operation, timestamp, audit ID, and redacted logs.

Never include credentials, private keys, complete state files, or unredacted plans in a support request.

## How the pieces fit together (high level)

Most teams build from the **outside in**: secure the network first, then organize the account, then add the network space for apps, and finally create virtual machines. You can follow the same story in one automation configuration, or skip steps when something already exists in your tenant.

1. **Sign in** — You provide a username and password (or equivalent secrets). The tool uses them to access VayuCloud on your behalf.
2. **Know your account context** — Confirm which **engagement** (account or project context) and **endpoint** (location or site) you are using. Your configuration can look these up automatically when needed.
3. **Network firewall** — Establishes the perimeter and connectivity for your network.
4. **Business unit** — Groups your resources under that firewall for organization and access.
5. **Environment** — A named stage inside the business unit (for example *Production* or *Development*).
6. **Network zone** — The segment where virtual machines get IP addresses and attach to the network.
7. **Virtual machine** — You pick an **operating system image** and a **size (flavor)**, then create the VM in that zone.
8. **Load balancer** *(optional)* — Enable HAProxy (or platform-determined type) on a firewall with **`zone_id`**, bandwidth, and pricing. See the [Load balancer guide](guides/load_balancer.md).
9. **SSL profile** *(optional)* — Upload a client certificate when the virtual service uses HTTPS.
10. **Virtual service** *(optional)* — Front-end listener and backend pool; reuse **`zone_id`** from the load balancer; discover pool VMs with `vayucloud_virtualmachine_list`.
11. **Public IP** *(optional)* — Associate a public IP to the virtual service VIP on the load balancer.
12. **Extra block storage** *(optional)* — Attach additional disks beyond the VM’s root volume when capacity or separation is needed.
13. **Power actions** *(optional)* — Start, stop, suspend, or reboot an existing VM when you need to change runtime state.
14. **Security groups** *(optional)* — Create or adopt a group and rules, then attach groups to a VM.
15. **NAS file storage** *(optional)* — File server → volume → export policy; optional NAS VLAN zone and `extend_nas_zone`; zone↔NAS firewall rules.
16. **S3 (VCS)** *(optional)* — Domain on a firewall → bucket, user, token, objects; optional public IP and `ill_to_vcs` firewall rule.

**Already have infrastructure?** If firewalls, zones, or VMs already exist in VayuCloud, your configuration can **reference** them instead of creating new ones—you do not have to build the full chain every time.

### For Terraform and OpenTofu users

The numbered flow above matches this provider in order: sign-in via the provider block → optional engagement and endpoint **data sources** → **resources** for firewall, business unit, environment, and zone → image/flavor **data sources** and the virtual machine **resource** → optional **load balancer** (with `zone_id`), **SSL profile**, and **virtual service** for HAProxy → optional **public IP** on the VS VIP → optional **virtual machine block storage** and virtual machine **state** for disks and power. Resource and data source names are listed in the tables in this document.

## Capabilities

| Capability | Details |
|------------|---------|
| Asynchronous operations | Create, update, delete, and relevant power actions wait for audit completion where the platform requires it. |
| Discovery | List and single-object data sources for engagements, endpoints, firewalls, zones, resource groups, and virtual machines. |
| Filtering | Many list data sources support `filter` blocks to narrow results after the API returns data. |
| Validation | Mutating operations typically verify referenced identifiers (engagement, endpoint, firewall, business unit, environment, zone) before proceeding. |
| Import | Supported where documented on individual resource pages (`terraform import` / `tofu import`). |

## Authentication

Configure credentials in the `provider "vayucloud"` block and/or with environment variables. **Values set in the provider block take precedence** over the environment when both are supplied.

| Setting | Argument | Environment variable |
|---------|----------|----------------------|
| Username | `username` | `VAYU_USERNAME` |
| Password | `password` | `VAYU_PASSWORD` |
| HTTP timeout in seconds (optional) | `timeout` | `VAYU_TIMEOUT` |

API endpoints are defined by the product; they are not configurable in the provider.

## Example usage

The following configuration declares the provider, resolves an engagement, and creates a firewall.

```hcl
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

data "vayucloud_account_engagement" "by_name" {
  filter {
    name   = "engagement_name"
    values = ["My Engagement"]
  }
}

resource "vayucloud_network_firewall" "example" {
  engagement_id         = data.vayucloud_account_engagement.by_name.engagements[0].id
  endpoint_id           = {{endpoint_id}}
  firewall_display_name = "my-firewall"
  firewall_throughput   = "10Mbps"
  internet_bandwidth    = "10Mbps"
}
```

## Installation and CLI

Add the provider to `required_providers`, then initialize the working directory:

- **Terraform:** `terraform init`
- **OpenTofu:** `tofu init`

Run `terraform plan` / `apply` or `tofu plan` / `apply` as usual.

For verbose troubleshooting, set `TF_LOG=DEBUG`. To use a locally built provider binary during development, configure a **development overrides** block in the Terraform CLI configuration file (see the HashiCorp Terraform documentation for `terraform.rc` / `.terraformrc` and your operating system).

## Argument reference

| Argument | Type | Description |
|----------|------|-------------|
| `username` | String, sensitive | Required for API access unless `VAYU_USERNAME` is set. |
| `password` | String, sensitive | Required unless `VAYU_PASSWORD` is set. |
| `timeout` | Number | HTTP client timeout in **seconds**. Default `60`. May be set with `VAYU_TIMEOUT`. |

## See also

- [Resources and data sources overview](resourcesAndDatasource.md) — Dependencies and quick reference.
- [Load balancer guide](guides/load_balancer.md) — HAProxy end-to-end walkthrough.
- [Firewall to VM guide](guides/firewall_to_vm.md) — Perimeter, VM, rules, VPN, security groups.
- [NAS operations guide](guides/nas_operations.md) — NAS vserver through export and firewall rules.
- [S3 operations guide](guides/s3_operations.md) — VCS domain through objects and public access.
