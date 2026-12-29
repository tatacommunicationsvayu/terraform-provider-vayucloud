// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kubernetes_cluster

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

const (
	nodeTypeMaster = "Master"
)

var (
	dnsLabelRegex      = regexp.MustCompile(`^[a-z0-9][a-z0-9\-]{0,62}$`)
	k8sVersionRegex    = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
	timeHHMMRegex      = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	numericStringRegex = regexp.MustCompile(`^\d+$`)
)

type apiImageDetails struct {
	OSMake    string `json:"osMake"`
	OSVersion string `json:"osVersion"`
}

type apiPatchImageDetails struct {
	OSMake    string `json:"osMake,omitempty"`
	OSVersion string `json:"osVersion"`
}

type apiNetworkingDriver struct {
	Name string `json:"name"`
}

type apiAdditionalDisk struct {
	Size int64 `json:"size,omitempty"`
}

type apiVMPoolSpec struct {
	Name            string             `json:"name"`
	VMFlavor        string             `json:"vmFlavor"`
	ReplicaCount    int64              `json:"replicaCount"`
	MaxReplicaCount *int64             `json:"maxReplicaCount,omitempty"`
	AdditionalDisk  *apiAdditionalDisk `json:"additionalDisk,omitempty"`
	LabelsNTaints   string             `json:"labelsNTaints"`
	TaintEffect     string             `json:"taintEffect,omitempty"`
}

type apiUpdateVMPoolSpec struct {
	Name            string             `json:"name"`
	VMFlavor        string             `json:"vmFlavor"`
	ReplicaCount    int64              `json:"replicaCount,omitempty"`
	MaxReplicaCount *int64             `json:"maxReplicaCount,omitempty"`
	AdditionalDisk  *apiAdditionalDisk `json:"additionalDisk,omitempty"`
	LabelsNTaints   string             `json:"labelsNTaints,omitempty"`
	TaintEffect     string             `json:"taintEffect,omitempty"`
}

type apiPVCSpec struct {
	Name string `json:"name,omitempty"`
	Size string `json:"size"`
	IOPS int64  `json:"iops,omitempty"`
}

type apiBackupScheduleBase struct {
	StartTime       string `json:"startTime"`
	RetentionWindow string `json:"retentionWindow"`
	RunsEvery       string `json:"runsEvery"`
}

type apiDailySchedule struct {
	apiBackupScheduleBase
	BackupType string `json:"backupType"`
}

type apiWeeklySchedule struct {
	apiBackupScheduleBase
	BackupDay string `json:"backupDay"`
}

type apiMonthlySchedule struct {
	apiBackupScheduleBase
	BackupDate string `json:"backupDate"`
}

type apiYearlySchedule struct {
	StartTime       string `json:"startTime"`
	RetentionWindow string `json:"retentionWindow"`
	BackupDate      string `json:"backupDate"`
	BackupMonth     string `json:"backupMonth"`
}

type apiBackupDetails struct {
	BackupType         string             `json:"backupType"`
	BackupState        string             `json:"backupState,omitempty"`
	Enabled            *bool              `json:"enabled,omitempty"`
	ModelType          string             `json:"modelType"`
	Capacity           int64              `json:"capacity"`
	Namespaces         []string           `json:"namespaces,omitempty"`
	Labels             string             `json:"labels,omitempty"`
	S3AccessKey        string             `json:"s3AccessKey"`
	S3DomainName       string             `json:"s3DomainName"`
	S3SecretKey        string             `json:"s3SecretKey"`
	BucketName         string             `json:"bucketName"`
	BackupNonNamespace string             `json:"backupNonNamespace,omitempty"`
	Daily              apiDailySchedule   `json:"daily"`
	Weekly             apiWeeklySchedule  `json:"weekly"`
	Monthly            apiMonthlySchedule `json:"monthly"`
	Yearly             apiYearlySchedule  `json:"yearly"`
}

type apiManagedServiceSpec struct {
	Name       string            `json:"name"`
	Version    string            `json:"version,omitempty"`
	Parameters map[string]string `json:"parameters,omitempty"`
}

type apiCreateClusterRequest struct {
	ClusterName      string                  `json:"clusterName"`
	ZoneID           int64                   `json:"zoneId"`
	EnvID            int64                   `json:"envId"`
	K8sVersion       string                  `json:"k8sVersion"`
	ImageDetails     apiImageDetails         `json:"imageDetails"`
	NetworkingDriver []apiNetworkingDriver   `json:"networkingDriver"`
	VMSpecificInput  []apiVMPoolSpec         `json:"vmSpecificInput"`
	PVCs             []apiPVCSpec            `json:"pvcs,omitempty"`
	IKSBackupDetails *apiBackupDetails       `json:"iksBackupDetails,omitempty"`
	ManagedServices  []apiManagedServiceSpec `json:"managedServices,omitempty"`
	Tags             *[]common.ApiClusterTag `json:"tags,omitempty"`
}

type apiDisableBackup struct {
	RetainAfterRetire bool `json:"retainAfterRetire"`
}

type apiUpdateClusterRequest struct {
	// Backup fields are applied first by the platform; omit both in one request.
	IKSBackupDetails *apiBackupDetails       `json:"iksBackupDetails,omitempty"`
	DisableBackup    *apiDisableBackup       `json:"disableBackup,omitempty"`
	K8sVersion       string                  `json:"k8sVersion,omitempty"`
	ImageDetails     *apiPatchImageDetails   `json:"imageDetails,omitempty"`
	VMSpecificInput  []apiUpdateVMPoolSpec   `json:"vmSpecificInput,omitempty"`
	PVCs             []apiPVCSpec            `json:"pvcs,omitempty"`
	ManagedServices  []apiManagedServiceSpec `json:"managedServices,omitempty"`
	Tags             *[]common.ApiClusterTag `json:"tags,omitempty"`
}

type apiVMPoolDetail struct {
	Name            string             `json:"name"`
	NodeType        string             `json:"nodeType"`
	VMFlavor        string             `json:"vmFlavor"`
	ReplicaCount    int64              `json:"replicaCount"`
	MaxReplicaCount *int64             `json:"maxReplicaCount,omitempty"`
	LabelsNTaints   string             `json:"labelsNTaints,omitempty"`
	TaintEffect     string             `json:"taintEffect,omitempty"`
	AdditionalDisk  *apiAdditionalDisk `json:"additionalDisk,omitempty"`
	Status          string             `json:"status,omitempty"`
	ReadyNodes      int64              `json:"readyNodes,omitempty"`
}

type apiPVCDetail struct {
	Name   string `json:"name,omitempty"`
	Size   string `json:"size"`
	IOPS   int64  `json:"iops,omitempty"`
	Status string `json:"status,omitempty"`
}

type apiManagedServiceDetail struct {
	Name       string            `json:"name"`
	Version    string            `json:"version,omitempty"`
	Parameters map[string]string `json:"parameters,omitempty"`
	Status     string            `json:"status,omitempty"`
}

type apiClusterDetailResponse struct {
	ClusterName      string                    `json:"clusterName"`
	Namespace        string                    `json:"namespace"`
	ZoneID           int64                     `json:"zoneId"`
	BusinessUnit     string                    `json:"businessUnit"`
	EnvID            int64                     `json:"envId"`
	EnvLabel         string                    `json:"envLabel,omitempty"`
	K8sVersion       string                    `json:"k8sVersion"`
	ImageDetails     apiImageDetails           `json:"imageDetails"`
	NetworkingDriver []apiNetworkingDriver     `json:"networkingDriver"`
	Status           string                    `json:"status"`
	Message          string                    `json:"message,omitempty"`
	VMSpecificInput  []apiVMPoolDetail         `json:"vmSpecificInput"`
	PVCs             []apiPVCDetail            `json:"pvcs,omitempty"`
	ManagedServices  []apiManagedServiceDetail `json:"managedServices,omitempty"`
	IKSBackupDetails *apiBackupDetails         `json:"iksBackupDetails,omitempty"`
	Tags             []common.ApiClusterTag    `json:"tags,omitempty"`
	AuditID          string                    `json:"auditId,omitempty"`
	CreatedAt        string                    `json:"createdAt,omitempty"`
	UpdatedAt        string                    `json:"updatedAt,omitempty"`
}

type apiClusterProvisioningResponse struct {
	ClusterName string `json:"clusterName"`
	Namespace   string `json:"namespace"`
	Status      string `json:"status"`
	Message     string `json:"message,omitempty"`
	AuditID     string `json:"auditId,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

type vksErrorDetail struct {
	Field string `json:"field"`
	Issue string `json:"issue"`
}

type vksErrorResponse struct {
	Code    string           `json:"code"`
	Message string           `json:"message"`
	Details []vksErrorDetail `json:"details"`
}

type vksHTTPResult struct {
	StatusCode int
	Body       []byte
	AuditID    string
}

type vksHTTPError struct {
	StatusCode int
	Body       []byte
	AuditID    string
}

func (e *vksHTTPError) Error() string {
	var errResp vksErrorResponse
	if json.Unmarshal(e.Body, &errResp) == nil && errResp.Message != "" {
		msg := fmt.Sprintf("VKS API error (HTTP %d): %s - %s", e.StatusCode, errResp.Code, errResp.Message)
		for _, d := range errResp.Details {
			if d.Field != "" || d.Issue != "" {
				msg += fmt.Sprintf("; %s: %s", d.Field, d.Issue)
			}
		}
		return msg
	}
	return fmt.Sprintf("VKS API error (HTTP %d): %s", e.StatusCode, string(e.Body))
}

type ResourceKubernetesClusterImageDetailsModel struct {
	OSMake    types.String `tfsdk:"os_make"`
	OSVersion types.String `tfsdk:"os_version"`
}

type ResourceKubernetesClusterNetworkingDriverModel struct {
	Name types.String `tfsdk:"name"`
}

type ResourceKubernetesClusterAdditionalDiskModel struct {
	Size types.Int64 `tfsdk:"size"`
}

type ResourceKubernetesClusterVMPoolSpecModel struct {
	Name               types.String                                  `tfsdk:"name"`
	Flavor             types.String                                  `tfsdk:"flavor"`
	FixedReplicaCount  types.Int64                                   `tfsdk:"fixed_replica_count"`
	ScaledReplicaCount types.Int64                                   `tfsdk:"scaled_replica_count"`
	AdditionalDisk     *ResourceKubernetesClusterAdditionalDiskModel `tfsdk:"additional_disk"`
	LabelsNTaints      types.String                                  `tfsdk:"labels_n_taints"`
	TaintEffect        types.String                                  `tfsdk:"taint_effect"`
}

type ResourceKubernetesClusterPVCModel struct {
	Name   types.String `tfsdk:"name"`
	Size   types.String `tfsdk:"size"`
	IOPS   types.Int64  `tfsdk:"iops"`
	Status types.String `tfsdk:"status"`
}

type ResourceKubernetesClusterDailyScheduleModel struct {
	StartTime       types.String `tfsdk:"start_time"`
	RetentionWindow types.String `tfsdk:"retention_window"`
	RunsEvery       types.String `tfsdk:"runs_every"`
	BackupType      types.String `tfsdk:"backup_type"`
}

type ResourceKubernetesClusterWeeklyScheduleModel struct {
	StartTime       types.String `tfsdk:"start_time"`
	RetentionWindow types.String `tfsdk:"retention_window"`
	RunsEvery       types.String `tfsdk:"runs_every"`
	BackupDay       types.String `tfsdk:"backup_day"`
}

type ResourceKubernetesClusterMonthlyScheduleModel struct {
	StartTime       types.String `tfsdk:"start_time"`
	RetentionWindow types.String `tfsdk:"retention_window"`
	RunsEvery       types.String `tfsdk:"runs_every"`
	BackupDate      types.String `tfsdk:"backup_date"`
}

type ResourceKubernetesClusterYearlyScheduleModel struct {
	StartTime       types.String `tfsdk:"start_time"`
	RetentionWindow types.String `tfsdk:"retention_window"`
	BackupDate      types.String `tfsdk:"backup_date"`
	BackupMonth     types.String `tfsdk:"backup_month"`
}

type ResourceKubernetesClusterBackupManagementModel struct {
	BackupType         types.String                                   `tfsdk:"backup_type"`
	Capacity           types.Int64                                    `tfsdk:"capacity"`
	Namespaces         types.List                                     `tfsdk:"namespaces"`
	Labels             types.String                                   `tfsdk:"labels"`
	S3AccessKey        types.String                                   `tfsdk:"s3_access_key"`
	S3DomainName       types.String                                   `tfsdk:"s3_domain_name"`
	S3SecretKey        types.String                                   `tfsdk:"s3_secret_key"`
	BucketName         types.String                                   `tfsdk:"bucket_name"`
	BackupNonNamespace types.Bool                                     `tfsdk:"backup_non_namespace"`
	Daily              *ResourceKubernetesClusterDailyScheduleModel   `tfsdk:"daily"`
	Weekly             *ResourceKubernetesClusterWeeklyScheduleModel  `tfsdk:"weekly"`
	Monthly            *ResourceKubernetesClusterMonthlyScheduleModel `tfsdk:"monthly"`
	Yearly             *ResourceKubernetesClusterYearlyScheduleModel  `tfsdk:"yearly"`
}

type ResourceKubernetesClusterManagedServiceModel struct {
	Name       types.String `tfsdk:"name"`
	Version    types.String `tfsdk:"version"`
	Parameters types.Map    `tfsdk:"parameters"`
	Status     types.String `tfsdk:"status"`
}

type ResourceKubernetesClusterModel struct {
	ID                      types.String                                     `tfsdk:"id"`
	Namespace               types.String                                     `tfsdk:"namespace"`
	AuditID                 types.String                                     `tfsdk:"audit_id"`
	BusinessUnitID          types.Int64                                      `tfsdk:"business_unit_id"`
	EnvironmentID           types.Int64                                      `tfsdk:"environment_id"`
	ClusterName             types.String                                     `tfsdk:"cluster_name"`
	ZoneID                  types.Int64                                      `tfsdk:"zone_id"`
	K8sVersion              types.String                                     `tfsdk:"k8s_version"`
	ImageDetails            *ResourceKubernetesClusterImageDetailsModel      `tfsdk:"image_details"`
	NetworkingDriver        []ResourceKubernetesClusterNetworkingDriverModel `tfsdk:"networking_driver"`
	WorkerNodeConfiguration []ResourceKubernetesClusterVMPoolSpecModel       `tfsdk:"worker_node_configuration"`
	PVCs                    []ResourceKubernetesClusterPVCModel              `tfsdk:"pvcs"`
	BackupManagement        types.Object                                     `tfsdk:"backup_management"`
	DisableBackup           types.Bool                                       `tfsdk:"disable_backup"`
	ManagedServices         []ResourceKubernetesClusterManagedServiceModel   `tfsdk:"managed_services"`
	Tags                    []common.TagModel                                `tfsdk:"tags"`
	Status                  types.String                                     `tfsdk:"status"`
	Message                 types.String                                     `tfsdk:"message"`
	CreatedAt               types.String                                     `tfsdk:"created_at"`
	UpdatedAt               types.String                                     `tfsdk:"updated_at"`
}
