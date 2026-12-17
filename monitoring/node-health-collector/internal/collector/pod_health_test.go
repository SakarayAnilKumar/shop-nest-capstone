package collector

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestInspectPodHealth(t *testing.T) {
	tests := []struct {
		name           string
		pod            corev1.Pod
		expectedReason string
		expectedHealth bool
	}{
		{
			name: "detect current OOMKilled",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					Phase: corev1.PodFailed,
					ContainerStatuses: []corev1.ContainerStatus{
						{
							State: corev1.ContainerState{
								Terminated: &corev1.ContainerStateTerminated{
									Reason: "OOMKilled",
								},
							},
						},
					},
				},
			},
			expectedReason: "OOMKilled",
			expectedHealth: true,
		},
		{
			name: "detect previous OOMKilled",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{
							Type:   corev1.PodReady,
							Status: corev1.ConditionTrue,
						},
					},
					ContainerStatuses: []corev1.ContainerStatus{
						{
							LastTerminationState: corev1.ContainerState{
								Terminated: &corev1.ContainerStateTerminated{
									Reason: "OOMKilled",
								},
							},
						},
					},
				},
			},
			expectedReason: "OOMKilled",
			expectedHealth: true,
		},
		{
			name: "detect Evicted Pod",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					Phase:  corev1.PodFailed,
					Reason: "Evicted",
				},
			},
			expectedReason: "Evicted",
			expectedHealth: true,
		},
		{
			name: "healthy Pod",
			pod: corev1.Pod{
				Status: corev1.PodStatus{
					Phase: corev1.PodRunning,
					Conditions: []corev1.PodCondition{
						{
							Type:   corev1.PodReady,
							Status: corev1.ConditionTrue,
						},
					},
				},
			},
			expectedHealth: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			unhealthy, reasons, _, _, _, _ := inspectPodHealth(tt.pod)

			if unhealthy != tt.expectedHealth {
				t.Fatalf(
					"expected unhealthy=%v, got %v",
					tt.expectedHealth,
					unhealthy,
				)
			}

			if tt.expectedReason != "" &&
				!containsReason(reasons, tt.expectedReason) {
				t.Fatalf(
					"expected reason %s, got %v",
					tt.expectedReason,
					reasons,
				)
			}
		})
	}
}

func TestOOMKilledIsNotAutomaticallyRecoverable(t *testing.T) {
	reasons := []string{"OOMKilled"}

	if hasRecoverableReason(reasons) {
		t.Fatal("OOMKilled alone should not trigger automatic Pod deletion")
	}
}
