// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"regexp"
	"sort"
	"strings"

	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

const (
	endpointChennaiAMB = 204
	maxK8sVersions     = 6

	appCategoryIKS = "IKS"
	appCategoryGPU = "GPU"

	hypervisorKVM = "KVM"

	flavorStandard = "standard"
)

var k8sVersionSuffixRE = regexp.MustCompile(`(?i)(?:^|[-_])v(\d+\.\d+\.\d+)\s*$`)

func parseK8sVersionFromImageName(imageName string) string {
	m := k8sVersionSuffixRE.FindStringSubmatch(strings.TrimSpace(imageName))
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func normalizeK8sVersionInput(version string) string {
	v := strings.TrimSpace(version)
	v = strings.TrimPrefix(strings.ToLower(v), "v")
	return v
}

func formatK8sVersionForTerraform(version string) string {
	v := normalizeK8sVersionInput(version)
	if v == "" {
		return ""
	}
	return "v" + v
}

func isSTDBIOSImage(imageName string) bool {
	return strings.Contains(strings.ToUpper(imageName), "STDBIOS")
}

func normalizeOSMake(osMake string) string {
	return strings.TrimSpace(osMake)
}

func isIKSStandardWorkerTemplate(img client.VKSTemplateImage) bool {
	if img.ApplicationCategory != appCategoryIKS {
		return false
	}
	if !strings.EqualFold(img.TemplateFlavorType, flavorStandard) {
		return false
	}
	if isSTDBIOSImage(img.ImageName) {
		return false
	}
	return parseK8sVersionFromImageName(img.ImageName) != ""
}

func filterByEndpoint(images []client.VKSTemplateImage, endpointID int64) []client.VKSTemplateImage {
	out := make([]client.VKSTemplateImage, 0, len(images))
	for _, img := range images {
		if img.EndpointID == endpointID {
			out = append(out, img)
		}
	}
	return out
}

func isKVMTemplate(img client.VKSTemplateImage) bool {
	return strings.EqualFold(img.Hypervisor, hypervisorKVM)
}

func isNonKVMTemplate(img client.VKSTemplateImage) bool {
	h := strings.ToUpper(strings.TrimSpace(img.Hypervisor))
	return h != "" && h != hypervisorKVM
}

func isKVMTemplateGPU(img client.VKSTemplateImage) bool {
	if img.ApplicationCategory != appCategoryGPU {
		return false
	}
	if !isKVMTemplate(img) {
		return false
	}
	if isSTDBIOSImage(img.ImageName) {
		return false
	}
	return parseK8sVersionFromImageName(img.ImageName) != ""
}

type osVersionKey struct {
	osMake     string
	k8sVersion string
}

func osVersionPairKey(img client.VKSTemplateImage) osVersionKey {
	return osVersionKey{
		osMake:     normalizeOSMake(img.OSMake),
		k8sVersion: parseK8sVersionFromImageName(img.ImageName),
	}
}

func k8sVersionEligibleAtEndpoint204(
	version string,
	iksKVMByVersion map[string][]client.VKSTemplateImage,
	gpuKVMKeys map[osVersionKey]bool,
	nonKVMIKSByVersion map[string]bool,
) bool {
	iksList := iksKVMByVersion[version]
	if len(iksList) == 0 {
		return false
	}
	if nonKVMIKSByVersion[version] {
		return true
	}
	for _, iks := range iksList {
		if gpuKVMKeys[osVersionPairKey(iks)] {
			return true
		}
	}
	return false
}

func compareK8sVersionsDesc(a, b string) int {
	pa := strings.Split(a, ".")
	pb := strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		var va, vb int
		if i < len(pa) {
			va = atoiVersionPart(pa[i])
		}
		if i < len(pb) {
			vb = atoiVersionPart(pb[i])
		}
		if va > vb {
			return 1
		}
		if va < vb {
			return -1
		}
	}
	return 0
}

func atoiVersionPart(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func takeLatestK8sVersions(versions []string, limit int) []string {
	uniq := make(map[string]struct{})
	for _, v := range versions {
		if v != "" {
			uniq[v] = struct{}{}
		}
	}
	list := make([]string, 0, len(uniq))
	for v := range uniq {
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool {
		return compareK8sVersionsDesc(list[i], list[j]) > 0
	})
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	return list
}

// FilterK8sVersions returns up to six Kubernetes versions (with v prefix) for an endpoint.
func FilterK8sVersions(images []client.VKSTemplateImage, endpointID int64) []string {
	atEndpoint := filterByEndpoint(images, endpointID)
	var raw []string
	if endpointID == endpointChennaiAMB {
		raw = filterK8sVersionsEndpoint204(atEndpoint)
	} else {
		raw = filterK8sVersionsDefault(atEndpoint)
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		out = append(out, formatK8sVersionForTerraform(v))
	}
	return out
}

func filterK8sVersionsDefault(atEndpoint []client.VKSTemplateImage) []string {
	versions := make([]string, 0)
	for _, img := range atEndpoint {
		if !isIKSStandardWorkerTemplate(img) {
			continue
		}
		versions = append(versions, parseK8sVersionFromImageName(img.ImageName))
	}
	return takeLatestK8sVersions(versions, maxK8sVersions)
}

func filterK8sVersionsEndpoint204(atEndpoint []client.VKSTemplateImage) []string {
	gpuKVMKeys := make(map[osVersionKey]bool)
	nonKVMIKSByVersion := make(map[string]bool)
	iksKVMByVersion := make(map[string][]client.VKSTemplateImage)

	for _, img := range atEndpoint {
		if isKVMTemplateGPU(img) {
			gpuKVMKeys[osVersionPairKey(img)] = true
		}
		if isIKSStandardWorkerTemplate(img) && isNonKVMTemplate(img) {
			nonKVMIKSByVersion[parseK8sVersionFromImageName(img.ImageName)] = true
		}
		if isIKSStandardWorkerTemplate(img) && isKVMTemplate(img) {
			v := parseK8sVersionFromImageName(img.ImageName)
			iksKVMByVersion[v] = append(iksKVMByVersion[v], img)
		}
	}

	candidates := make([]string, 0)
	for version := range iksKVMByVersion {
		if k8sVersionEligibleAtEndpoint204(version, iksKVMByVersion, gpuKVMKeys, nonKVMIKSByVersion) {
			candidates = append(candidates, version)
		}
	}
	return takeLatestK8sVersions(candidates, maxK8sVersions)
}
