package collector

import (
	"context"
	"testing"
	"time"

	kubeclient "github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/kubernetes"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
)

func TestRecoveryCooldownStartsAfterSuccess(t *testing.T) {
	manager := NewRecoveryManager(nil, "sprint3-test", 2*time.Minute)
	key := "sprint3-test/ReplicaSet/test-app"

	if !manager.beginRecovery(key) {
		t.Fatal("expected first recovery attempt to be allowed")
	}

	manager.finishRecovery(key, true)

	if manager.beginRecovery(key) {
		t.Fatal("expected cooldown to block another recovery")
	}
}

func TestFailedRecoveryDoesNotStartCooldown(t *testing.T) {
	manager := NewRecoveryManager(nil, "sprint3-test", 2*time.Minute)
	key := "sprint3-test/ReplicaSet/test-app"

	if !manager.beginRecovery(key) {
		t.Fatal("expected first recovery attempt to be allowed")
	}

	manager.finishRecovery(key, false)

	if !manager.beginRecovery(key) {
		t.Fatal("failed recovery should not start cooldown")
	}

	manager.finishRecovery(key, false)
}

func TestRecoveryCooldownExpires(t *testing.T) {
	manager := NewRecoveryManager(nil, "sprint3-test", 2*time.Minute)
	key := "sprint3-test/ReplicaSet/test-app"

	manager.mu.Lock()
	manager.lastRecovery[key] = time.Now().Add(-3 * time.Minute)
	manager.mu.Unlock()

	if !manager.beginRecovery(key) {
		t.Fatal("expected recovery to be allowed after cooldown expires")
	}

	manager.finishRecovery(key, false)
}

func TestConcurrentRecoveryAttemptBlocked(t *testing.T) {
	manager := NewRecoveryManager(nil, "sprint3-test", 2*time.Minute)
	key := "sprint3-test/ReplicaSet/test-app"

	if !manager.beginRecovery(key) {
		t.Fatal("expected first recovery attempt to be allowed")
	}

	if manager.beginRecovery(key) {
		t.Fatal("expected simultaneous recovery attempt to be blocked")
	}

	manager.finishRecovery(key, false)
}

// Test that recovery is skipped outside the allowed namespace.
func TestRecoverySkipsDisallowedNamespace(t *testing.T) {
	manager := NewRecoveryManager(nil, "sprint3-test", 2*time.Minute)

	report := PodReport{
		Namespace:         "kube-system",
		Name:              "test-pod",
		UID:               "test-uid",
		Unhealthy:         true,
		RecoveryCandidate: true,
		UnhealthyReasons:  []string{"CrashLoopBackOff"},
		RestartCount:      5,
		OwnerKind:         "ReplicaSet",
		OwnerName:         "test-app",
	}

	// A nil client is intentional. If recovery reaches the API,
	// this test will fail due to a nil pointer.
	manager.Recover(context.Background(), []PodReport{report})

	if len(manager.inProgress) != 0 {
		t.Fatal("recovery should not start outside the allowed namespace")
	}

	if len(manager.lastRecovery) != 0 {
		t.Fatal("cooldown should not be recorded for a skipped namespace")
	}
}

// Test that an eligible Pod inside the allowed namespace
// proceeds through the recovery flow.
func TestRecoveryProceedsInAllowedNamespace(t *testing.T) {
	controller := true

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: "sprint3-test",
			Name:      "test-pod",
			UID:       types.UID("test-uid"),
			OwnerReferences: []metav1.OwnerReference{
				{
					APIVersion: "apps/v1",
					Kind:       "ReplicaSet",
					Name:       "test-app",
					UID:        types.UID("replicaset-uid"),
					Controller: &controller,
				},
			},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:         "app",
					RestartCount: 3,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "CrashLoopBackOff",
						},
					},
				},
			},
		},
	}

	fakeCore := fake.NewSimpleClientset(pod)

	clients := &kubeclient.Clients{
		Core: fakeCore,
	}

	manager := NewRecoveryManager(
		clients,
		"sprint3-test",
		2*time.Minute,
	)

	report := PodReport{
		Namespace:         "sprint3-test",
		Name:              "test-pod",
		UID:               "test-uid",
		Unhealthy:         true,
		RecoveryCandidate: true,
		UnhealthyReasons:  []string{"CrashLoopBackOff"},
		RestartCount:      3,
		OwnerKind:         "ReplicaSet",
		OwnerName:         "test-app",
	}

	manager.Recover(context.Background(), []PodReport{report})

	// Verify that the fake Kubernetes API accepted the deletion.
	_, err := fakeCore.CoreV1().
		Pods("sprint3-test").
		Get(context.Background(), "test-pod", metav1.GetOptions{})

	if !errors.IsNotFound(err) {
		t.Fatalf("expected Pod to be deleted, got error: %v", err)
	}

	key := "sprint3-test/ReplicaSet/test-app"

	if _, exists := manager.lastRecovery[key]; !exists {
		t.Fatal("expected successful recovery to start cooldown")
	}
}
