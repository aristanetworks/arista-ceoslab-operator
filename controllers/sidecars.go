package controllers

import (
	ceoslabv1alpha1 "github.com/aristanetworks/arista-ceoslab-operator/v2/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
)

// applySidecars appends optional sidecar containers, extra volumes, and
// shareProcessNamespace from CEosLabDeviceSpec onto the managed Pod.
func applySidecars(device *ceoslabv1alpha1.CEosLabDevice, pod *corev1.Pod) {
	if device == nil || pod == nil {
		return
	}
	if len(device.Spec.ExtraContainers) > 0 {
		pod.Spec.Containers = append(pod.Spec.Containers, device.Spec.ExtraContainers...)
	}
	if len(device.Spec.ExtraVolumes) > 0 {
		pod.Spec.Volumes = append(pod.Spec.Volumes, device.Spec.ExtraVolumes...)
	}
	if device.Spec.ShareProcessNamespace != nil && *device.Spec.ShareProcessNamespace {
		share := true
		pod.Spec.ShareProcessNamespace = &share
	}
}
