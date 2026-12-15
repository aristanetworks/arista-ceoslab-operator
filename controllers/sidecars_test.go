package controllers

import (
	"testing"

	ceoslabv1alpha1 "github.com/aristanetworks/arista-ceoslab-operator/v2/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
)

func TestApplySidecars(t *testing.T) {
	share := true
	dev := &ceoslabv1alpha1.CEosLabDevice{
		Spec: ceoslabv1alpha1.CEosLabDeviceSpec{
			ExtraContainers:       []corev1.Container{{Name: "sidecar", Image: "example/sidecar:latest"}},
			ExtraVolumes:          []corev1.Volume{{Name: "sidecar-cfg"}},
			ShareProcessNamespace: &share,
		},
	}
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "init-ceos"}},
			Containers:     []corev1.Container{{Name: "ceos"}},
		},
	}
	applySidecars(dev, pod)
	if len(pod.Spec.Containers) != 2 || pod.Spec.Containers[1].Name != "sidecar" {
		t.Fatalf("unexpected containers: %+v", pod.Spec.Containers)
	}
	if len(pod.Spec.Volumes) != 1 || pod.Spec.Volumes[0].Name != "sidecar-cfg" {
		t.Fatalf("unexpected volumes: %+v", pod.Spec.Volumes)
	}
	if pod.Spec.ShareProcessNamespace == nil || !*pod.Spec.ShareProcessNamespace {
		t.Fatalf("expected shareProcessNamespace=true")
	}
}
