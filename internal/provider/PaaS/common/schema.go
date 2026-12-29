// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

// Package common holds shared schema descriptions and attribute helpers for PaaS resources.
//
// It centralizes Terraform attribute descriptions and reusable schema builders so PaaS
// resource and data source implementations stay consistent with IaaS naming where applicable.
package common

import (
	"fmt"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Attribute descriptions aligned with IaaS where the Terraform attribute name matches.
//
// Each pair (Desc/MD) provides plain-text and Markdown variants for the same attribute text.
const (
	AttrEngagementNameDesc = "Engagement name."
	AttrEngagementNameMD   = "Engagement name."

	AttrBusinessUnitDesc = "Business unit name."
	AttrBusinessUnitMD   = "Business unit name."

	AttrBusinessUnitIDDesc       = "Business unit identifier."
	AttrBusinessUnitIDMD         = "Business unit identifier."
	AttrBusinessUnitIDResourceMD = "Business unit identifier. Changing forces replacement."

	AttrEnvironmentDesc = "Environment name."
	AttrEnvironmentMD   = "Environment name."

	AttrEnvironmentIDDesc       = "Environment identifier."
	AttrEnvironmentIDMD         = "Environment identifier."
	AttrEnvironmentIDResourceMD = "Environment identifier. Changing forces replacement."

	AttrEndpointIDDesc = "Endpoint ID."
	AttrEndpointIDMD   = "Endpoint ID (portal endpoint identifier)."

	AttrEndpointIDFilterDesc = "Filter by endpoint ID."
	AttrEndpointIDFilterMD   = "Filter by endpoint ID."

	AttrZoneIDDesc = "Zone ID where the cluster will be created."
	AttrZoneIDMD   = "Zone ID where the cluster will be created."

	AttrAuditIDDesc = "Audit identifier from the create operation. Not updated on read or update."
	AttrAuditIDMD   = "Audit identifier from the create operation. Not updated on read or update."

	AttrPasswordDesc = "Password (8–50 characters; must include uppercase, lowercase, digit, and special character from the allowed set)."
	AttrPasswordMD   = "Password (8–50 characters; must include uppercase, lowercase, digit, and special character from the allowed set)."
)

// PaaS-specific attribute descriptions (no matching IaaS schema field name).
//
// These constants cover deployment scope, sizing, credentials, and list-filter attributes
// that are unique to managed PaaS services.
const (
	AttrEndpointDisplayNameDesc = "Endpoint display name."
	AttrEndpointDisplayNameMD   = "Endpoint display name. Use the `vayucloud_paas_datacenter_per_engagement` data source to list valid values."

	AttrClusterDesc = "Hosting Kubernetes cluster name."
	AttrClusterMD   = "Hosting Kubernetes cluster name."

	AttrInstanceNameDesc = "Unique deployment name within the PaaS namespace."
	AttrInstanceNameMD   = "Unique deployment name within the PaaS namespace. Changing forces replacement."

	AttrInstanceFlavorDesc = "SKU or flavor code for the managed service."
	AttrInstanceFlavorMD   = "SKU or flavor code for the managed service."

	AttrStorageCapacityDesc = "Persistent volume size in GB."
	AttrStorageCapacityMD   = "Persistent volume size in GB."

	AttrTagsResourceDesc = "Engagement tags to associate with the service."
	AttrTagsResourceMD   = "Engagement tags to associate with the service. Tags must already exist on the engagement.\n\nEach block must include `id`, `name`, and `description` (OpenAPI `tagSpec`)."

	AttrTagsDataSourceListDesc = "Tags on the engagement."
	AttrTagsDataSourceListMD   = "Tags on the engagement. Use tag `name` (and `id`) values on PaaS resource `tags` blocks."

	AttrUsernameDesc = "Administrator username for the managed application."
	AttrUsernameMD   = "Administrator username for the managed application."

	AttrReplicasDesc = "Number of replicas."
	AttrReplicasMD   = "Number of replicas."

	AttrVersionDesc      = "Software version to deploy."
	AttrVersionMD        = "Software version to deploy."
	AttrVersionReplaceMD = "Software version to deploy. Changing forces replacement."

	AttrFiltersDesc = "Optional filters to narrow list results."
	AttrFiltersMD   = "Optional filters to narrow list results.\n\nWhen `environment_ids` is set, `business_unit_ids` must also be provided."

	AttrPlatformBackupDesc = "Whether platform-managed backup is enabled (`true` or `false`)."
	AttrPlatformBackupMD   = "Whether platform-managed backup is enabled (`true` or `false`). Optional and computed on managed services; defaults to `false` at create when omitted."

	AttrDisableS3BackupDesc = "When `true`, external object-store (S3) backup is off. Computed from the service object-store API flag on read; set `true` on update to disable via resizeBackup."
	AttrDisableS3BackupMD   = "When `true`, external object-store (S3) backup is off. On read, computed from `postgresBackup`, `mysqlBackup`, or `documentdbBackup`. Set to `true` on update to disable S3 backup (once, on false→true). While `true`, changes to `enable_*_backup` do not re-enable S3 until this is set back to `false`."

	AttrIngressURLDesc = "Ingress IP or URL exposed for the managed service instance."
	AttrIngressURLMD   = "Ingress IP or URL (`ingressUrl` from the PaaS API) exposed for the managed service instance."

	AttrServicePortsDesc = "Service port numbers exposed for the managed service instance."
	AttrServicePortsMD   = "Service port numbers (`ports` from the PaaS API) exposed for the managed service instance."

	AttrPostgresReadWritePortDesc = "PostgreSQL read-write service port."
	AttrPostgresReadWritePortMD   = "PostgreSQL read-write service port (`readWritePort` from the PaaS API)."

	AttrPostgresReadPortDesc = "PostgreSQL read-only service port."
	AttrPostgresReadPortMD   = "PostgreSQL read-only service port (`readPort` from the PaaS API)."

	AttrAPIStatusDesc = "The API response status (e.g., 'success')."
	AttrAPIStatusMD   = "The API response status (e.g., `success`)."
)

// AttrResourceIDDesc returns an IaaS-style description for a computed resource identifier.
func AttrResourceIDDesc(resourceName string) string {
	return fmt.Sprintf("Unique identifier of the %s (resource ID / CI Master ID after read).", resourceName)
}

// Resource attribute helpers (production defaults: RequiresReplace on scope, UseStateForUnknown on computed IDs).

// ResourceInstanceName returns the instance name schema for PaaS resources.
//
// Purpose: Provide a consistent deployment name attribute for managed PaaS services.
// Description: Marks the attribute as required and applies RequiresReplace so changes force resource replacement.
// Returns: A configured schema.StringAttribute using shared instance name descriptions.
// Side effects: none
func ResourceInstanceName() schema.StringAttribute {
	return schema.StringAttribute{
		Description:         AttrInstanceNameDesc,
		MarkdownDescription: AttrInstanceNameMD,
		Required:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.RequiresReplace(),
		},
	}
}

// ResourceComputedID returns a computed string ID attribute for PaaS resources.
//
// It applies UseStateForUnknown so the platform-assigned identifier is preserved
// across plans instead of showing "(known after apply)" on every diff, matching
// the convention used by the IaaS reference resources.
func ResourceComputedID(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Description:         description,
		MarkdownDescription: description,
		Computed:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// ResourceS3BackupStatus returns the S3 backup status schema for PaaS resources.
func ResourceS3BackupStatus() schema.StringAttribute {
	return schema.StringAttribute{
		Description:         "S3 backup status.",
		MarkdownDescription: "S3 backup status.",
		Computed:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// ResourceEngagementTags returns the standard OpenAPI tagSpec list schema for PaaS resources.
func ResourceEngagementTags() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description:         AttrTagsResourceDesc,
		MarkdownDescription: AttrTagsResourceMD,
		Optional:            true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"id": schema.Int64Attribute{
					Description:         "Platform tag identifier.",
					MarkdownDescription: "Platform tag identifier.",
					Required:            true,
				},
				"name": schema.StringAttribute{
					Description:         "Tag name.",
					MarkdownDescription: "Tag name.",
					Required:            true,
				},
				"description": schema.StringAttribute{
					Description:         "Tag description or value.",
					MarkdownDescription: "Tag description or value.",
					Required:            true,
				},
			},
		},
	}
}

// ResourceBusinessUnitID returns the business unit ID schema for PaaS resources.
func ResourceBusinessUnitID() schema.Int64Attribute {
	return schema.Int64Attribute{
		Description:         AttrBusinessUnitIDDesc,
		MarkdownDescription: AttrBusinessUnitIDResourceMD,
		Required:            true,
		PlanModifiers: []planmodifier.Int64{
			int64planmodifier.RequiresReplace(),
		},
	}
}

// ResourceEnvironmentID returns the environment ID schema for PaaS resources.
func ResourceEnvironmentID() schema.Int64Attribute {
	return schema.Int64Attribute{
		Description:         AttrEnvironmentIDDesc,
		MarkdownDescription: AttrEnvironmentIDResourceMD,
		Required:            true,
		PlanModifiers: []planmodifier.Int64{
			int64planmodifier.RequiresReplace(),
		},
	}
}

// ResourceZoneID returns the zone ID schema for PaaS Kubernetes cluster resources.
func ResourceZoneID() schema.Int64Attribute {
	return schema.Int64Attribute{
		Description:         AttrZoneIDDesc,
		MarkdownDescription: AttrZoneIDMD,
		Required:            true,
		PlanModifiers: []planmodifier.Int64{
			int64planmodifier.RequiresReplace(),
		},
	}
}

// ResourceAuditID returns the audit ID schema for PaaS resources.
//
// Purpose: Surface the platform audit identifier returned after resource creation.
// Description: Marks the attribute as computed and uses UseStateForUnknown to avoid spurious diffs on first apply.
// Returns: A configured schema.StringAttribute using shared audit ID descriptions.
// Side effects: none
func ResourceAuditID() schema.StringAttribute {
	return schema.StringAttribute{
		Description:         AttrAuditIDDesc,
		MarkdownDescription: AttrAuditIDMD,
		Computed:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// resourceOptionalComputedString returns a computed string that may be absent until refresh.
func resourceOptionalComputedString(description, markdownDescription string) schema.StringAttribute {
	return schema.StringAttribute{
		Description:         description,
		MarkdownDescription: markdownDescription,
		Computed:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// dataSourceOptionalComputedString returns a computed string for list data source nested attributes.
func dataSourceOptionalComputedString(description, markdownDescription string) dschema.StringAttribute {
	return dschema.StringAttribute{
		Description:         description,
		MarkdownDescription: markdownDescription,
		Computed:            true,
	}
}

// ResourceDisableS3Backup is the optional computed toggle for disabling object-store backup on update.
func ResourceDisableS3Backup() schema.BoolAttribute {
	return schema.BoolAttribute{
		Description:         AttrDisableS3BackupDesc,
		MarkdownDescription: AttrDisableS3BackupMD,
		Optional:            true,
		Computed:            true,
		PlanModifiers: []planmodifier.Bool{
			boolplanmodifier.UseStateForUnknown(),
		},
	}
}

// ResourceIngressURL returns the computed ingress URL from the managed-service API.
func ResourceIngressURL() schema.StringAttribute {
	return resourceOptionalComputedString(AttrIngressURLDesc, AttrIngressURLMD)
}

// ResourceOptionalComputedStringAttr is optional and computed with UseStateForUnknown (safe on update refresh).
func ResourceOptionalComputedStringAttr(description, markdownDescription string) schema.StringAttribute {
	return schema.StringAttribute{
		Description:         description,
		MarkdownDescription: markdownDescription,
		Optional:            true,
		Computed:            true,
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
		},
	}
}

// ResourcePlatformBackup is the standard optional+computed Commvault/S3 backup flag on managed services.
func ResourcePlatformBackup() schema.StringAttribute {
	return ResourceOptionalComputedStringAttr(AttrPlatformBackupDesc, AttrPlatformBackupMD)
}

// ResourceRabbitMQDashboardURL is the computed RabbitMQ management UI URL.
func ResourceRabbitMQDashboardURL() schema.StringAttribute {
	return resourceOptionalComputedString(
		"RabbitMQ dashboard URL returned by the platform (computed from GET).",
		"Dashboard URL from the PaaS API `url` field.",
	)
}

// ResourceVCRIngressIP returns the computed private Istio ingress IP for shared VCR.
func ResourceVCRIngressIP() schema.StringAttribute {
	return resourceOptionalComputedString(
		"Private Istio ingress IP",
		"Private Istio ingress IP from `spec.istioIngress.privateIP` when present.",
	)
}

// ResourceVCRPublicIngressIP returns the computed public Istio ingress IP for shared VCR.
func ResourceVCRPublicIngressIP() schema.StringAttribute {
	return resourceOptionalComputedString(
		"Public Istio ingress IP from spec.istioIngress.publicIP when present.",
		"Public Istio ingress IP from `spec.istioIngress.publicIP` when present.",
	)
}

// DataSourceIngressURL is the data-source variant of ResourceIngressURL.
func DataSourceIngressURL() dschema.StringAttribute {
	return dataSourceOptionalComputedString(AttrIngressURLDesc, AttrIngressURLMD)
}

// ResourceServicePorts returns the computed list of service ports from the managed-service API.
func ResourceServicePorts() schema.ListAttribute {
	return schema.ListAttribute{
		Description:         AttrServicePortsDesc,
		MarkdownDescription: AttrServicePortsMD,
		Computed:            true,
		ElementType:         types.StringType,
		PlanModifiers: []planmodifier.List{
			listplanmodifier.UseStateForUnknown(),
		},
	}
}

// DataSourceServicePorts is the data-source variant of ResourceServicePorts.
func DataSourceServicePorts() dschema.ListAttribute {
	return dschema.ListAttribute{
		Description:         AttrServicePortsDesc,
		MarkdownDescription: AttrServicePortsMD,
		Computed:            true,
		ElementType:         types.StringType,
	}
}

// ResourcePostgresReadWritePort returns the computed PostgreSQL read-write port from the PaaS API.
func ResourcePostgresReadWritePort() schema.StringAttribute {
	return resourceOptionalComputedString(AttrPostgresReadWritePortDesc, AttrPostgresReadWritePortMD)
}

// ResourcePostgresReadPort returns the computed PostgreSQL read-only port from the PaaS API.
func ResourcePostgresReadPort() schema.StringAttribute {
	return resourceOptionalComputedString(AttrPostgresReadPortDesc, AttrPostgresReadPortMD)
}

// DataSourcePostgresReadWritePort is the data-source variant of ResourcePostgresReadWritePort.
func DataSourcePostgresReadWritePort() dschema.StringAttribute {
	return dataSourceOptionalComputedString(AttrPostgresReadWritePortDesc, AttrPostgresReadWritePortMD)
}

// DataSourcePostgresReadPort is the data-source variant of ResourcePostgresReadPort.
func DataSourcePostgresReadPort() dschema.StringAttribute {
	return dataSourceOptionalComputedString(AttrPostgresReadPortDesc, AttrPostgresReadPortMD)
}

// ResourceRedisAccessURL returns the computed Redis access URL from the managed-service API.
func ResourceRedisAccessURL() schema.StringAttribute {
	return resourceOptionalComputedString(
		"Redis Access URL.",
		"Redis Access URL. It will be used to access the Redis instance from the outside world.",
	)
}

// DataSourceRedisAccessURL is the data-source variant of ResourceRedisAccessURL.
func DataSourceRedisAccessURL() dschema.StringAttribute {
	return dataSourceOptionalComputedString(
		"Redis Access URL.",
		"Redis Access URL. It will be used to access the Redis instance from the outside world.",
	)
}

// ResourcePassword returns the password schema for PaaS resources.
//
// Purpose: Provide a sensitive password attribute with configurable required/optional semantics.
// Description: Always marks the attribute as sensitive; sets Required or Optional based on the required parameter.
// Parameters: required — when true the attribute is required; when false it is optional.
// Returns: A configured schema.StringAttribute using shared password descriptions.
// Side effects: none
func ResourcePassword(required bool) schema.StringAttribute {
	attr := schema.StringAttribute{
		Description:         AttrPasswordDesc,
		MarkdownDescription: AttrPasswordMD,
		Sensitive:           true,
	}
	if required {
		attr.Required = true
	} else {
		attr.Optional = true
	}
	return attr
}

// ResourceUsername returns the administrator username schema for PaaS resources.
//
// Purpose: Provide a consistent credentials username attribute across managed PaaS services.
// Description: Marks the attribute as required with no plan modifiers.
// Returns: A configured schema.StringAttribute using shared username descriptions.
// Side effects: none
func ResourceUsername() schema.StringAttribute {
	return schema.StringAttribute{
		Description:         AttrUsernameDesc,
		MarkdownDescription: AttrUsernameMD,
		Required:            true,
	}
}

// ResourceInstanceFlavorOptional returns the instance flavor schema as optional.
//
// Purpose: Expose SKU/flavor selection for services where flavor is not mandatory on create.
// Description: Marks the attribute as optional with no plan modifiers.
// Returns: A configured schema.StringAttribute using shared instance flavor descriptions.
// Side effects: none
func ResourceInstanceFlavorOptional() schema.StringAttribute {
	return schema.StringAttribute{
		Description:         AttrInstanceFlavorDesc,
		MarkdownDescription: AttrInstanceFlavorMD,
		Optional:            true,
	}
}

// ResourceInstanceFlavorRequired returns the instance flavor schema as required.
//
// Purpose: Expose SKU/flavor selection for services that require an explicit flavor on create.
// Description: Marks the attribute as required with no plan modifiers.
// Returns: A configured schema.StringAttribute using shared instance flavor descriptions.
// Side effects: none
func ResourceInstanceFlavorRequired() schema.StringAttribute {
	return schema.StringAttribute{
		Description:         AttrInstanceFlavorDesc,
		MarkdownDescription: AttrInstanceFlavorMD,
		Required:            true,
	}
}

// ResourceReplicasString returns the replica count schema as a required string.
//
// Purpose: Expose high-availability replica count for services that accept string-typed replica input.
// Description: Marks the attribute as required with no plan modifiers.
// Returns: A configured schema.StringAttribute using shared replica descriptions.
// Side effects: none
func ResourceReplicasString() schema.StringAttribute {
	return schema.StringAttribute{
		Description:         AttrReplicasDesc,
		MarkdownDescription: AttrReplicasMD,
		Required:            true,
	}
}

// ResourceReplicasInt64 returns the replica count schema as optional and computed int64.
func ResourceReplicasInt64() schema.Int64Attribute {
	return schema.Int64Attribute{
		Description:         AttrReplicasDesc,
		MarkdownDescription: AttrReplicasMD,
		Optional:            true,
		Computed:            true,
		PlanModifiers: []planmodifier.Int64{
			int64planmodifier.UseStateForUnknown(),
		},
	}
}

// ResourceStorageCapacityInt64 returns the storage capacity schema as optional and computed int64.
//
// Purpose: Expose persistent volume size in GB for services that use numeric capacity input.
// Description: Marks the attribute as optional and computed, and uses UseStateForUnknown to avoid spurious diffs when capacity is unknown at plan time.
// Returns: A configured schema.Int64Attribute using shared storage capacity descriptions.
// Side effects: none
func ResourceStorageCapacityInt64() schema.Int64Attribute {
	return schema.Int64Attribute{
		Description:         AttrStorageCapacityDesc,
		MarkdownDescription: AttrStorageCapacityMD,
		Optional:            true,
		Computed:            true,
		PlanModifiers: []planmodifier.Int64{
			int64planmodifier.UseStateForUnknown(),
		},
	}
}

// ResourceStorageCapacityInt64Required returns persistent volume size in GB as a required int64 (OpenAPI pvcSize).
func ResourceStorageCapacityInt64Required() schema.Int64Attribute {
	return schema.Int64Attribute{
		Description:         AttrStorageCapacityDesc,
		MarkdownDescription: AttrStorageCapacityMD,
		Required:            true,
	}
}

// DataSourceStorageCapacityComputed returns volume size in GB as a computed int64 on list data sources.
func DataSourceStorageCapacityComputed() dschema.Int64Attribute {
	return dschema.Int64Attribute{
		Description:         AttrStorageCapacityDesc,
		MarkdownDescription: AttrStorageCapacityMD,
		Computed:            true,
	}
}

// DataSourceZoneIDRequired returns a required zone ID attribute for PaaS data sources.
func DataSourceZoneIDRequired() dschema.Int64Attribute {
	return dschema.Int64Attribute{
		Description:         AttrZoneIDDesc,
		MarkdownDescription: AttrZoneIDMD,
		Required:            true,
	}
}

// DataSourceEngagementNameComputed returns the engagement name from the managed-service list API.
func DataSourceEngagementNameComputed() dschema.StringAttribute {
	return dataSourceOptionalComputedString(AttrEngagementNameDesc, AttrEngagementNameMD)
}

func DataSourceBusinessUnitIDComputed() dschema.Int64Attribute {
	return dschema.Int64Attribute{
		Description:         AttrBusinessUnitIDDesc,
		MarkdownDescription: AttrBusinessUnitIDMD,
		Computed:            true,
	}
}

func DataSourceEnvironmentIDComputed() dschema.Int64Attribute {
	return dschema.Int64Attribute{
		Description:         AttrEnvironmentIDDesc,
		MarkdownDescription: AttrEnvironmentIDMD,
		Computed:            true,
	}
}

// DataSourceManagedServiceScopeAttributes returns engagement, business unit, and environment IDs
// parsed from each list item's API namespace ({engagement_id}-{business_unit_id}-{environment_id}).
func DataSourceManagedServiceScopeAttributes() map[string]dschema.Attribute {
	return map[string]dschema.Attribute{
		"engagement_name":  DataSourceEngagementNameComputed(),
		"business_unit_id": DataSourceBusinessUnitIDComputed(),
		"environment_id":   DataSourceEnvironmentIDComputed(),
	}
}

// MergeDataSourceAttributes copies scope attributes into a nested data source attribute map.
func MergeDataSourceAttributes(attrs map[string]dschema.Attribute) map[string]dschema.Attribute {
	for k, v := range DataSourceManagedServiceScopeAttributes() {
		attrs[k] = v
	}
	return attrs
}

func DataSourceEndpointIDComputed() dschema.Int64Attribute {
	return dschema.Int64Attribute{
		Description:         AttrEndpointIDDesc,
		MarkdownDescription: AttrEndpointIDMD,
		Computed:            true,
	}
}

func DataSourceEndpointIDRequired() dschema.Int64Attribute {
	return dschema.Int64Attribute{
		Description:         AttrEndpointIDDesc,
		MarkdownDescription: AttrEndpointIDMD,
		Required:            true,
	}
}

func DataSourceAuditIDComputed() dschema.StringAttribute {
	return dschema.StringAttribute{
		Description:         AttrAuditIDDesc,
		MarkdownDescription: AttrAuditIDMD,
		Computed:            true,
	}
}

func DataSourceComputedID(description string) dschema.StringAttribute {
	return dschema.StringAttribute{
		Description:         description,
		MarkdownDescription: description,
		Computed:            true,
	}
}

// DataSourceFiltersBlock returns the optional filters nested block for PaaS list data sources.
//
// Purpose: Provide a reusable filter block to narrow list results by scope attributes.
// Description: Defines an optional SingleNestedAttribute with list filters for business_unit, endpoint, and environment.
// Returns: A configured dschema.SingleNestedAttribute using shared filter descriptions and nested filter attributes.
// Side effects: none
func DataSourceFiltersBlock() dschema.SingleNestedAttribute {
	return dschema.SingleNestedAttribute{
		Description:         AttrFiltersDesc,
		MarkdownDescription: AttrFiltersMD,
		Optional:            true,
		Attributes: map[string]dschema.Attribute{
			"endpoint_ids": dschema.ListAttribute{
				Description:         AttrEndpointIDFilterDesc,
				MarkdownDescription: AttrEndpointIDFilterMD,
				Optional:            true,
				ElementType:         types.Int64Type,
			},
			"business_unit_ids": dschema.ListAttribute{
				Description:         "Filter by business unit ID.",
				MarkdownDescription: "Filter by business unit ID.",
				Optional:            true,
				ElementType:         types.Int64Type,
			},
			"environment_ids": dschema.ListAttribute{
				Description:         "Filter by environment ID.",
				MarkdownDescription: "Filter by environment ID. Requires `business_unit_ids` when set.",
				Optional:            true,
				ElementType:         types.Int64Type,
			},
		},
	}
}

func DataSourceBusinessUnitFiltersBlock() dschema.SingleNestedAttribute {
	return dschema.SingleNestedAttribute{
		Description:         AttrFiltersDesc,
		MarkdownDescription: AttrFiltersMD,
		Optional:            true,
		Attributes: map[string]dschema.Attribute{
			"business_unit_ids": dschema.ListAttribute{
				Description:         "Filter by business unit ID.",
				MarkdownDescription: "Filter by business unit ID.",
				Optional:            true,
				ElementType:         types.Int64Type,
			},
			"endpoint_ids": dschema.ListAttribute{
				Description:         AttrEndpointIDFilterDesc,
				MarkdownDescription: AttrEndpointIDFilterMD,
				Optional:            true,
				ElementType:         types.Int64Type,
			},
		},
	}
}

// DataSourceEndpointFiltersBlock returns an optional filters block with endpoint_ids only (PaaS portal endpoint IDs).
func DataSourceEndpointFiltersBlock() dschema.SingleNestedAttribute {
	return dschema.SingleNestedAttribute{
		Description:         "Optional filters for list APIs that accept portal endpoint IDs only.",
		MarkdownDescription: "Optional filters for list APIs that accept portal **endpoint** IDs only (same numeric IDs as `vayucloud_paas_datacenter_per_engagement` nested `id`). When omitted or empty, all endpoints for the engagement are queried.",
		Optional:            true,
		Attributes: map[string]dschema.Attribute{
			"endpoint_ids": dschema.ListAttribute{
				Description:         AttrEndpointIDFilterDesc,
				MarkdownDescription: AttrEndpointIDFilterMD,
				Optional:            true,
				ElementType:         types.Int64Type,
			},
		},
	}
}

// DataSourceAPIStatus returns the API status schema for PaaS data sources.
//
// Purpose: Surface the raw API response status on data source results.
// Description: Marks the attribute as computed with no plan modifiers.
// Returns: A configured dschema.StringAttribute using shared API status descriptions.
// Side effects: none
func DataSourceAPIStatus() dschema.StringAttribute {
	return dschema.StringAttribute{
		Description:         AttrAPIStatusDesc,
		MarkdownDescription: AttrAPIStatusMD,
		Computed:            true,
	}
}
