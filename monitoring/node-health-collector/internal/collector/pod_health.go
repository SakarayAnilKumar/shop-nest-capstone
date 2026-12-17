package collector

import (
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// inspectPodHealth identifies unhealthy conditions and checks
// whether the Pod is managed by a supported Kubernetes controller.
func inspectPodHealth(pod corev1.Pod) (
	bool,
	[]string,
	int32,
	string,
	string,
	bool,
) {
	reasons := make(map[string]bool)
	var restartCount int32

	// Check Pod-level conditions.
	if pod.Status.Phase == corev1.PodFailed {
		reasons["PodFailed"] = true
	}

	if pod.Status.Reason == "Evicted" {
		reasons["Evicted"] = true
	}

	// A Running Pod that is not Ready needs investigation.
	if pod.Status.Phase == corev1.PodRunning {
		ready := false

		for _, condition := range pod.Status.Conditions {
			if condition.Type == corev1.PodReady &&
				condition.Status == corev1.ConditionTrue {
				ready = true
				break
			}
		}

		if !ready {
			reasons["PodNotReady"] = true
		}
	}

	// Inspect regular, init, and ephemeral container states.
	inspectStatuses := func(statuses []corev1.ContainerStatus) {
		for _, status := range statuses {
			restartCount += status.RestartCount

			if waiting := status.State.Waiting; waiting != nil {
				switch waiting.Reason {
				case "CrashLoopBackOff",
					"ImagePullBackOff",
					"ErrImagePull",
					"CreateContainerConfigError",
					"CreateContainerError":
					reasons[waiting.Reason] = true
				}
			}

			// if terminated := status.State.Terminated; terminated != nil {
			// 	switch terminated.Reason {
			// 	case "OOMKilled", "Error":
			// 		reasons[terminated.Reason] = true
			// 	}
			// }

			// if terminated := status.LastTerminationState.Terminated; terminated != nil {
			// 	switch terminated.Reason {
			// 	case "OOMKilled", "Error":
			// 		reasons[terminated.Reason] = true
			// 	}
			// }

			// Detect OOMKilled in the current container state.
			// Detect repeatedly crashing containers.
			if status.State.Terminated != nil {
				terminated := status.State.Terminated

				if terminated.Reason == "OOMKilled" {
					reasons["OOMKilled"] = true
				} else if terminated.Reason == "Error" && status.RestartCount >= 3 {
					reasons["CrashLoopBackOff"] = true
				}
			}

			// Detect OOMKilled in the previous container termination.
			// This is important when Kubernetes has already restarted the container.
			if status.LastTerminationState.Terminated != nil {
				terminated := status.LastTerminationState.Terminated

				if terminated.Reason == "OOMKilled" {
					reasons["OOMKilled"] = true
				} else if terminated.Reason == "Error" && status.RestartCount >= 3 {
					reasons["CrashLoopBackOff"] = true
				}
			}
		}
	}

	inspectStatuses(pod.Status.ContainerStatuses)
	inspectStatuses(pod.Status.InitContainerStatuses)
	inspectStatuses(pod.Status.EphemeralContainerStatuses)

	// Convert reasons into a deterministic list.
	reasonList := make([]string, 0, len(reasons))
	for reason := range reasons {
		reasonList = append(reasonList, reason)
	}
	sort.Strings(reasonList)

	// Identify the controller responsible for this Pod.
	ownerKind := ""
	ownerName := ""
	recoveryCandidate := false

	controller := metav1.GetControllerOf(&pod)

	if controller != nil {
		ownerKind = controller.Kind
		ownerName = controller.Name

		switch ownerKind {
		case "Deployment", "ReplicaSet", "StatefulSet", "DaemonSet":
			recoveryCandidate = true
		}
	}

	return len(reasonList) > 0,
		reasonList,
		restartCount,
		ownerKind,
		ownerName,
		recoveryCandidate
}
