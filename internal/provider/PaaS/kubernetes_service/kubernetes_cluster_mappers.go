// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kubernetes_cluster

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

func (b *apiBackupDetails) UnmarshalJSON(data []byte) error {
	var probe struct {
		S3       json.RawMessage `json:"s3"`
		Schedule json.RawMessage `json:"schedule"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return err
	}
	if len(probe.S3) > 0 && string(probe.S3) != "null" {
		return b.unmarshalNestedGET(data)
	}
	type flat apiBackupDetails
	return json.Unmarshal(data, (*flat)(b))
}

func (b *apiBackupDetails) unmarshalNestedGET(data []byte) error {
	var nested struct {
		BackupType  string `json:"backupType"`
		BackupState string `json:"backupState"`
		Enabled     *bool  `json:"enabled"`
		S3          struct {
			BucketName         string          `json:"bucketName"`
			BackupNonNamespace string          `json:"backupNonNamespace"`
			S3SecretKey        string          `json:"s3SecretKey"`
			S3AccessKey        string          `json:"s3AccessKey"`
			S3DomainName       string          `json:"s3DomainName"`
			ModelType          string          `json:"modelType"`
			Capacity           json.RawMessage `json:"capacity"`
			Namespaces         json.RawMessage `json:"namespaces"`
			Labels             string          `json:"labels"`
		} `json:"s3"`
		Schedule struct {
			Daily   apiDailySchedule   `json:"daily"`
			Weekly  apiWeeklySchedule  `json:"weekly"`
			Monthly apiMonthlySchedule `json:"monthly"`
			Yearly  apiYearlySchedule  `json:"yearly"`
		} `json:"schedule"`
	}
	if err := json.Unmarshal(data, &nested); err != nil {
		return fmt.Errorf("parse nested iksBackupDetails: %w", err)
	}

	capacity, err := parseBackupCapacityJSON(nested.S3.Capacity)
	if err != nil {
		return err
	}
	namespaces, err := parseBackupNamespacesJSON(nested.S3.Namespaces)
	if err != nil {
		return err
	}

	b.BackupType = nested.BackupType
	b.BackupState = nested.BackupState
	b.Enabled = nested.Enabled
	b.ModelType = nested.S3.ModelType
	b.Capacity = capacity
	b.Namespaces = namespaces
	b.Labels = nested.S3.Labels
	b.S3AccessKey = nested.S3.S3AccessKey
	b.S3DomainName = nested.S3.S3DomainName
	b.S3SecretKey = nested.S3.S3SecretKey
	b.BucketName = nested.S3.BucketName
	b.BackupNonNamespace = nested.S3.BackupNonNamespace
	b.Daily = nested.Schedule.Daily
	b.Weekly = nested.Schedule.Weekly
	b.Monthly = nested.Schedule.Monthly
	b.Yearly = nested.Schedule.Yearly
	return nil
}

func parseBackupCapacityJSON(raw json.RawMessage) (int64, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}
	var asInt int64
	if err := json.Unmarshal(raw, &asInt); err == nil {
		return asInt, nil
	}
	var asString string
	if err := json.Unmarshal(raw, &asString); err != nil {
		return 0, fmt.Errorf("capacity: %w", err)
	}
	asString = strings.TrimSpace(asString)
	if asString == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(asString, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("capacity %q: %w", asString, err)
	}
	return n, nil
}

func parseBackupNamespacesJSON(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var asList []string
	if err := json.Unmarshal(raw, &asList); err == nil {
		return normalizeBackupNamespaces(asList), nil
	}
	var asString string
	if err := json.Unmarshal(raw, &asString); err != nil {
		return nil, fmt.Errorf("namespaces: %w", err)
	}
	asString = strings.TrimSpace(asString)
	if asString == "" {
		return nil, nil
	}
	return normalizeBackupNamespaces([]string{asString}), nil
}

// normalizeBackupNamespaces splits comma-separated namespace entries returned by the platform
// (for example ["default,kube-system,kube-public"]) into separate names.
func normalizeBackupNamespaces(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, ns := range in {
		ns = strings.TrimSpace(ns)
		if ns == "" {
			continue
		}
		if !strings.Contains(ns, ",") {
			out = append(out, ns)
			continue
		}
		for _, part := range strings.Split(ns, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func workerNodeConfigurationValidateDiagnostics(pools []ResourceKubernetesClusterVMPoolSpecModel) diag.Diagnostics {
	var diags diag.Diagnostics
	for i, pool := range pools {
		if err := validateVMPoolTaintEffectRequired(pool); err != nil {
			diags.AddAttributeError(
				path.Root("worker_node_configuration").AtListIndex(i).AtName("taint_effect"),
				"Missing taint_effect",
				err.Error(),
			)
		}
	}
	return diags
}

func pvcTierLabel(tier int64) string {
	return strconv.FormatInt(tier, 10)
}

func pvcValidateDiagnostics(pvcs []ResourceKubernetesClusterPVCModel) diag.Diagnostics {
	var diags diag.Diagnostics
	seen := map[int64]int{}
	for i, pvc := range pvcs {
		tier := pvcIopsValue(pvc.IOPS)
		if tier != 0 && tier != 1 && tier != 5 {
			diags.AddAttributeError(
				path.Root("pvcs").AtListIndex(i).AtName("iops"),
				"Unsupported iops",
				fmt.Sprintf("iops must be 1 or 5 (omit for standard); got %d", tier),
			)
			continue
		}
		if prev, ok := seen[tier]; ok {
			diags.AddAttributeError(
				path.Root("pvcs").AtListIndex(i).AtName("iops"),
				"Duplicate iops tier",
				fmt.Sprintf("iops %s already used by pvcs[%d]; only one PVC per IOPS value is allowed", pvcTierLabel(tier), prev),
			)
			continue
		}
		seen[tier] = i
	}
	return diags
}

func validatePVCs(pvcs []ResourceKubernetesClusterPVCModel) error {
	if diags := pvcValidateDiagnostics(pvcs); diags.HasError() {
		err := diags.Errors()[0]
		if err.Detail() != "" {
			return fmt.Errorf("%s", err.Detail())
		}
		return fmt.Errorf("%s", err.Summary())
	}
	return nil
}

// ValidateConfig enforces worker pool rules at terraform validate time.
func (r *ResourceKubernetesCluster) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data ResourceKubernetesClusterModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(workerNodeConfigurationValidateDiagnostics(data.WorkerNodeConfiguration)...)
	resp.Diagnostics.Append(pvcValidateDiagnostics(data.PVCs)...)
}

func validateVMPoolTaintEffectRequired(pool ResourceKubernetesClusterVMPoolSpecModel) error {
	if pool.LabelsNTaints.ValueString() != "yes" {
		return nil
	}
	if pool.TaintEffect.IsNull() || pool.TaintEffect.IsUnknown() || strings.TrimSpace(pool.TaintEffect.ValueString()) == "" {
		name := strings.TrimSpace(pool.Name.ValueString())
		if name == "" {
			name = "(unnamed pool)"
		}
		return fmt.Errorf("worker pool %q: taint_effect is required when labels_n_taints is \"yes\"", name)
	}
	return nil
}

func validateWorkerNodeConfiguration(pools []ResourceKubernetesClusterVMPoolSpecModel) error {
	for _, pool := range pools {
		if err := validateVMPoolTaintEffectRequired(pool); err != nil {
			return err
		}
	}
	return nil
}

func buildCreateClusterRequest(ctx context.Context, c *client.Client, engagementID int64, data *ResourceKubernetesClusterModel) (*apiCreateClusterRequest, error) {
	if data.ImageDetails == nil {
		return nil, fmt.Errorf("image_details is required")
	}
	if len(data.NetworkingDriver) != 1 {
		return nil, fmt.Errorf("networking_driver must contain exactly one entry")
	}
	if len(data.WorkerNodeConfiguration) == 0 {
		return nil, fmt.Errorf("worker_node_configuration must contain at least one worker pool")
	}
	if err := validateWorkerNodeConfiguration(data.WorkerNodeConfiguration); err != nil {
		return nil, err
	}

	pools, err := vmPoolSpecsFromState(data.WorkerNodeConfiguration)
	if err != nil {
		return nil, err
	}

	req := &apiCreateClusterRequest{
		ClusterName: data.ClusterName.ValueString(),
		ZoneID:      data.ZoneID.ValueInt64(),
		EnvID:       data.EnvironmentID.ValueInt64(),
		K8sVersion:  data.K8sVersion.ValueString(),
		ImageDetails: apiImageDetails{
			OSMake:    data.ImageDetails.OSMake.ValueString(),
			OSVersion: data.ImageDetails.OSVersion.ValueString(),
		},
		NetworkingDriver: []apiNetworkingDriver{{Name: data.NetworkingDriver[0].Name.ValueString()}},
		VMSpecificInput:  pools,
	}

	if len(data.PVCs) > 0 {
		if err := validatePVCs(data.PVCs); err != nil {
			return nil, err
		}
		req.PVCs = pvcSpecsFromState(data.PVCs, false)
	}
	if !data.BackupManagement.IsNull() && !data.BackupManagement.IsUnknown() {
		backup, err := backupDetailsFromStateObject(ctx, data.BackupManagement)
		if err != nil {
			return nil, err
		}
		req.IKSBackupDetails = backup
	}
	if len(data.ManagedServices) > 0 {
		req.ManagedServices = managedServiceSpecsFromState(data.ManagedServices)
	}
	if len(data.Tags) > 0 {
		tags, err := common.PrepareTagsForAPI(ctx, c, engagementID, data.Tags)
		if err != nil {
			return nil, err
		}
		req.Tags = &tags
	}
	if err := validateDisableBackupOnCreate(data.DisableBackup); err != nil {
		return nil, err
	}
	return req, nil
}

func validateDisableBackupOnCreate(disableBackup types.Bool) error {
	if disableBackup.IsNull() || disableBackup.IsUnknown() {
		return nil
	}
	return fmt.Errorf("disable_backup cannot be set when creating a cluster; use it on update only")
}

// disableBackupStringFromAPI maps GET iksBackupDetails to disable_backup.
// enabled true → disable_backup false; enabled false → disable_backup true.
// Falls back to backupState (Enabled/Disabled) when enabled is omitted.
// Absent iksBackupDetails → disable_backup true.
func disableBackupStringFromAPI(b *apiBackupDetails) types.Bool {
	if b == nil {
		return types.BoolValue(true)
	}
	if b.Enabled != nil {
		return types.BoolValue(!*b.Enabled)
	}
	switch strings.TrimSpace(strings.ToLower(b.BackupState)) {
	case "disabled":
		return types.BoolValue(true)
	case "enabled":
		return types.BoolValue(false)
	default:
		return types.BoolValue(false)
	}
}

func planWantsBackupEnabled(disableBackup types.Bool) bool {
	if disableBackup.IsNull() || disableBackup.IsUnknown() {
		return false
	}
	return !disableBackup.ValueBool()
}

func backupManagementPresent(obj types.Object) bool {
	return !obj.IsNull() && !obj.IsUnknown()
}

// reEnableBackupIntent is true when configuration asks for an enabled backup while state reflects API Disabled.
func reEnableBackupIntent(plan, state *ResourceKubernetesClusterModel) bool {
	if !backupManagementPresent(plan.BackupManagement) || !planWantsBackupEnabled(plan.DisableBackup) {
		return false
	}
	if state.DisableBackup.IsNull() || state.DisableBackup.IsUnknown() {
		return false
	}
	return state.DisableBackup.ValueBool()
}

// backupPayloadOnUpdate decides whether iksBackupDetails and/or disableBackup are sent on PATCH.
func backupPayloadOnUpdate(plan, state *ResourceKubernetesClusterModel) (sendingBackup, sendingDisable bool, err error) {
	disableChanged := !plan.DisableBackup.Equal(state.DisableBackup)
	sendingDisable = disableChanged &&
		!plan.DisableBackup.IsNull() && !plan.DisableBackup.IsUnknown() &&
		plan.DisableBackup.ValueBool()
	sendingBackup = backupManagementPresent(plan.BackupManagement) &&
		(backupManagementChanged(plan.BackupManagement, state.BackupManagement) || reEnableBackupIntent(plan, state))
	if sendingDisable && sendingBackup {
		return false, false, fmt.Errorf("iksBackupDetails and disableBackup cannot be sent in the same update request")
	}
	return sendingBackup, sendingDisable, nil
}

func validateBackupReEnablePlan(plan, state *ResourceKubernetesClusterModel) error {
	if !planWantsBackupEnabled(plan.DisableBackup) {
		return nil
	}
	if state.DisableBackup.IsNull() || state.DisableBackup.IsUnknown() || !state.DisableBackup.ValueBool() {
		return nil
	}
	if backupManagementPresent(plan.BackupManagement) {
		return nil
	}
	return fmt.Errorf(`disable_backup is "false" but backup is Disabled on the platform; set a backup_management block to re-enable backup via iksBackupDetails`)
}

func backupManagementModelFromObject(ctx context.Context, obj types.Object) (ResourceKubernetesClusterBackupManagementModel, error) {
	var model ResourceKubernetesClusterBackupManagementModel
	if obj.IsNull() || obj.IsUnknown() {
		return model, nil
	}
	diags := obj.As(ctx, &model, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return model, fmt.Errorf("%s", diags.Errors()[0].Summary())
	}
	return model, nil
}

func backupS3TargetConfigured(m ResourceKubernetesClusterBackupManagementModel) bool {
	if !m.S3AccessKey.IsNull() && !m.S3AccessKey.IsUnknown() && strings.TrimSpace(m.S3AccessKey.ValueString()) != "" {
		return true
	}
	if !m.BucketName.IsNull() && !m.BucketName.IsUnknown() && strings.TrimSpace(m.BucketName.ValueString()) != "" {
		return true
	}
	return false
}

// validateBackupS3TargetImmutable rejects changes to the S3 backup target after it was set in state.
func validateBackupS3TargetImmutable(ctx context.Context, plan, state types.Object) error {
	if state.IsNull() || state.IsUnknown() || plan.IsNull() || plan.IsUnknown() {
		return nil
	}
	stateM, err := backupManagementModelFromObject(ctx, state)
	if err != nil {
		return err
	}
	if !backupS3TargetConfigured(stateM) {
		return nil
	}
	planM, err := backupManagementModelFromObject(ctx, plan)
	if err != nil {
		return err
	}
	if !planM.S3AccessKey.Equal(stateM.S3AccessKey) {
		return fmt.Errorf("backup_management.s3_access_key cannot be changed after initial configuration")
	}
	if !planM.S3SecretKey.Equal(stateM.S3SecretKey) {
		return fmt.Errorf("backup_management.s3_secret_key cannot be changed after initial configuration")
	}
	if !planM.S3DomainName.Equal(stateM.S3DomainName) {
		return fmt.Errorf("backup_management.s3_domain_name cannot be changed after initial configuration")
	}
	if !planM.BucketName.Equal(stateM.BucketName) {
		return fmt.Errorf("backup_management.bucket_name cannot be changed after initial configuration")
	}
	return nil
}

func buildUpdateClusterRequest(ctx context.Context, c *client.Client, engagementID int64, plan, state *ResourceKubernetesClusterModel) (*apiUpdateClusterRequest, error) {
	if plan == nil || state == nil {
		return nil, fmt.Errorf("plan and state are required")
	}

	var req apiUpdateClusterRequest
	changed := false

	if err := validateWorkerNodeConfiguration(plan.WorkerNodeConfiguration); err != nil {
		return nil, err
	}

	if err := validateBackupS3TargetImmutable(ctx, plan.BackupManagement, state.BackupManagement); err != nil {
		return nil, err
	}

	sendingBackup, sendingDisable, err := backupPayloadOnUpdate(plan, state)
	if err != nil {
		return nil, err
	}
	if sendingBackup {
		backup, err := backupDetailsFromStateObject(ctx, plan.BackupManagement)
		if err != nil {
			return nil, err
		}
		req.IKSBackupDetails = backup
		changed = true
	}
	if sendingDisable {
		req.DisableBackup = &apiDisableBackup{RetainAfterRetire: true}
		changed = true
	}

	if !plan.K8sVersion.Equal(state.K8sVersion) {
		req.K8sVersion = plan.K8sVersion.ValueString()
		changed = true
	}

	if imageDetailsChanged(plan.ImageDetails, state.ImageDetails) {
		if plan.ImageDetails == nil {
			return nil, fmt.Errorf("image_details is required")
		}
		req.ImageDetails = &apiPatchImageDetails{
			OSVersion: plan.ImageDetails.OSVersion.ValueString(),
		}
		if state.ImageDetails == nil || plan.ImageDetails.OSMake.ValueString() != state.ImageDetails.OSMake.ValueString() {
			req.ImageDetails.OSMake = plan.ImageDetails.OSMake.ValueString()
		}
		changed = true
	}

	if !vmPoolsEqual(plan.WorkerNodeConfiguration, state.WorkerNodeConfiguration) {
		specs := updateVMPoolSpecsFromState(plan.WorkerNodeConfiguration)
		if len(specs) > 0 {
			req.VMSpecificInput = specs
			changed = true
		}
	}

	if pvcsConfigChanged(plan.PVCs, state.PVCs) {
		if err := validatePVCs(plan.PVCs); err != nil {
			return nil, err
		}
		req.PVCs = pvcSpecsForUpdate(plan.PVCs, state.PVCs)
		changed = true
	}

	if specs := managedServicesForUpdate(plan.ManagedServices, state.ManagedServices); len(specs) > 0 {
		req.ManagedServices = specs
		changed = true
	}

	if !common.TagsEqual(plan.Tags, state.Tags) {
		tags, err := common.TagsPayload(ctx, c, engagementID, plan.Tags)
		if err != nil {
			return nil, err
		}
		req.Tags = &tags
		changed = true
	}

	if !changed {
		return nil, nil
	}
	return &req, nil
}

func backupManagementChanged(plan, state types.Object) bool {
	if plan.IsNull() && state.IsNull() {
		return false
	}
	return !plan.Equal(state)
}

func vmPoolSpecsFromState(pools []ResourceKubernetesClusterVMPoolSpecModel) ([]apiVMPoolSpec, error) {
	out := make([]apiVMPoolSpec, 0, len(pools))
	for _, pool := range pools {
		spec, err := vmPoolSpecFromState(pool)
		if err != nil {
			return nil, err
		}
		out = append(out, spec)
	}
	return out, nil
}

func vmPoolSpecFromState(pool ResourceKubernetesClusterVMPoolSpecModel) (apiVMPoolSpec, error) {
	if err := validateVMPoolTaintEffectRequired(pool); err != nil {
		return apiVMPoolSpec{}, err
	}
	labelsNTaints := pool.LabelsNTaints.ValueString()
	spec := apiVMPoolSpec{
		Name:          pool.Name.ValueString(),
		VMFlavor:      pool.Flavor.ValueString(),
		ReplicaCount:  pool.FixedReplicaCount.ValueInt64(),
		LabelsNTaints: labelsNTaints,
	}
	if !pool.ScaledReplicaCount.IsNull() && !pool.ScaledReplicaCount.IsUnknown() {
		v := pool.ScaledReplicaCount.ValueInt64()
		spec.MaxReplicaCount = &v
	}
	if pool.AdditionalDisk != nil && !pool.AdditionalDisk.Size.IsNull() {
		spec.AdditionalDisk = &apiAdditionalDisk{Size: pool.AdditionalDisk.Size.ValueInt64()}
	}
	if labelsNTaints == "yes" && !pool.TaintEffect.IsNull() && !pool.TaintEffect.IsUnknown() {
		spec.TaintEffect = pool.TaintEffect.ValueString()
	}
	return spec, nil
}

// updateVMPoolSpecsFromState converts every worker pool in the plan to vmSpecificInput (API expects the full list, not a delta).
func updateVMPoolSpecsFromState(pools []ResourceKubernetesClusterVMPoolSpecModel) []apiUpdateVMPoolSpec {
	out := make([]apiUpdateVMPoolSpec, 0, len(pools))
	for _, pool := range pools {
		spec := apiUpdateVMPoolSpec{
			Name:     pool.Name.ValueString(),
			VMFlavor: pool.Flavor.ValueString(),
		}
		if !pool.FixedReplicaCount.IsNull() {
			spec.ReplicaCount = pool.FixedReplicaCount.ValueInt64()
		}
		if !pool.ScaledReplicaCount.IsNull() && !pool.ScaledReplicaCount.IsUnknown() {
			v := pool.ScaledReplicaCount.ValueInt64()
			spec.MaxReplicaCount = &v
		}
		if !pool.LabelsNTaints.IsNull() {
			spec.LabelsNTaints = pool.LabelsNTaints.ValueString()
		}
		if pool.AdditionalDisk != nil && !pool.AdditionalDisk.Size.IsNull() {
			spec.AdditionalDisk = &apiAdditionalDisk{Size: pool.AdditionalDisk.Size.ValueInt64()}
		}
		if pool.LabelsNTaints.ValueString() == "yes" && !pool.TaintEffect.IsNull() && !pool.TaintEffect.IsUnknown() {
			spec.TaintEffect = pool.TaintEffect.ValueString()
		}
		out = append(out, spec)
	}
	return out
}

func pvcSpecsFromState(pvcs []ResourceKubernetesClusterPVCModel, forUpdate bool) []apiPVCSpec {
	out := make([]apiPVCSpec, 0, len(pvcs))
	for _, pvc := range pvcs {
		out = append(out, pvcSpecFromModel(pvc, ResourceKubernetesClusterPVCModel{}, forUpdate))
	}
	return out
}

// pvcSpecsForUpdate sends every PVC in the plan (unchanged and modified), pairing state for platform names.
func pvcSpecsForUpdate(plan, state []ResourceKubernetesClusterPVCModel) []apiPVCSpec {
	out := make([]apiPVCSpec, 0, len(plan))
	for i := range plan {
		st := ResourceKubernetesClusterPVCModel{}
		if i < len(state) {
			st = state[i]
		}
		out = append(out, pvcSpecFromModel(plan[i], st, true))
	}
	return out
}

func pvcSpecFromModel(plan, state ResourceKubernetesClusterPVCModel, forUpdate bool) apiPVCSpec {
	spec := apiPVCSpec{
		Size: plan.Size.ValueString(),
	}
	if v := pvcIopsValue(plan.IOPS); v != 0 {
		spec.IOPS = v
	}
	if forUpdate {
		pvcName := plan.Name.ValueString()
		if pvcName == "" {
			pvcName = state.Name.ValueString()
		}
		if pvcName != "" {
			spec.Name = pvcName
		}
	}
	return spec
}

func pvcIopsValue(v types.Int64) int64 {
	if v.IsNull() || v.IsUnknown() {
		return 0
	}
	return v.ValueInt64()
}

func pvcConfigEqual(a, b ResourceKubernetesClusterPVCModel) bool {
	if !a.Size.Equal(b.Size) {
		return false
	}
	return pvcIopsValue(a.IOPS) == pvcIopsValue(b.IOPS)
}

func pvcsConfigChanged(plan, state []ResourceKubernetesClusterPVCModel) bool {
	if len(plan) != len(state) {
		return true
	}
	for i := range plan {
		if !pvcConfigEqual(plan[i], state[i]) {
			return true
		}
	}
	return false
}

func managedServiceSpecsFromState(services []ResourceKubernetesClusterManagedServiceModel) []apiManagedServiceSpec {
	out := make([]apiManagedServiceSpec, 0, len(services))
	for _, svc := range services {
		out = append(out, managedServiceSpecFromModel(svc))
	}
	return out
}

func managedServiceSpecFromModel(svc ResourceKubernetesClusterManagedServiceModel) apiManagedServiceSpec {
	spec := apiManagedServiceSpec{Name: svc.Name.ValueString()}
	if !svc.Version.IsNull() && !svc.Version.IsUnknown() && svc.Version.ValueString() != "" {
		spec.Version = svc.Version.ValueString()
	}
	if params, err := common.MapStringFromTypesMap(svc.Parameters, false); err == nil && len(params) > 0 {
		spec.Parameters = params
	}
	return spec
}

// managedServicesForUpdate returns PATCH entries for catalog add-ons that are new since the
// last apply. Existing add-ons cannot be updated or removed on the platform.
func managedServicesForUpdate(plan, state []ResourceKubernetesClusterManagedServiceModel) []apiManagedServiceSpec {
	stateByName := managedServicesByName(state)
	out := make([]apiManagedServiceSpec, 0)
	for _, p := range plan {
		name := p.Name.ValueString()
		if _, ok := stateByName[name]; !ok {
			out = append(out, managedServiceSpecFromModel(p))
		}
	}
	return out
}

// validateManagedServicesUpdate enforces append-only managed_services on cluster update.
func validateManagedServicesUpdate(plan, state []ResourceKubernetesClusterManagedServiceModel) error {
	if len(state) == 0 {
		return nil
	}
	planByName := managedServicesByName(plan)
	for name, st := range managedServicesByName(state) {
		p, ok := planByName[name]
		if !ok {
			return fmt.Errorf(`managed_services: cannot remove add-on %q after create; only new catalog entries may be added on update`, name)
		}
		if !managedServiceConfigEqual(p, st) {
			return fmt.Errorf(`managed_services: cannot change version or parameters for existing add-on %q; only new catalog entries may be added on update`, name)
		}
	}
	return nil
}

func managedServicesByName(services []ResourceKubernetesClusterManagedServiceModel) map[string]ResourceKubernetesClusterManagedServiceModel {
	out := make(map[string]ResourceKubernetesClusterManagedServiceModel, len(services))
	for _, svc := range services {
		out[svc.Name.ValueString()] = svc
	}
	return out
}

func managedServiceConfigEqual(plan, state ResourceKubernetesClusterManagedServiceModel) bool {
	return managedServiceVersionEqual(plan.Version, state.Version) && mapsEqual(plan.Parameters, state.Parameters)
}

func managedServiceVersionEqual(a, b types.String) bool {
	if a.IsNull() || a.IsUnknown() {
		return b.IsNull() || b.IsUnknown() || strings.TrimSpace(b.ValueString()) == ""
	}
	if b.IsNull() || b.IsUnknown() {
		return strings.TrimSpace(a.ValueString()) == ""
	}
	return a.Equal(b)
}

func backupDetailsFromStateObject(ctx context.Context, obj types.Object) (*apiBackupDetails, error) {
	if obj.IsNull() || obj.IsUnknown() {
		return nil, nil
	}
	var backup ResourceKubernetesClusterBackupManagementModel
	diags := obj.As(ctx, &backup, basetypes.ObjectAsOptions{})
	if diags.HasError() {
		return nil, fmt.Errorf("%s", diags.Errors()[0].Summary())
	}
	return backupDetailsFromState(&backup)
}

func backupDetailsFromState(backup *ResourceKubernetesClusterBackupManagementModel) (*apiBackupDetails, error) {
	namespaces, err := common.StringSliceFromList(backup.Namespaces)
	if err != nil {
		return nil, err
	}
	labels := ""
	if !backup.Labels.IsNull() && !backup.Labels.IsUnknown() {
		labels = strings.TrimSpace(backup.Labels.ValueString())
	}
	if err := validateBackupTarget(backup.BackupType.ValueString(), namespaces, labels); err != nil {
		return nil, err
	}
	if backup.Daily == nil {
		return nil, fmt.Errorf("backup_management.daily is required when backup_management is set")
	}
	if backup.Weekly == nil {
		return nil, fmt.Errorf("backup_management.weekly is required when backup_management is set")
	}
	if backup.Monthly == nil {
		return nil, fmt.Errorf("backup_management.monthly is required when backup_management is set")
	}
	if backup.Yearly == nil {
		return nil, fmt.Errorf("backup_management.yearly is required when backup_management is set")
	}
	out := &apiBackupDetails{
		BackupType:   backup.BackupType.ValueString(),
		ModelType:    "monthlyReserve",
		Capacity:     backup.Capacity.ValueInt64(),
		S3AccessKey:  backup.S3AccessKey.ValueString(),
		S3DomainName: backup.S3DomainName.ValueString(),
		S3SecretKey:  backup.S3SecretKey.ValueString(),
		BucketName:   backup.BucketName.ValueString(),
		Daily: apiDailySchedule{
			apiBackupScheduleBase: apiBackupScheduleBase{
				StartTime:       backup.Daily.StartTime.ValueString(),
				RetentionWindow: backup.Daily.RetentionWindow.ValueString(),
				RunsEvery:       backup.Daily.RunsEvery.ValueString(),
			},
			BackupType: backup.Daily.BackupType.ValueString(),
		},
		Weekly: apiWeeklySchedule{
			apiBackupScheduleBase: apiBackupScheduleBase{
				StartTime:       backup.Weekly.StartTime.ValueString(),
				RetentionWindow: backup.Weekly.RetentionWindow.ValueString(),
				RunsEvery:       backup.Weekly.RunsEvery.ValueString(),
			},
			BackupDay: backup.Weekly.BackupDay.ValueString(),
		},
		Monthly: apiMonthlySchedule{
			apiBackupScheduleBase: apiBackupScheduleBase{
				StartTime:       backup.Monthly.StartTime.ValueString(),
				RetentionWindow: backup.Monthly.RetentionWindow.ValueString(),
				RunsEvery:       backup.Monthly.RunsEvery.ValueString(),
			},
			BackupDate: backup.Monthly.BackupDate.ValueString(),
		},
		Yearly: apiYearlySchedule{
			StartTime:       backup.Yearly.StartTime.ValueString(),
			RetentionWindow: backup.Yearly.RetentionWindow.ValueString(),
			BackupDate:      backup.Yearly.BackupDate.ValueString(),
			BackupMonth:     backup.Yearly.BackupMonth.ValueString(),
		},
	}
	if len(namespaces) > 0 {
		out.Namespaces = namespaces
	}
	if labels != "" {
		out.Labels = labels
	}
	if !backup.BackupNonNamespace.IsNull() && backup.BackupNonNamespace.ValueBool() {
		out.BackupNonNamespace = "true"
	}
	return out, nil
}

func validateBackupTarget(backupType string, namespaces []string, labels string) error {
	hasNamespaces := len(namespaces) > 0
	hasLabels := labels != ""

	switch backupType {
	case "fullClusterBackup":
		if hasLabels {
			return fmt.Errorf("backup_management.labels cannot be set when backup_type is fullClusterBackup")
		}
		if len(namespaces) != 1 || namespaces[0] != "ALL" {
			return fmt.Errorf("when backup_management.backup_type is fullClusterBackup, namespaces must be exactly [\"ALL\"]")
		}
	case "chooseNamespaces":
		if hasNamespaces && hasLabels {
			return fmt.Errorf("when backup_management.backup_type is chooseNamespaces, set either namespaces or labels, not both")
		}
		if !hasNamespaces && !hasLabels {
			return fmt.Errorf("when backup_management.backup_type is chooseNamespaces, either namespaces or labels is required")
		}
		if hasNamespaces {
			if slices.Contains(namespaces, "") {
				return fmt.Errorf("backup_management.namespaces must not contain empty strings")
			}
		}
		if hasLabels {
			if err := validateBackupLabels(labels); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported backup_management.backup_type %q", backupType)
	}
	return nil
}

func validateBackupLabels(labels string) error {
	for _, part := range strings.Split(labels, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return fmt.Errorf("backup_management.labels must be comma-separated key=value pairs without empty segments")
		}
		key, value, ok := strings.Cut(part, "=")
		if !ok || strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			return fmt.Errorf("backup_management.labels must be comma-separated key=value pairs (for example key=value,label1=value1)")
		}
	}
	return nil
}

func backupManagementObjectFromAPI(ctx context.Context, prior types.Object, b *apiBackupDetails) (types.Object, error) {
	if b == nil {
		if !prior.IsNull() && !prior.IsUnknown() {
			return prior, nil
		}
		return types.ObjectNull(backupManagementObjectAttrTypes()), nil
	}
	var priorModel ResourceKubernetesClusterBackupManagementModel
	if !prior.IsNull() && !prior.IsUnknown() {
		diags := prior.As(ctx, &priorModel, basetypes.ObjectAsOptions{})
		if diags.HasError() {
			return types.Object{}, fmt.Errorf("%s", diags.Errors()[0].Summary())
		}
	}
	model := backupManagementModelFromAPI(b)
	// GET iksBackupDetails often omits or masks S3 credentials; keep plan/state values so
	// post-create apply matches Terraform's planned sensitive attributes.
	if !priorModel.S3SecretKey.IsNull() && priorModel.S3SecretKey.ValueString() != "" {
		model.S3SecretKey = priorModel.S3SecretKey
	}
	if !priorModel.S3AccessKey.IsNull() && priorModel.S3AccessKey.ValueString() != "" {
		model.S3AccessKey = priorModel.S3AccessKey
	}
	if strings.TrimSpace(model.BackupType.ValueString()) == "" && !priorModel.BackupType.IsNull() && priorModel.BackupType.ValueString() != "" {
		model.BackupType = priorModel.BackupType
	}
	if (model.Labels.IsNull() || model.Labels.IsUnknown() || strings.TrimSpace(model.Labels.ValueString()) == "") &&
		!priorModel.Labels.IsNull() && !priorModel.Labels.IsUnknown() && strings.TrimSpace(priorModel.Labels.ValueString()) != "" {
		model.Labels = priorModel.Labels
	}
	obj, diags := types.ObjectValueFrom(ctx, backupManagementObjectAttrTypes(), &model)
	if diags.HasError() {
		return types.Object{}, fmt.Errorf("%s", diags.Errors()[0].Summary())
	}
	return obj, nil
}

func backupManagementModelFromAPI(b *apiBackupDetails) ResourceKubernetesClusterBackupManagementModel {
	namespaces := stringListValue(normalizeBackupNamespaces(b.Namespaces))
	model := ResourceKubernetesClusterBackupManagementModel{
		BackupType:   types.StringValue(backupTypeFromAPI(b)),
		Capacity:     types.Int64Value(b.Capacity),
		Namespaces:   namespaces,
		S3AccessKey:  types.StringValue(b.S3AccessKey),
		S3DomainName: types.StringValue(b.S3DomainName),
		S3SecretKey:  types.StringValue(b.S3SecretKey),
		BucketName:   types.StringValue(b.BucketName),
	}
	if strings.TrimSpace(b.Labels) != "" {
		model.Labels = types.StringValue(b.Labels)
	}
	model.BackupNonNamespace = backupNonNamespaceFromAPI(b.BackupNonNamespace)
	if schedulePresent(b.Daily.apiBackupScheduleBase) || b.Daily.BackupType != "" {
		model.Daily = &ResourceKubernetesClusterDailyScheduleModel{
			StartTime:       types.StringValue(b.Daily.StartTime),
			RetentionWindow: types.StringValue(b.Daily.RetentionWindow),
			RunsEvery:       types.StringValue(b.Daily.RunsEvery),
			BackupType:      types.StringValue(b.Daily.BackupType),
		}
	}
	if schedulePresent(b.Weekly.apiBackupScheduleBase) || b.Weekly.BackupDay != "" {
		model.Weekly = &ResourceKubernetesClusterWeeklyScheduleModel{
			StartTime:       types.StringValue(b.Weekly.StartTime),
			RetentionWindow: types.StringValue(b.Weekly.RetentionWindow),
			RunsEvery:       types.StringValue(b.Weekly.RunsEvery),
			BackupDay:       types.StringValue(b.Weekly.BackupDay),
		}
	}
	if schedulePresent(b.Monthly.apiBackupScheduleBase) || b.Monthly.BackupDate != "" {
		model.Monthly = &ResourceKubernetesClusterMonthlyScheduleModel{
			StartTime:       types.StringValue(b.Monthly.StartTime),
			RetentionWindow: types.StringValue(b.Monthly.RetentionWindow),
			RunsEvery:       types.StringValue(b.Monthly.RunsEvery),
			BackupDate:      types.StringValue(b.Monthly.BackupDate),
		}
	}
	if schedulePresentYearly(b.Yearly) {
		model.Yearly = &ResourceKubernetesClusterYearlyScheduleModel{
			StartTime:       types.StringValue(b.Yearly.StartTime),
			RetentionWindow: types.StringValue(b.Yearly.RetentionWindow),
			BackupDate:      types.StringValue(b.Yearly.BackupDate),
			BackupMonth:     types.StringValue(b.Yearly.BackupMonth),
		}
	}
	return model
}

// backupTypeFromAPI returns backupType from the API, inferring chooseNamespaces when the platform
// omits backupType but returns labels (or non-ALL namespace targets).
func backupTypeFromAPI(b *apiBackupDetails) string {
	if t := strings.TrimSpace(b.BackupType); t != "" {
		return t
	}
	if strings.TrimSpace(b.Labels) != "" {
		return "chooseNamespaces"
	}
	ns := normalizeBackupNamespaces(b.Namespaces)
	if len(ns) == 1 && ns[0] == "ALL" {
		return "fullClusterBackup"
	}
	if len(ns) > 0 {
		return "chooseNamespaces"
	}
	return ""
}

func schedulePresent(base apiBackupScheduleBase) bool {
	return strings.TrimSpace(base.StartTime) != "" ||
		strings.TrimSpace(base.RetentionWindow) != "" ||
		strings.TrimSpace(base.RunsEvery) != ""
}

func schedulePresentYearly(y apiYearlySchedule) bool {
	return strings.TrimSpace(y.StartTime) != "" ||
		strings.TrimSpace(y.RetentionWindow) != "" ||
		strings.TrimSpace(y.BackupDate) != "" ||
		strings.TrimSpace(y.BackupMonth) != ""
}

func backupNonNamespaceFromAPI(raw string) types.Bool {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "true", "1", "yes":
		return types.BoolValue(true)
	case "false", "0", "no":
		return types.BoolValue(false)
	default:
		return types.BoolNull()
	}
}

func stringListValue(items []string) types.List {
	if len(items) == 0 {
		return types.ListNull(types.StringType)
	}
	elems := make([]attr.Value, len(items))
	for i, s := range items {
		elems[i] = types.StringValue(s)
	}
	return types.ListValueMust(types.StringType, elems)
}

func backupManagementObjectAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"backup_type":          types.StringType,
		"capacity":             types.Int64Type,
		"namespaces":           types.ListType{ElemType: types.StringType},
		"labels":               types.StringType,
		"s3_access_key":        types.StringType,
		"s3_domain_name":       types.StringType,
		"s3_secret_key":        types.StringType,
		"bucket_name":          types.StringType,
		"backup_non_namespace": types.BoolType,
		"daily":                types.ObjectType{AttrTypes: backupDailyScheduleAttrTypes()},
		"weekly":               types.ObjectType{AttrTypes: backupWeeklyScheduleAttrTypes()},
		"monthly":              types.ObjectType{AttrTypes: backupMonthlyScheduleAttrTypes()},
		"yearly":               types.ObjectType{AttrTypes: backupYearlyScheduleAttrTypes()},
	}
}

func backupDailyScheduleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_time": types.StringType, "retention_window": types.StringType,
		"runs_every": types.StringType, "backup_type": types.StringType,
	}
}

func backupWeeklyScheduleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_time": types.StringType, "retention_window": types.StringType,
		"runs_every": types.StringType, "backup_day": types.StringType,
	}
}

func backupMonthlyScheduleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_time": types.StringType, "retention_window": types.StringType,
		"runs_every": types.StringType, "backup_date": types.StringType,
	}
}

func backupYearlyScheduleAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_time": types.StringType, "retention_window": types.StringType,
		"backup_date": types.StringType, "backup_month": types.StringType,
	}
}

// --- State mapping from API ---

func (r *ResourceKubernetesCluster) applyClusterDetailToState(ctx context.Context, data *ResourceKubernetesClusterModel, detail *apiClusterDetailResponse, keepConfigBackupManagement bool) error {
	data.Namespace = types.StringValue(detail.Namespace)
	data.EnvironmentID = types.Int64Value(detail.EnvID)
	data.ClusterName = types.StringValue(detail.ClusterName)
	data.K8sVersion = types.StringValue(detail.K8sVersion)
	priorOSVersion := types.StringNull()
	if data.ImageDetails != nil && !data.ImageDetails.OSVersion.IsNull() && !data.ImageDetails.OSVersion.IsUnknown() {
		priorOSVersion = data.ImageDetails.OSVersion
	}
	apiOSMake := detail.ImageDetails.OSMake
	apiOSVersion := detail.ImageDetails.OSVersion
	osVersion := types.StringValue(apiOSVersion)
	if !priorOSVersion.IsNull() && !priorOSVersion.IsUnknown() && osVersionsEquivalent(priorOSVersion.ValueString(), apiOSVersion) {
		osVersion = priorOSVersion
	}
	data.ImageDetails = &ResourceKubernetesClusterImageDetailsModel{
		OSMake:    types.StringValue(apiOSMake),
		OSVersion: osVersion,
	}
	if len(detail.NetworkingDriver) > 0 {
		data.NetworkingDriver = []ResourceKubernetesClusterNetworkingDriverModel{
			{Name: types.StringValue(detail.NetworkingDriver[0].Name)},
		}
	}
	data.Status = types.StringValue(detail.Status)
	data.Message = types.StringValue(detail.Message)
	data.CreatedAt = types.StringValue(detail.CreatedAt)
	data.UpdatedAt = types.StringValue(detail.UpdatedAt)
	workers := make([]ResourceKubernetesClusterVMPoolSpecModel, 0)
	for _, pool := range detail.VMSpecificInput {
		if pool.NodeType == nodeTypeMaster {
			continue
		}
		workers = append(workers, vmPoolSpecFromAPI(pool))
	}
	data.WorkerNodeConfiguration = workers

	data.PVCs = pvcsFromAPI(detail.PVCs)
	priorManaged := data.ManagedServices
	data.ManagedServices = reconcileManagedServicesList(priorManaged, managedServicesFromAPI(detail.ManagedServices, priorManaged))
	data.Tags = common.ReconcileTags(data.Tags, common.TagsFromAPI(detail.Tags))

	if detail.ZoneID > 0 {
		data.ZoneID = types.Int64Value(detail.ZoneID)
	}
	if !keepConfigBackupManagement {
		backupObj, err := backupManagementObjectFromAPI(ctx, data.BackupManagement, detail.IKSBackupDetails)
		if err != nil {
			return err
		}
		data.BackupManagement = backupObj
	}
	data.DisableBackup = disableBackupStringFromAPI(detail.IKSBackupDetails)

	if data.BusinessUnitID.IsNull() || data.BusinessUnitID.IsUnknown() || data.EnvironmentID.IsNull() || data.EnvironmentID.IsUnknown() {
		if _, businessUnitID, environmentID, err := client.ParseEngagementBusinessUnitEnvironment(detail.Namespace); err == nil {
			data.BusinessUnitID = types.Int64Value(businessUnitID)
			data.EnvironmentID = types.Int64Value(environmentID)
		}
	}
	normalizePVCListState(data)
	return nil
}

// normalizePVCListState uses an empty list instead of null for pvcs after read/apply/plan.
// managed_services and tags stay null when omitted; see reconcileManagedServicesList and common.ReconcileTags.
func normalizePVCListState(data *ResourceKubernetesClusterModel) {
	if data == nil {
		return
	}
	if data.PVCs == nil {
		data.PVCs = []ResourceKubernetesClusterPVCModel{}
	}
}

func normalizePVCList(pvcs []ResourceKubernetesClusterPVCModel) []ResourceKubernetesClusterPVCModel {
	if pvcs == nil {
		return []ResourceKubernetesClusterPVCModel{}
	}
	return pvcs
}

func vmPoolSpecFromAPI(pool apiVMPoolDetail) ResourceKubernetesClusterVMPoolSpecModel {
	out := ResourceKubernetesClusterVMPoolSpecModel{
		Name:              types.StringValue(pool.Name),
		Flavor:            types.StringValue(pool.VMFlavor),
		FixedReplicaCount: types.Int64Value(pool.ReplicaCount),
		LabelsNTaints:     types.StringValue(pool.LabelsNTaints),
	}
	if pool.MaxReplicaCount != nil && *pool.MaxReplicaCount > 0 {
		out.ScaledReplicaCount = types.Int64Value(*pool.MaxReplicaCount)
	}
	if pool.AdditionalDisk != nil {
		out.AdditionalDisk = &ResourceKubernetesClusterAdditionalDiskModel{
			Size: types.Int64Value(pool.AdditionalDisk.Size),
		}
	}
	if pool.TaintEffect != "" {
		out.TaintEffect = types.StringValue(pool.TaintEffect)
	}
	return out
}

func pvcsFromAPI(pvcs []apiPVCDetail) []ResourceKubernetesClusterPVCModel {
	if len(pvcs) == 0 {
		return []ResourceKubernetesClusterPVCModel{}
	}
	out := make([]ResourceKubernetesClusterPVCModel, 0, len(pvcs))
	for _, pvc := range pvcs {
		out = append(out, ResourceKubernetesClusterPVCModel{
			Name:   types.StringValue(pvc.Name),
			Size:   types.StringValue(pvc.Size),
			IOPS:   types.Int64Value(pvc.IOPS),
			Status: types.StringValue(pvc.Status),
		})
	}
	return out
}

func reconcileManagedServicesList(prior, fromAPI []ResourceKubernetesClusterManagedServiceModel) []ResourceKubernetesClusterManagedServiceModel {
	if len(fromAPI) > 0 {
		return fromAPI
	}
	if prior == nil {
		return nil
	}
	if len(prior) == 0 {
		return []ResourceKubernetesClusterManagedServiceModel{}
	}
	return nil
}

func managedServicesFromAPI(services []apiManagedServiceDetail, prior []ResourceKubernetesClusterManagedServiceModel) []ResourceKubernetesClusterManagedServiceModel {
	if len(services) == 0 {
		return nil
	}
	priorByName := managedServicesByName(prior)
	out := make([]ResourceKubernetesClusterManagedServiceModel, 0, len(services))
	for _, svc := range services {
		version := managedServiceVersionFromAPI(svc.Version)
		if p, ok := priorByName[svc.Name]; ok {
			if version.IsNull() && !p.Version.IsNull() && !p.Version.IsUnknown() && strings.TrimSpace(p.Version.ValueString()) != "" {
				version = p.Version
			}
		}
		model := ResourceKubernetesClusterManagedServiceModel{
			Name:    types.StringValue(svc.Name),
			Version: version,
			Status:  types.StringValue(svc.Status),
		}
		model.Parameters = stringMapValue(svc.Parameters)
		out = append(out, model)
	}
	return out
}

func managedServiceVersionFromAPI(version string) types.String {
	if strings.TrimSpace(version) == "" {
		return types.StringNull()
	}
	return types.StringValue(version)
}

func osVersionCore(s string) string {
	s = strings.TrimSpace(s)
	if before, _, ok := strings.Cut(s, " "); ok {
		return strings.TrimSpace(before)
	}
	if before, _, ok := strings.Cut(s, "\t"); ok {
		return strings.TrimSpace(before)
	}
	return s
}

// osVersionsEquivalent treats API short forms (e.g. "24.04") as matching configured
// values with extra descriptive suffixes (e.g. "24.04 LTS", "24.04 Ubuntu").
func osVersionsEquivalent(configured, fromAPI string) bool {
	configured = strings.TrimSpace(configured)
	fromAPI = strings.TrimSpace(fromAPI)
	if configured == fromAPI {
		return true
	}
	coreConfigured := osVersionCore(configured)
	coreAPI := osVersionCore(fromAPI)
	if coreConfigured == coreAPI {
		return true
	}
	if coreConfigured == fromAPI || coreAPI == configured {
		return true
	}
	if strings.HasPrefix(configured, fromAPI+" ") || strings.HasPrefix(fromAPI, configured+" ") {
		return true
	}
	return false
}

// --- Comparison helpers ---

func imageDetailsChanged(plan, state *ResourceKubernetesClusterImageDetailsModel) bool {
	if plan == nil && state == nil {
		return false
	}
	if plan == nil || state == nil {
		return true
	}
	if !plan.OSMake.Equal(state.OSMake) {
		return true
	}
	return !osVersionsEquivalent(plan.OSVersion.ValueString(), state.OSVersion.ValueString())
}

func vmPoolsEqual(a, b []ResourceKubernetesClusterVMPoolSpecModel) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Name.Equal(b[i].Name) ||
			!a[i].Flavor.Equal(b[i].Flavor) ||
			!a[i].FixedReplicaCount.Equal(b[i].FixedReplicaCount) ||
			!a[i].ScaledReplicaCount.Equal(b[i].ScaledReplicaCount) ||
			!a[i].LabelsNTaints.Equal(b[i].LabelsNTaints) ||
			!a[i].TaintEffect.Equal(b[i].TaintEffect) ||
			!additionalDiskEqual(a[i].AdditionalDisk, b[i].AdditionalDisk) {
			return false
		}
	}
	return true
}

func additionalDiskEqual(a, b *ResourceKubernetesClusterAdditionalDiskModel) bool {
	switch {
	case a == nil && b == nil:
		return true
	case a == nil || b == nil:
		return false
	default:
		return a.Size.Equal(b.Size)
	}
}

func mapsEqual(a, b types.Map) bool {
	if a.IsNull() && b.IsNull() {
		return true
	}
	if a.IsUnknown() || b.IsUnknown() {
		return false
	}
	return a.Equal(b)
}

// stringMapValue converts an API string map to a Terraform map, using null for an empty map.
func stringMapValue(m map[string]string) types.Map {
	if len(m) == 0 {
		return types.MapNull(types.StringType)
	}
	elems := make(map[string]attr.Value, len(m))
	for k, v := range m {
		elems[k] = types.StringValue(v)
	}
	return types.MapValueMust(types.StringType, elems)
}
