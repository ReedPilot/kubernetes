package kubelet

import (
	"k8s.io/kubernetes/pkg/kubelet/cm/devicemanager"
	"k8s.io/kubernetes/pkg/kubelet/kuberuntime"
)

// ApplyPathOverrides applies optional path flags before kubelet modules start.
// Empty values keep the upstream defaults.
func ApplyPathOverrides(containerLogsDir, devicePluginDir string) {
	if containerLogsDir != "" {
		ContainerLogsDir = containerLogsDir
		kuberuntime.SetLegacyContainerLogsDir(containerLogsDir)
	}
	if devicePluginDir != "" {
		devicemanager.SetDevicePluginDir(devicePluginDir)
	}
}
