// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kubernetes_cluster

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

func (r *ResourceKubernetesCluster) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	yesNoValidator := stringvalidator.OneOf("yes", "no")
	backupClusterTypeValidator := stringvalidator.OneOf("fullClusterBackup", "chooseNamespaces")
	dailyBackupTypeValidator := stringvalidator.OneOf("FULL", "INCREMENTAL")
	backupDayValidator := stringvalidator.OneOf(
		"MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY", "SATURDAY", "SUNDAY",
	)
	backupMonthValidator := stringvalidator.OneOf(
		"JANUARY", "FEBRUARY", "MARCH", "APRIL", "MAY", "JUNE",
		"JULY", "AUGUST", "SEPTEMBER", "OCTOBER", "NOVEMBER", "DECEMBER",
	)

	resp.Schema = schema.Schema{
		Description:         "Manages a Vayu Kubernetes Service (VKS) cluster on VayuCloud PaaS. Create is asynchronous; the provider polls audit logs until completion.",
		MarkdownDescription: "Manages a Vayu Kubernetes Service (VKS) application cluster with worker node pools, storage class configurations, optional backup management, observability add-ons, and tags.\n\nProvision and manage worker node pools, PVCs, backup, and managed services using the VKS v2 cluster API. Changing `engagement_id`, `business_unit_id`, `environment_id`, `cluster_name`, or `zone_id` forces replacement.",
		Attributes: map[string]schema.Attribute{
			"id":       common.ResourceComputedID(common.AttrResourceIDDesc("Kubernetes cluster")),
			"audit_id": common.ResourceAuditID(),
			"namespace": schema.StringAttribute{
				Description:         "Tenant namespace assigned to the cluster (`{orgId}-{projectId}-{envId}`).",
				MarkdownDescription: "Tenant namespace assigned to the cluster (`{orgId}-{projectId}-{envId}`).",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"business_unit_id": common.ResourceBusinessUnitID(),
			"environment_id":   common.ResourceEnvironmentID(),
			"cluster_name": schema.StringAttribute{
				Description:         "Unique cluster name within the tenant namespace (DNS label).",
				MarkdownDescription: "Unique cluster name within the tenant namespace (DNS label).",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(63),
					stringvalidator.RegexMatches(dnsLabelRegex, "Must be a lowercase DNS label (max 63 characters)."),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"zone_id": common.ResourceZoneID(),
			"k8s_version": schema.StringAttribute{
				Description:         "Kubernetes version to deploy (for example, `v1.34.2`).",
				MarkdownDescription: "Kubernetes version to deploy (for example, `v1.34.2`).",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(16),
					stringvalidator.RegexMatches(k8sVersionRegex, "Must match pattern vMAJOR.MINOR.PATCH."),
				},
			},
			"image_details": schema.SingleNestedAttribute{
				Description:         "OS image selection for cluster nodes.",
				MarkdownDescription: "OS image selection for cluster nodes.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"os_make": schema.StringAttribute{
						Description: "OS distribution name (for example, Ubuntu).",
						Required:    true,
					},
					"os_version": schema.StringAttribute{
						Description: "OS version string (for example, 24.04 LTS).",
						Required:    true,
					},
				},
			},
			"networking_driver": schema.ListNestedAttribute{
				Description:         "CNI plugin for pod networking. Exactly one entry is required.",
				MarkdownDescription: "CNI plugin for pod networking. Exactly one entry is required.",
				Required:            true,
				Validators: []validator.List{
					listvalidator.SizeBetween(1, 1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "CNI plugin name and version (for example, calico-v3.31.3).",
							Required:    true,
						},
					},
				},
				PlanModifiers: []planmodifier.List{
					listRequiresReplace(),
				},
			},
			"worker_node_configuration": schema.ListNestedAttribute{
				Description:         "Worker node pool definitions. Control plane pools are managed by the platform and must not be included.",
				MarkdownDescription: "Worker node pool definitions. Control plane pools are managed by the platform and must not be included.",
				Required:            true,
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: vmPoolSpecSchemaAttributes(yesNoValidator),
				},
			},
			"pvcs": schema.ListNestedAttribute{
				Description:         "Persistent volume claims to provision alongside the cluster. Set size and optional iops at create; name and status are computed from the platform.",
				MarkdownDescription: "Persistent volume claims to provision alongside the cluster. Configure `size` and optional `iops` at create; `name` and `status` are computed after apply.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description:         "PVC name assigned by the platform after create.",
							MarkdownDescription: "PVC name assigned by the platform after create (for example `pvc-5kiops-v1`).",
							Computed:            true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
						},
						"size": schema.StringAttribute{
							Description: "Volume size in GiB (numeric string).",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.RegexMatches(numericStringRegex, "Must be a numeric string representing GiB."),
							},
						},
						"iops": schema.Int64Attribute{
							Description:         "IOPS tier: `1` or `5` (omit for standard). At most one PVC per tier.",
							MarkdownDescription: "IOPS tier: `1` or `5`. Omit for standard storage. Only one PVC per IOPS value is allowed.",
							Optional:            true,
							Validators: []validator.Int64{
								int64validator.OneOf(1, 5),
							},
						},
						"status": schema.StringAttribute{
							Description:         "PVC binding state from the platform (for example Bound).",
							MarkdownDescription: "PVC binding state from the platform (for example `Bound`).",
							Computed:            true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
						},
					},
				},
			},
			"backup_management": schema.SingleNestedAttribute{
				Description:         "Optional backup configuration for the cluster.",
				MarkdownDescription: "Optional backup configuration for the cluster.",
				Optional:            true,
				Attributes:          backupManagementSchemaAttributes(backupClusterTypeValidator, dailyBackupTypeValidator, backupDayValidator, backupMonthValidator),
			},
			"disable_backup": schema.BoolAttribute{
				Description:         "Mirrors `iksBackupDetails.enabled` on read (`enabled` false → true; `enabled` true → false). Set to true on update to disable backup; set to false with `backup_management` while disabled to re-enable. Not allowed on create.",
				MarkdownDescription: "Refreshed from **`iksBackupDetails.enabled`**: `enabled: true` → `false` (backup on); `enabled: false` → `true` (backup off). Falls back to `backupState` when `enabled` is omitted. Missing `iksBackupDetails` → `true`. On **update**, `true` sends `disableBackup: { retainAfterRetire: true }`; `false` with `backup_management` while backup is off re-enables via `iksBackupDetails`. Not on create; cannot combine disable and backup PATCH in one apply.",
				Optional:            true,
				Computed:            true,
			},
			"tags": common.ResourceEngagementTags(),
			"managed_services": schema.ListNestedAttribute{
				Description:         "Platform-managed add-on services (create) or services to add/update on PATCH.",
				MarkdownDescription: "Platform-managed add-on services. `parameters` is an optional string map whose keys depend on the service (for example `installCRDs` for cert-manager, `SHARENAME` and `NFSIP` for NFS CSI). On update, the list is **append-only**: you may add new catalog entries; existing add-ons cannot be removed and `version` / `parameters` cannot be changed for names already in state.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "Managed service catalog name (for example cert-manager or nfs-csi-v4.12.1).",
							Required:    true,
						},
						"version": schema.StringAttribute{
							Description: "Target service version when required by the catalog entry (for example v1.14.0).",
							Optional:    true,
						},
						"parameters": schema.MapAttribute{
							Description: "Optional service-specific parameters (dynamic keys and string values).",
							Optional:    true,
							ElementType: types.StringType,
						},
						"status": schema.StringAttribute{
							Description: "Managed service runtime state.",
							Computed:    true,
							PlanModifiers: []planmodifier.String{
								stringplanmodifier.UseStateForUnknown(),
							},
						},
					},
				},
			},
			"status": schema.StringAttribute{
				Description: "Cluster lifecycle status.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"message": schema.StringAttribute{
				Description: "Human-readable cluster status detail.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				Description: "Timestamp when the cluster was first provisioned.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				Description: "Timestamp of the last successful update.",
				Computed:    true,
			},
		},
	}
}

func vmPoolSpecSchemaAttributes(yesNoValidator validator.String) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Description: "Unique worker pool name within the cluster.",
			Required:    true,
			Validators: []validator.String{
				stringvalidator.LengthAtMost(63),
				stringvalidator.RegexMatches(dnsLabelRegex, "Must be a lowercase DNS label."),
			},
		},
		"flavor": schema.StringAttribute{
			Description: "Compute flavor for worker nodes.",
			Required:    true,
		},
		"fixed_replica_count": schema.Int64Attribute{
			Description: "Initial number of worker nodes in this pool.",
			Required:    true,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
		"scaled_replica_count": schema.Int64Attribute{
			Description: "Optional autoscaling upper bound. Omit to disable autoscaling.",
			Optional:    true,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
		"additional_disk": schema.SingleNestedAttribute{
			Description: "Optional secondary data disk for nodes in this pool.",
			Optional:    true,
			Attributes: map[string]schema.Attribute{
				"size": schema.Int64Attribute{
					Description: "Disk size in GiB (`0` means no additional disk).",
					Optional:    true,
					Validators: []validator.Int64{
						int64validator.AtLeast(0),
					},
				},
			},
		},
		"labels_n_taints": schema.StringAttribute{
			Description: "Whether node labels and taints are enabled for this pool (`yes` or `no`).",
			Required:    true,
			Validators:  []validator.String{yesNoValidator},
		},
		"taint_effect": schema.StringAttribute{
			Description: "Kubernetes taint effect for worker nodes in this pool. Required when `labels_n_taints` is `yes`; omit when `labels_n_taints` is `no`.",
			Optional:    true,
			Validators: []validator.String{
				stringvalidator.OneOf("NoSchedule", "PreferNoSchedule", "NoExecute"),
			},
		},
	}
}

func backupManagementSchemaAttributes(
	backupClusterTypeValidator validator.String,
	dailyBackupTypeValidator validator.String,
	backupDayValidator validator.String,
	backupMonthValidator validator.String,
) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"backup_type": schema.StringAttribute{
			Description:         "IKS backup mode sent as `backupType` on `iksBackupDetails`.",
			MarkdownDescription: "IKS backup mode sent as `backupType` on `iksBackupDetails`: `fullClusterBackup` (requires `namespaces = [\"ALL\"]`) or `chooseNamespaces` (use `namespaces` or `labels`, not both).",
			Required:            true,
			Validators:          []validator.String{backupClusterTypeValidator},
		},
		"capacity": schema.Int64Attribute{
			Description:         "Allocated backup capacity (TB).",
			MarkdownDescription: "Allocated backup capacity in TB.",
			Required:            true,
			Validators: []validator.Int64{
				int64validator.AtLeast(1),
			},
		},
		"namespaces": schema.ListAttribute{
			Description:         "Namespace names to back up. Required for `fullClusterBackup` (`[\"ALL\"]`). For `chooseNamespaces`, use this or `labels`, not both.",
			MarkdownDescription: "Namespace names to back up. When `backup_type` is `fullClusterBackup`, must be exactly `[\"ALL\"]`. When `backup_type` is `chooseNamespaces`, set this **or** `labels` (mutually exclusive).",
			Optional:            true,
			ElementType:         types.StringType,
			Validators: []validator.List{
				listvalidator.SizeAtLeast(1),
			},
		},
		"labels": schema.StringAttribute{
			Description:         "Label selector for namespaces (`labels` on API): comma-separated `key=value` pairs (for example `env=prod,tier=app`).",
			MarkdownDescription: "For `chooseNamespaces` only: comma-separated `key=value` pairs matching namespace labels (for example `key=value,label1=value1`). Mutually exclusive with `namespaces`.",
			Optional:            true,
		},
		"s3_access_key": schema.StringAttribute{
			Description:         "S3 access key for backup target (`s3AccessKey`). Cannot be changed after initial configuration.",
			MarkdownDescription: "S3 access key for backup target (`s3AccessKey`). **Cannot be changed** after the cluster has been created with this backup target.",
			Required:            true,
			Sensitive:           true,
		},
		"s3_domain_name": schema.StringAttribute{
			Description:         "S3 domain / endpoint for backup target (`s3DomainName`). Cannot be changed after initial configuration.",
			MarkdownDescription: "S3 domain / endpoint for backup target (`s3DomainName`). **Cannot be changed** after the cluster has been created with this backup target.",
			Required:            true,
		},
		"s3_secret_key": schema.StringAttribute{
			Description:         "S3 secret key for backup target (`s3SecretKey`). Cannot be changed after initial configuration.",
			MarkdownDescription: "S3 secret key for backup target (`s3SecretKey`). **Cannot be changed** after the cluster has been created with this backup target.",
			Required:            true,
			Sensitive:           true,
		},
		"bucket_name": schema.StringAttribute{
			Description:         "Destination S3 bucket name (`bucketName`). Cannot be changed after initial configuration.",
			MarkdownDescription: "Destination S3 bucket name (`bucketName`). **Cannot be changed** after the cluster has been created with this backup target.",
			Required:            true,
		},
		"backup_non_namespace": schema.BoolAttribute{
			Description: "When true, sets `backupNonNamespace` to `\"true\"` on the API (include cluster-scoped resources).",
			Optional:    true,
		},
		"daily":   backupDailyScheduleSchema(dailyBackupTypeValidator),
		"weekly":  backupWeeklyScheduleSchema(backupDayValidator),
		"monthly": backupMonthlyScheduleSchema(),
		"yearly":  backupYearlyScheduleSchema(backupMonthValidator),
	}
}

func backupDailyScheduleSchema(dailyBackupTypeValidator validator.String) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required: true,
		Attributes: map[string]schema.Attribute{
			"start_time":       scheduleTimeAttribute(),
			"retention_window": numericStringAttribute(),
			"runs_every":       numericStringAttribute(),
			"backup_type":      schema.StringAttribute{Required: true, Validators: []validator.String{dailyBackupTypeValidator}},
		},
	}
}

func backupWeeklyScheduleSchema(backupDayValidator validator.String) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required: true,
		Attributes: map[string]schema.Attribute{
			"start_time":       scheduleTimeAttribute(),
			"retention_window": numericStringAttribute(),
			"runs_every":       numericStringAttribute(),
			"backup_day":       schema.StringAttribute{Required: true, Validators: []validator.String{backupDayValidator}},
		},
	}
}

func backupMonthlyScheduleSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required: true,
		Attributes: map[string]schema.Attribute{
			"start_time":       scheduleTimeAttribute(),
			"retention_window": numericStringAttribute(),
			"runs_every":       numericStringAttribute(),
			"backup_date":      schema.StringAttribute{Required: true},
		},
	}
}

func backupYearlyScheduleSchema(backupMonthValidator validator.String) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required: true,
		Attributes: map[string]schema.Attribute{
			"start_time":       scheduleTimeAttribute(),
			"retention_window": numericStringAttribute(),
			"backup_date":      schema.StringAttribute{Required: true},
			"backup_month":     schema.StringAttribute{Required: true, Validators: []validator.String{backupMonthValidator}},
		},
	}
}

func scheduleTimeAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required: true,
		Validators: []validator.String{
			stringvalidator.RegexMatches(timeHHMMRegex, "Must be 24-hour HH:MM format."),
		},
	}
}

func numericStringAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Required: true,
		Validators: []validator.String{
			stringvalidator.RegexMatches(numericStringRegex, "Must be a numeric string."),
		},
	}
}

type listRequiresReplaceModifier struct{}

func listRequiresReplace() planmodifier.List { return listRequiresReplaceModifier{} }
func (listRequiresReplaceModifier) Description(_ context.Context) string {
	return "Changes require replacing the resource."
}
func (listRequiresReplaceModifier) MarkdownDescription(_ context.Context) string {
	return "Changes require replacing the resource."
}
func (listRequiresReplaceModifier) PlanModifyList(_ context.Context, req planmodifier.ListRequest, resp *planmodifier.ListResponse) {
	if req.StateValue.IsNull() || req.PlanValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if !req.PlanValue.Equal(req.StateValue) {
		resp.RequiresReplace = true
	}
}
